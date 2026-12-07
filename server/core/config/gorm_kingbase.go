package config

import (
	"net"
	"net/url"
	"strings"
)

type Kingbase struct {
	GeneralDB `yaml:",inline" mapstructure:",squash"`
}

func (k *Kingbase) Dsn() string {
	return (&url.URL{
		Scheme:   "kingbase",
		User:     url.UserPassword(k.Username, k.Password),
		Host:     net.JoinHostPort(k.Path, k.Port),
		Path:     "/" + k.Dbname,
		RawQuery: strings.TrimPrefix(strings.TrimSpace(k.Config), "?"),
	}).String()
}
