package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"go-sample-app-v1/config"
	model "go-sample-app-v1/models/user"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/coreos/go-oidc/v3/oidc/oidctest"
	"golang.org/x/oauth2"
)

// fakeIssuer は Cognito の代わりに、公開鍵とトークンのエンドポイントを返す。
type fakeIssuer struct {
	url       string
	key       *rsa.PrivateKey
	nonce     string
	challenge string
	groups    []string
}

func newFakeIssuer(t *testing.T) *fakeIssuer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeIssuer{key: key}
	oidcServer := &oidctest.Server{PublicKeys: []oidctest.PublicKey{{PublicKey: key.Public(), KeyID: "k1", Algorithm: oidc.RS256}}}

	mux := http.NewServeMux()
	mux.Handle("/", oidcServer)
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		if oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier")) != f.challenge {
			http.Error(w, "bad verifier", http.StatusBadRequest)
			return
		}
		groups, err := json.Marshal(f.groups)
		if err != nil {
			t.Error(err)
		}
		claims := fmt.Sprintf(`{"iss":%q,"aud":"client","sub":"1","exp":%d,"nonce":%q,"email":"a@example.com","cognito:groups":%s}`,
			f.url, time.Now().Add(time.Hour).Unix(), f.nonce, groups)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"access_token": "x",
			"token_type":   "Bearer",
			"id_token":     oidctest.SignIDToken(f.key, "k1", oidc.RS256, claims),
		})
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	f.url = server.URL
	oidcServer.SetIssuer(server.URL)
	return f
}

func newTestService(t *testing.T, issuer string) *Service {
	t.Helper()
	s, err := NewService(config.Auth{
		Issuer:       issuer,
		ClientID:     "client",
		ClientSecret: "secret",
		DomainURL:    "https://login.example.com",
		AppURL:       "https://app.example.com",
		SessionKey:   strings.Repeat("k", 32),
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// begin はログインを始めて、発行者が受け取る値を控える。
func begin(t *testing.T, s *Service, f *fakeIssuer) Attempt {
	t.Helper()
	raw, a := s.Begin()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	// ログイン画面は日本語で表示する。
	if got := u.Query().Get("lang"); got != "ja" {
		t.Errorf("lang = %q, want ja", got)
	}
	f.nonce = u.Query().Get("nonce")
	f.challenge = u.Query().Get("code_challenge")
	return a
}

func TestComplete(t *testing.T) {
	f := newFakeIssuer(t)
	s := newTestService(t, f.url)

	// グループで見るのは sysadmin だけで、ほかのグループはロールにしない。
	for _, tt := range []struct {
		groups   []string
		sysadmin bool
	}{
		{groups: nil, sysadmin: false},
		{groups: []string{"admin"}, sysadmin: false},
		{groups: []string{"admin", "sysadmin"}, sysadmin: true},
	} {
		f.groups = tt.groups
		a := begin(t, s, f)
		u, err := s.Complete(context.Background(), "code", a.State, a)
		if err != nil {
			t.Fatal(err)
		}
		if want := (model.User{Sub: "1", Email: "a@example.com", Sysadmin: tt.sysadmin}); !reflect.DeepEqual(u, want) {
			t.Errorf("%v: got %+v, want %+v", tt.groups, u, want)
		}
	}
}

func TestCompleteRejects(t *testing.T) {
	f := newFakeIssuer(t)
	s := newTestService(t, f.url)

	a := begin(t, s, f)
	if _, err := s.Complete(context.Background(), "code", "other", a); err == nil {
		t.Error("wrong state: want error")
	}

	a = begin(t, s, f)
	f.nonce = "other"
	if _, err := s.Complete(context.Background(), "code", a.State, a); err == nil {
		t.Error("wrong nonce: want error")
	}

	a = begin(t, s, f)
	a.Verifier = oauth2.GenerateVerifier()
	if _, err := s.Complete(context.Background(), "code", a.State, a); err == nil {
		t.Error("wrong verifier: want error")
	}
}

func TestSessionCookie(t *testing.T) {
	s := newTestService(t, newFakeIssuer(t).url)
	want := model.User{Sub: "1", Email: "a@example.com", Sysadmin: true}
	// ロールは Cookie に入らない。
	cookie, err := s.NewSessionCookie(model.User{Sub: want.Sub, Email: want.Email, Sysadmin: true, Roles: []string{model.RoleAdmin}})
	if err != nil {
		t.Fatal(err)
	}
	if !cookie.Secure || !cookie.HttpOnly {
		t.Errorf("cookie must be Secure and HttpOnly: %+v", cookie)
	}

	request := func(value string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.AddCookie(&http.Cookie{Name: SessionCookie, Value: value})
		return r
	}
	if got, ok := s.CurrentUser(request(cookie.Value)); !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v", got, ok)
	}
	if _, ok := s.CurrentUser(request(cookie.Value[:len(cookie.Value)-4] + "AAAA")); ok {
		t.Error("tampered cookie must be rejected")
	}

	old, err := s.NewSessionCookie(model.User{Email: "a@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.CurrentUser(request(old.Value)); ok {
		t.Error("cookie without sub must be rejected")
	}
}
