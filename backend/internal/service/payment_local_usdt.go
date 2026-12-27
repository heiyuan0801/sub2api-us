package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	cp "github.com/Wei-Shaw/sub2api/internal/cryptopay"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infra "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type usdtReader interface {
	Scan(context.Context, int64, time.Time, map[int64]bool) (cp.CheckoutBatch, error)
}

type localUSDTStore struct {
	db      *sql.DB
	secrets SecretEncryptor
	reader  func(chain, address, endpoint, apiKey string) (usdtReader, error)
}

func newLocalUSDTStore(db *sql.DB, secret SecretEncryptor) *localUSDTStore {
	return &localUSDTStore{db: db, secrets: secret, reader: func(chain, address, endpoint, apiKey string) (usdtReader, error) {
		return cp.NewCheckoutNode(chain, address, endpoint, apiKey)
	}}
}

type LocalUSDTSettings struct {
	Chain    string `json:"chain"`
	Enabled  bool   `json:"enabled"`
	Address  string `json:"address"`
	Endpoint string `json:"endpoint"`
	APIKey   string `json:"api_key"`
	Revision int64  `json:"revision"`
}

type LocalUSDTStatus struct {
	cp.CheckoutNetwork
	Enabled    bool       `json:"enabled"`
	Address    string     `json:"address"`
	Revision   int64      `json:"revision"`
	LastHeight int64      `json:"last_height"`
	CheckedAt  *time.Time `json:"checked_at"`
	Healthy    bool       `json:"healthy"`
	Watching   int        `json:"watching"`
}

type LocalUSDTReport struct {
	Ready    bool              `json:"ready"`
	Networks []LocalUSDTStatus `json:"networks"`
}

func (s *PaymentService) LocalUSDTReport(ctx context.Context) (LocalUSDTReport, error) {
	var report LocalUSDTReport
	if s == nil || s.localUSDT == nil {
		return report, nil
	}
	store := s.localUSDT
	report.Ready = store.secrets != nil
	rows, err := store.db.QueryContext(ctx, `SELECT chain,enabled,address,revision,last_height,checked_at,
 healthy AND coalesce(checked_at > now()-interval '3 minutes',false),
 (SELECT count(*) FROM bepusdt_local_invoices i WHERE i.chain=n.chain AND i.watching)
 FROM bepusdt_local_networks n`)
	if err != nil {
		return report, err
	}
	defer func() { _ = rows.Close() }()
	states := map[string]LocalUSDTStatus{}
	for rows.Next() {
		var row LocalUSDTStatus
		if err := rows.Scan(&row.Chain, &row.Enabled, &row.Address, &row.Revision, &row.LastHeight, &row.CheckedAt, &row.Healthy, &row.Watching); err != nil {
			return report, err
		}
		states[row.Chain] = row
	}
	if err := rows.Err(); err != nil {
		return report, err
	}
	for _, network := range cp.CheckoutNetworks() {
		state := states[network.Chain]
		state.CheckoutNetwork = network
		report.Networks = append(report.Networks, state)
	}
	return report, nil
}

func (s *PaymentService) AddLocalUSDTMethod(ctx context.Context, limits *MethodLimitsResponse) {
	if s == nil || s.localUSDT == nil || s.localUSDT.secrets == nil || limits == nil {
		return
	}
	// This method is reserved. A custom channel cannot impersonate a listener.
	delete(limits.Methods, payment.TypeBEpusdtLocal)
	rows, err := s.localUSDT.db.QueryContext(ctx, `SELECT chain FROM bepusdt_local_networks WHERE enabled AND healthy AND checked_at>now()-interval '3 minutes' ORDER BY chain`)
	if err != nil {
		return
	}
	defer func() { _ = rows.Close() }()
	method := MethodLimits{PaymentType: payment.TypeBEpusdtLocal, Currency: "USD", SingleMin: 0.01}
	for rows.Next() {
		var chain string
		if rows.Scan(&chain) != nil {
			return
		}
		method.Networks = append(method.Networks, chain)
	}
	if rows.Err() == nil && len(method.Networks) > 0 {
		limits.Methods[payment.TypeBEpusdtLocal] = method
		limits.GlobalMin, limits.GlobalMax = pcComputeGlobalRange(limits.Methods)
	}
}

type localNodeSecret struct {
	Chain    string
	Endpoint string
	APIKey   string
}

func (store *localUSDTStore) node(chain, address, ciphertext string) (usdtReader, error) {
	var v localNodeSecret
	raw, err := store.secrets.Decrypt(ciphertext)
	if err != nil || json.Unmarshal([]byte(raw), &v) != nil || v.Chain != chain {
		return nil, errors.New("cannot read USDT node configuration")
	}
	return store.reader(chain, address, v.Endpoint, v.APIKey)
}

// hasDirectDepositAddressConflict checks optional legacy direct-deposit tables
// only when they exist in the current schema so deployments without those tables
// do not fail with relation-does-not-exist errors.
func hasDirectDepositAddressConflict(ctx context.Context, tx *sql.Tx, addr string) (bool, error) {
	checks := []struct {
		table  string
		column string
	}{
		{"deposit_addresses", "address"},
		{"crypto_address_pool", "address"},
		{"crypto_shared_orders", "receive_address"},
	}
	for _, chk := range checks {
		var reg sql.NullString
		if err := tx.QueryRowContext(ctx, `SELECT to_regclass($1)::text`, chk.table).Scan(&reg); err != nil {
			return false, err
		}
		if !reg.Valid || reg.String == "" {
			continue
		}
		var exists bool
		query := fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s WHERE lower(%s)=lower($1))`, chk.table, chk.column)
		if err := tx.QueryRowContext(ctx, query, addr).Scan(&exists); err != nil {
			return false, err
		}
		if exists {
			return true, nil
		}
	}
	return false, nil
}

func (s *PaymentService) SaveLocalUSDT(ctx context.Context, operator int64, in LocalUSDTSettings) error {
	store := s.localUSDT
	if operator <= 0 || store == nil || store.secrets == nil {
		return infra.ServiceUnavailable("USDT_KEY_REQUIRED", "Set a persistent TOTP_ENCRYPTION_KEY before configuring the listener")
	}
	addr, err := cp.CheckoutAddress(in.Chain, in.Address)
	if err != nil {
		return infra.BadRequest("USDT_BAD_ADDRESS", "Check the mainnet USDT address and checksum")
	}
	var rev, height int64
	var oldAddr, secret string
	err = store.db.QueryRowContext(ctx, `SELECT revision,address,node_secret,last_height FROM bepusdt_local_networks WHERE chain=$1`, in.Chain).Scan(&rev, &oldAddr, &secret, &height)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	stale := infra.Conflict("USDT_CONFIG_CHANGED", "Reload the network configuration")
	if rev != in.Revision {
		return stale
	}
	changed := strings.TrimSpace(in.Endpoint) != ""
	if changed {
		// The API key belongs to this endpoint. Never forward a stored key to a new URL.
		plain, _ := json.Marshal(localNodeSecret{in.Chain, strings.TrimSpace(in.Endpoint), strings.TrimSpace(in.APIKey)})
		secret, err = store.secrets.Encrypt(string(plain))
		if err != nil {
			return errors.New("cannot save USDT node")
		}
	} else if secret == "" || in.APIKey != "" {
		return infra.BadRequest("USDT_NODE_REQUIRED", "Enter the HTTPS endpoint together with the node key")
	}
	// Disabling new orders must remain possible during an RPC outage.
	probe := in.Enabled || changed || addr != oldAddr
	if probe {
		node, err := store.node(in.Chain, addr, secret)
		if err != nil {
			return infra.BadRequest("USDT_NODE_INVALID", "Invalid HTTPS mainnet node")
		}
		checkCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		batch, err := node.Scan(checkCtx, 0, time.Time{}, nil)
		if err != nil || batch.Head <= 0 {
			return infra.BadRequest("USDT_PROBE_FAILED", "Check mainnet, node credentials and event query support")
		}
		height = batch.Head
	}
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	// Serialize configuration changes with invoice allocation, including first activation.
	if _, err = tx.ExecContext(ctx, localUSDTLock, in.Chain); err != nil {
		return err
	}
	var busy bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM bepusdt_local_invoices WHERE chain=$1 AND watching AND address<>$2)`, in.Chain, addr).Scan(&busy); err != nil {
		return err
	}
	if busy {
		return infra.Conflict("USDT_IN_FLIGHT", "Wait until all payments to the previous address finish scanning")
	}
	if probe {
		conflict, err := hasDirectDepositAddressConflict(ctx, tx, addr)
		if err != nil {
			return err
		}
		if conflict {
			return infra.Conflict("USDT_ADDRESS_CONFLICT", "Use a dedicated address outside the direct deposit wallet")
		}
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO bepusdt_local_networks AS n (chain,address,enabled,node_secret,updated_by,revision,last_height,checked_at,healthy)
 VALUES ($1,$2,$3,$4,$5,$6+1,$7,now(),$8)
 ON CONFLICT (chain) DO UPDATE SET address=excluded.address,enabled=excluded.enabled,node_secret=excluded.node_secret,updated_by=excluded.updated_by,
 revision=n.revision+1,last_height=excluded.last_height,checked_at=now(),healthy=excluded.healthy,updated_at=now()
 WHERE n.revision=$6`, in.Chain, addr, in.Enabled, secret, operator, rev, height, probe)
	if err != nil {
		return err
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 {
		return stale
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO bepusdt_local_config_log(chain,revision,address,enabled,node_changed,operator_id) VALUES($1,$2,$3,$4,$5,$6)`, in.Chain, rev+1, addr, in.Enabled, changed, operator); err != nil {
		return fmt.Errorf("write USDT config audit: %w", err)
	}
	return tx.Commit()
}

const localUSDTLock = `SELECT pg_advisory_xact_lock(hashtextextended('bepusdt_local:' || $1::text,0))`
