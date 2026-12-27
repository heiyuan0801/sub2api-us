package cryptopay

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	tronUSDT          = "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t"
	tronGenesis       = "00000000000000001ebf88508a03865c71d452e25f4d51194196a1d22b6653dc"
	tronTransferTopic = "ddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef"
)

func tronHex(addr string) string {
	b, v, err := base58CheckDecode(addr)
	if err != nil || v != 0x41 || len(b) != 20 || strings.Trim(hex.EncodeToString(b), "0") == "" {
		return ""
	}
	return hex.EncodeToString(b)
}

// The anonymous API is shared by probes and background scans. Pace requests
// across both, including successive pages and per-transaction receipt reads.
var anonymousTronGate struct {
	sync.Mutex
	next time.Time
}

func awaitAnonymousTron(ctx context.Context) error {
	for {
		anonymousTronGate.Lock()
		delay := time.Until(anonymousTronGate.next)
		if delay <= 0 {
			anonymousTronGate.next = time.Now().Add(1100 * time.Millisecond)
		}
		anonymousTronGate.Unlock()
		if delay <= 0 {
			return ctx.Err()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
}

// All paths are constants or locally encoded. Never follow an indexer's next URL
// with the operator's API key. Do not include request URLs in errors or logs.
func (n *CheckoutNode) tronRead(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(n.endpoint, "/")+path, nil)
	if err != nil {
		return errCheckoutNode
	}
	if n.apiKey != "" {
		req.Header.Set("TRON-PRO-API-KEY", n.apiKey)
	} else if awaitAnonymousTron(ctx) != nil {
		return errCheckoutNode
	}
	resp, err := n.client.Do(req)
	if err != nil {
		return errCheckoutNode
	}
	defer func() { _ = resp.Body.Close() }()
	const limit = 4 << 20
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || resp.StatusCode != http.StatusOK || len(raw) > limit || json.Unmarshal(raw, out) != nil {
		return errCheckoutNode
	}
	return nil
}

type tronReceipt struct {
	ID        string `json:"id"`
	Result    string `json:"result"`
	Block     int64  `json:"blockNumber"`
	Timestamp int64  `json:"blockTimeStamp"`
	Receipt   struct {
		Result string `json:"result"`
	} `json:"receipt"`
	Log []struct {
		Address string   `json:"address"`
		Topics  []string `json:"topics"`
		Data    string   `json:"data"`
	} `json:"log"`
}

func (r *tronReceipt) verified(txID, recipient string, micros int64) bool {
	if !strings.EqualFold(r.ID, txID) || r.Block <= 0 || r.Timestamp <= 0 || (r.Result != "" && r.Result != "SUCESS" && r.Result != "SUCCESS") || r.Receipt.Result != "SUCCESS" {
		return false
	}
	for _, event := range r.Log {
		if !strings.EqualFold(event.Address, tronHex(tronUSDT)) || len(event.Topics) != 3 || !strings.EqualFold(event.Topics[0], tronTransferTopic) || !strings.EqualFold(event.Topics[2], strings.Repeat("0", 24)+tronHex(recipient)) || len(event.Data) != 64 {
			continue
		}
		raw, err := hex.DecodeString(event.Data)
		if err == nil && new(big.Int).SetBytes(raw).Cmp(big.NewInt(micros)) == 0 {
			return true
		}
	}
	return false
}

func (n *CheckoutNode) scanTron(ctx context.Context, since time.Time, wanted map[int64]bool) (CheckoutBatch, error) {
	var b CheckoutBatch
	var genesis struct {
		ID string `json:"blockID"`
	}
	if n.tronRead(ctx, "/walletsolidity/getblockbynum?num=0", &genesis) != nil || genesis.ID != tronGenesis {
		return b, errCheckoutNode
	}
	var head struct {
		Header struct {
			Raw struct {
				Number    int64 `json:"number"`
				Timestamp int64 `json:"timestamp"`
			} `json:"raw_data"`
		} `json:"block_header"`
	}
	if n.tronRead(ctx, "/walletsolidity/getnowblock", &head) != nil {
		return b, errCheckoutNode
	}
	ts := time.UnixMilli(head.Header.Raw.Timestamp)
	if head.Header.Raw.Number <= 0 || !checkoutFresh(ts) {
		return b, errCheckoutNode
	}
	b.Head = head.Header.Raw.Number
	b.Through = b.Head
	// Re-read the entire open window on each pass. The index may lag the
	// SolidityNode. Keep scanning past expiry, but never enlarge the pay window.
	b.ThroughTime = ts.Add(-30 * time.Minute)
	if since.IsZero() {
		since = ts.Add(-time.Minute)
	}
	if since.After(ts) {
		since = ts
	}
	q := url.Values{"only_confirmed": {"true"}, "only_to": {"true"}, "contract_address": {tronUSDT}, "order_by": {"block_timestamp,asc"}, "limit": {"200"}, "min_timestamp": {strconv.FormatInt(since.UnixMilli(), 10)}, "max_timestamp": {strconv.FormatInt(ts.UnixMilli(), 10)}}
	for page := 0; page < 20; page++ {
		var response struct {
			Success bool `json:"success"`
			Data    []struct {
				ID    string `json:"transaction_id"`
				To    string `json:"to"`
				Type  string `json:"type"`
				Value string `json:"value"`
				Token struct {
					Address string `json:"address"`
				} `json:"token_info"`
			} `json:"data"`
			Meta struct {
				Fingerprint string `json:"fingerprint"`
				Links       struct {
					Next string `json:"next"`
				} `json:"links"`
			} `json:"meta"`
		}
		if n.tronRead(ctx, "/v1/accounts/"+n.address+"/transactions/trc20?"+q.Encode(), &response) != nil || !response.Success || response.Data == nil {
			return b, errCheckoutNode
		}
		for _, row := range response.Data {
			amount, err := strconv.ParseInt(row.Value, 10, 64)
			if err != nil || amount <= 0 || !wanted[amount] || row.To != n.address || row.Token.Address != tronUSDT || !strings.EqualFold(row.Type, "transfer") {
				continue
			}
			hash, err := hex.DecodeString(row.ID)
			if err != nil || len(hash) != 32 {
				return b, errCheckoutNode
			}
			var r tronReceipt
			if n.tronRead(ctx, "/walletsolidity/gettransactioninfobyid?value="+row.ID, &r) != nil || !r.verified(row.ID, n.address, amount) || r.Block > b.Head || r.Timestamp > ts.UnixMilli() {
				return b, errCheckoutNode
			}
			b.Transfers = append(b.Transfers, CheckoutTransfer{row.ID, amount, r.Block, time.UnixMilli(r.Timestamp)})
			// Commit a bounded batch before the scan timeout. Keep the window
			// open for the remaining orders, even if their payment time has ended.
			if (n.apiKey == "" && len(b.Transfers) >= 6) || len(b.Transfers) >= 20 {
				b.ThroughTime = time.Time{}
				return b, nil
			}
		}
		if response.Meta.Links.Next == "" && len(response.Data) < 200 {
			return b, nil
		}
		if response.Meta.Fingerprint == "" || response.Meta.Fingerprint == q.Get("fingerprint") {
			return b, errCheckoutNode
		}
		q.Set("fingerprint", response.Meta.Fingerprint)
	}
	return b, errCheckoutNode
}
