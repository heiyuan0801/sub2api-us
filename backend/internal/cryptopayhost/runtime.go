package cryptopayhost

import (
	"database/sql"

	"github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/cryptopay"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/redis/go-redis/v9"
)

// RuntimeDeps bundles the main-site dependencies wired into the cryptopay
// domain engine.
type RuntimeDeps struct {
	Config   *config.Config
	DB       *sql.DB
	Client   *ent.Client
	Settings *service.SettingService
	Payments *service.PaymentService
	Email    *service.EmailService
	Redis    *redis.Client
}

// Runtime holds the constructed cryptopay facade and address service exposed
// to HTTP handlers and server lifecycle cleanup.
type Runtime struct {
	Service   *cryptopay.Service
	Addresses *cryptopay.AddressService
}

// ExtractMasterKey returns the persistent installation encryption key only when
// backed by durable configuration state, keeping ephemeral keys fail-closed.
func ExtractMasterKey(cfg *config.Config) string {
	if cfg != nil && cfg.Totp.HasPersistentEncryptionKey() {
		return cfg.Totp.EncryptionKey
	}
	return ""
}

// BuildRuntime wires a complete local cryptopay runtime through narrow host
// adapters without exposing cryptopay subpackages to the main site.
func BuildRuntime(deps RuntimeDeps) Runtime {
	var store cryptopay.SettingStore
	if deps.Settings != nil {
		store = NewSettingStore(deps.Settings)
	}
	addrSvc := cryptopay.NewAddressService(deps.DB)
	creditor := cryptopay.NewDepositCreditor(NewEntBalanceOrderHost(deps.Client, deps.Payments), deps.DB)

	svc := cryptopay.NewService(deps.DB, store, creditor, addrSvc, cryptopay.ServiceOptions{
		MasterKey:   ExtractMasterKey(deps.Config),
		StatusRedis: deps.Redis,
	})
	var emailSender cryptopay.EmailSender
	if deps.Email != nil {
		emailSender = deps.Email
	}
	svc.SetEventNotifier(cryptopay.NewEventNotifier(store, emailSender))
	return Runtime{
		Service:   svc,
		Addresses: addrSvc,
	}
}
