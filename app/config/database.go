// Package config は環境変数から設定を読む。
package config

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// DatabaseURL は DB の接続文字列を返す。
// DATABASE_URL があればそのまま使う（ローカルの docker compose）。
// なければ DB_HOST などから組み立てる（AWS の ECS）。
func DatabaseURL(getenv func(string) string) (string, error) {
	if v := getenv("DATABASE_URL"); v != "" {
		return v, nil
	}

	var missing []string
	required := func(key string) string {
		v := getenv(key)
		if v == "" {
			missing = append(missing, key)
		}
		return v
	}
	host := required("DB_HOST")
	name := required("DB_NAME")
	user := required("DB_USER")
	password := required("DB_PASSWORD")
	if len(missing) > 0 {
		return "", fmt.Errorf("set DATABASE_URL, or these environment variables: %s", strings.Join(missing, ", "))
	}

	port := getenv("DB_PORT")
	if port == "" {
		port = "5432"
	}

	// 指定がなければ、サーバー証明書まで検証する。
	sslmode := getenv("DB_SSLMODE")
	if sslmode == "" {
		sslmode = "verify-full"
	}
	query := url.Values{"sslmode": {sslmode}}
	if cert := getenv("DB_SSLROOTCERT"); cert != "" {
		query.Set("sslrootcert", cert)
	}

	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + name,
		RawQuery: query.Encode(),
	}
	return u.String(), nil
}
