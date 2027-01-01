package config

import (
	"strings"
	"testing"
)

func authGetenv(m map[string]string) func(string) string {
	return func(name string) string { return m[name] }
}

func fullAuthEnv() map[string]string {
	return map[string]string{
		"AWS_REGION":            "ap-northeast-1",
		"COGNITO_USER_POOL_ID":  "pool",
		"COGNITO_CLIENT_ID":     "client",
		"COGNITO_CLIENT_SECRET": "secret",
		"COGNITO_DOMAIN_URL":    "https://example.auth.ap-northeast-1.amazoncognito.com/",
		"APP_URL":               "https://app.example.com/",
		"SESSION_KEY":           strings.Repeat("k", 32),
	}
}

func TestLoadAuth(t *testing.T) {
	a, err := LoadAuth(authGetenv(fullAuthEnv()))
	if err != nil {
		t.Fatal(err)
	}
	if a.Issuer != "https://cognito-idp.ap-northeast-1.amazonaws.com/pool" {
		t.Errorf("Issuer = %q", a.Issuer)
	}
	if a.AppURL != "https://app.example.com" {
		t.Errorf("AppURL = %q", a.AppURL)
	}
}

func TestLoadAuthFailsClosed(t *testing.T) {
	tests := map[string]map[string]string{
		"nothing is set":         {},
		"disabled in production": {"AUTH_DISABLED": "true", "RUN_MODE": "prod"},
	}
	short := fullAuthEnv()
	short["SESSION_KEY"] = "short"
	tests["short session key"] = short

	for name, m := range tests {
		if _, err := LoadAuth(authGetenv(m)); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestLoadAuthDisabled(t *testing.T) {
	a, err := LoadAuth(authGetenv(map[string]string{"AUTH_DISABLED": "true"}))
	if err != nil || !a.Disabled {
		t.Fatalf("got %+v, %v", a, err)
	}
}
