package main

import (
	"database/sql"

	"github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/cryptopay"
	"github.com/Wei-Shaw/sub2api/internal/cryptopayhost"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/redis/go-redis/v9"
)

type localCryptoRuntime struct {
	CryptoService        *cryptopay.Service
	CryptoHandler        *handler.CryptoHandler
	CryptoDepositHandler *handler.CryptoDepositHandler
}

func provideLocalCryptoRuntime(
	cfg *config.Config,
	db *sql.DB,
	client *ent.Client,
	settings *service.SettingService,
	payments *service.PaymentService,
	totp *service.TotpService,
	email *service.EmailService,
	rdb *redis.Client,
) localCryptoRuntime {
	rt := cryptopayhost.BuildRuntime(cryptopayhost.RuntimeDeps{
		Config:   cfg,
		DB:       db,
		Client:   client,
		Settings: settings,
		Payments: payments,
		Email:    email,
		Redis:    rdb,
	})
	return localCryptoRuntime{
		CryptoService:        rt.Service,
		CryptoHandler:        handler.NewCryptoHandler(rt.Addresses, settings, rt.Service, totp, cfg),
		CryptoDepositHandler: handler.NewCryptoDepositHandler(rt.Service),
	}
}
