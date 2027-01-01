package config

import (
	"errors"
	"fmt"
	"strings"
)

// Auth はログイン（Cognito）の設定。
type Auth struct {
	// Disabled はログインを省略する（手元の開発用）。
	Disabled bool

	// Issuer は ID トークンの発行者。ここから各エンドポイントと公開鍵を取得する。
	Issuer       string
	Region       string
	UserPoolID   string
	ClientID     string
	ClientSecret string
	// DomainURL はログイン画面の URL。ログアウトに使う。
	DomainURL string
	// AppURL はこのアプリの URL。ログイン後の戻り先を組み立てる。
	AppURL string
	// SessionKey は Cookie の署名と暗号化に使う鍵。
	SessionKey string
}

// LoadAuth は環境変数から設定を読む。
// 設定の漏れでログインなしの公開にならないように、省略するには AUTH_DISABLED=true が必要。
func LoadAuth(getenv func(string) string) (Auth, error) {
	if getenv("AUTH_DISABLED") == "true" {
		if getenv("RUN_MODE") == "prod" {
			return Auth{}, errors.New("AUTH_DISABLED cannot be used when RUN_MODE=prod")
		}
		return Auth{Disabled: true}, nil
	}

	var missing []string
	required := func(name string) string {
		v := getenv(name)
		if v == "" {
			missing = append(missing, name)
		}
		return v
	}
	a := Auth{
		Region:       required("AWS_REGION"),
		UserPoolID:   required("COGNITO_USER_POOL_ID"),
		ClientID:     required("COGNITO_CLIENT_ID"),
		ClientSecret: required("COGNITO_CLIENT_SECRET"),
		DomainURL:    strings.TrimSuffix(required("COGNITO_DOMAIN_URL"), "/"),
		AppURL:       strings.TrimSuffix(required("APP_URL"), "/"),
		SessionKey:   required("SESSION_KEY"),
	}
	if len(missing) > 0 {
		return Auth{}, fmt.Errorf("missing %s (set AUTH_DISABLED=true to run without login)", strings.Join(missing, ", "))
	}
	if len(a.SessionKey) < 32 {
		return Auth{}, errors.New("SESSION_KEY must be at least 32 characters")
	}
	a.Issuer = fmt.Sprintf("https://cognito-idp.%s.amazonaws.com/%s", a.Region, a.UserPoolID)
	return a, nil
}
