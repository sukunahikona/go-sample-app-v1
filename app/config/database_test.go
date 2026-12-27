package config

import (
	"net/url"
	"strings"
	"testing"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestDatabaseURLPrefersDatabaseURL(t *testing.T) {
	const want = "postgres://app:app@db:5432/app?sslmode=disable"

	got, err := DatabaseURL(env(map[string]string{"DATABASE_URL": want, "DB_HOST": "ignored"}))
	if err != nil || got != want {
		t.Fatalf("got %q, %v; want %q", got, err, want)
	}
}

func TestDatabaseURLFromParts(t *testing.T) {
	got, err := DatabaseURL(env(map[string]string{
		"DB_HOST":        "db.example.internal",
		"DB_NAME":        "app",
		"DB_USER":        "app",
		"DB_PASSWORD":    "p@ss/word",
		"DB_SSLROOTCERT": "/etc/ssl/certs/ca.pem",
	}))
	if err != nil {
		t.Fatal(err)
	}

	u, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	password, _ := u.User.Password()
	if u.Host != "db.example.internal:5432" || u.Path != "/app" || password != "p@ss/word" {
		t.Errorf("unexpected URL: host=%s path=%s password=%s", u.Host, u.Path, password)
	}
	if q := u.Query(); q.Get("sslmode") != "verify-full" || q.Get("sslrootcert") != "/etc/ssl/certs/ca.pem" {
		t.Errorf("unexpected query: %s", u.RawQuery)
	}
}

func TestDatabaseURLReportsMissingVariables(t *testing.T) {
	_, err := DatabaseURL(env(map[string]string{"DB_HOST": "db"}))
	if err == nil {
		t.Fatal("want error")
	}
	for _, key := range []string{"DB_NAME", "DB_USER", "DB_PASSWORD"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error %q does not mention %s", err, key)
		}
	}
}
