package config

type Config struct {
	Enabled        bool   `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	Issuer         string `mapstructure:"issuer" json:"issuer" yaml:"issuer"`
	PrivateKeyPath string `mapstructure:"private-key-path" json:"privateKeyPath" yaml:"private-key-path"`
	KeyID          string `mapstructure:"key-id" json:"keyId" yaml:"key-id"`
}
