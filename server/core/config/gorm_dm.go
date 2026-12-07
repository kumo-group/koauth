package config

import (
	"net"
	"net/url"
	"strings"
)

type Dm struct {
	GeneralDB `yaml:",inline" mapstructure:",squash"`
}

func (d *Dm) Dsn() string {
	query := "schema=" + url.QueryEscape(d.Dbname)
	if extra := strings.TrimPrefix(strings.TrimSpace(d.Config), "?"); extra != "" {
		query += "&" + extra
	}

	return (&url.URL{
		Scheme:   "dm",
		User:     url.UserPassword(d.Username, d.Password),
		Host:     net.JoinHostPort(d.Path, d.Port),
		RawQuery: query,
	}).String()
}
