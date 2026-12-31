package config

type MobileAppleConfig struct {
	Enabled       bool   `mapstructure:"enabled"`
	TeamID        string `mapstructure:"team_id"`
	KeyID         string `mapstructure:"key_id"`
	ClientID      string `mapstructure:"client_id"`
	PrivateKeyPEM string `mapstructure:"private_key_pem" json:"-"`
}
