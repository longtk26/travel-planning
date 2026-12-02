package configs

import (
	"fmt"
	"net/url"
	"strings"
)

// DSN is the connection string for the app: DB_URL when set (the same URL migrations use, e.g. a managed Postgres
// connection string with sslmode=require), else one built from the DB_* fields. Sessions always run in UTC.
func (d DatabaseConfig) DSN() (string, error) {
	if d.URL == "" {
		return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
			d.Host, d.User, d.Password, d.Name, d.Port, d.SSLMode), nil
	}
	u, err := url.Parse(d.URL)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Host == "" {
		return "", fmt.Errorf("DB_URL must be a postgres:// or postgresql:// URL")
	}
	q := u.Query()
	if !hasParam(q, "timezone") {
		q.Set("TimeZone", "UTC")
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func hasParam(q url.Values, name string) bool {
	for k := range q {
		if strings.EqualFold(k, name) {
			return true
		}
	}
	return false
}
