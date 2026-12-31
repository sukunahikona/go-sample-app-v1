package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"go-sample-app-v1/config"
	model "go-sample-app-v1/models/user"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/coreos/go-oidc/v3/oidc/oidctest"
	"golang.org/x/oauth2"
)

// fakeIssuer は Cognito の代わりに、公開鍵と、トークンの発行と無効化のエンドポイントを返す。
type fakeIssuer struct {
	url       string
	key       *rsa.PrivateKey
	sub       string
	nonce     string
	challenge string
	groups    []string

	// refreshStatus と refreshError を設定すると、トークンの取り直しを失敗させる。
	refreshStatus int
	refreshError  string
	refreshes     int
	revoked       []string
}

func newFakeIssuer(t *testing.T) *fakeIssuer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeIssuer{key: key, sub: "1"}
	oidcServer := &oidctest.Server{PublicKeys: []oidctest.PublicKey{{PublicKey: key.Public(), KeyID: "k1", Algorithm: oidc.RS256}}}

	mux := http.NewServeMux()
	mux.Handle("/", oidcServer)
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]string{"access_token": "x", "token_type": "Bearer"}
		nonce := f.nonce
		switch r.FormValue("grant_type") {
		case "authorization_code":
			if oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier")) != f.challenge {
				http.Error(w, "bad verifier", http.StatusBadRequest)
				return
			}
			response["refresh_token"] = "refresh-1"
		case "refresh_token":
			if f.refreshStatus != 0 {
				w.WriteHeader(f.refreshStatus)
				json.NewEncoder(w).Encode(map[string]string{"error": f.refreshError})
				return
			}
			if r.FormValue("refresh_token") != "refresh-1" {
				t.Errorf("unexpected refresh token %q", r.FormValue("refresh_token"))
			}
			f.refreshes++
			// Cognito と同じく、新しいリフレッシュトークンと nonce は返さない。
			nonce = ""
		}
		groups, err := json.Marshal(f.groups)
		if err != nil {
			t.Error(err)
		}
		claims := fmt.Sprintf(`{"iss":%q,"aud":"client","sub":%q,"exp":%d,"nonce":%q,"email":"a@example.com","cognito:groups":%s}`,
			f.url, f.sub, time.Now().Add(time.Hour).Unix(), nonce, groups)
		response["id_token"] = oidctest.SignIDToken(f.key, "k1", oidc.RS256, claims)
		json.NewEncoder(w).Encode(response)
	})
	mux.HandleFunc("/oauth2/revoke", func(w http.ResponseWriter, r *http.Request) {
		if id, secret, ok := r.BasicAuth(); !ok || id != "client" || secret != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		f.revoked = append(f.revoked, r.FormValue("token"))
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
		DomainURL:    issuer,
		AppURL:       "https://app.example.com",
		SessionKey:   strings.Repeat("k", 32),
	}, &fakeSessions{sessions: map[string]model.Session{}})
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
		got, err := s.Complete(context.Background(), "code", a.State, a)
		if err != nil {
			t.Fatal(err)
		}
		if want := (model.User{Sub: "1", Email: "a@example.com", Sysadmin: tt.sysadmin}); !reflect.DeepEqual(got.User, want) {
			t.Errorf("%v: got %+v, want %+v", tt.groups, got.User, want)
		}
		if got.RefreshToken != "refresh-1" {
			t.Errorf("refresh token = %q", got.RefreshToken)
		}
		if d := time.Until(got.RefreshTime); d <= 0 || d > time.Hour {
			t.Errorf("refresh in %v, want the ID token expiry", d)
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

// fakeSessions は DB の代わりに、セッションをメモリに持つ。
type fakeSessions struct {
	sessions map[string]model.Session
	err      error
}

func (f *fakeSessions) Create(_ context.Context, idHash string, s model.Session) error {
	f.sessions[idHash] = s
	return f.err
}

func (f *fakeSessions) Find(_ context.Context, idHash string) (model.Session, error) {
	s, ok := f.sessions[idHash]
	if f.err != nil {
		return model.Session{}, f.err
	}
	if !ok {
		return model.Session{}, model.ErrNotFound
	}
	return s, nil
}

func (f *fakeSessions) Update(_ context.Context, idHash string, s model.Session) error {
	f.sessions[idHash] = s
	return f.err
}

func (f *fakeSessions) Delete(_ context.Context, idHash string) error {
	delete(f.sessions, idHash)
	return f.err
}

func request(value string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: SessionCookie, Value: value})
	return r
}

// start は refreshTime に取り直すセッションを作る。
func start(t *testing.T, s *Service, refreshTime time.Time) (*http.Cookie, *fakeSessions) {
	t.Helper()
	cookie, err := s.StartSession(context.Background(), Login{
		User:         model.User{Sub: "1", Email: "a@example.com"},
		RefreshToken: "refresh-1",
		RefreshTime:  refreshTime,
	})
	if err != nil {
		t.Fatal(err)
	}
	return cookie, s.sessions.(*fakeSessions)
}

func TestSession(t *testing.T) {
	f := newFakeIssuer(t)
	s := newTestService(t, f.url)
	cookie, store := start(t, s, time.Now().Add(time.Hour))

	if !cookie.Secure || !cookie.HttpOnly || cookie.MaxAge != int(sessionTTL.Seconds()) {
		t.Errorf("unexpected cookie: %+v", cookie)
	}
	// DB には ID そのものではなく、ハッシュを保存する。
	if _, ok := store.sessions[cookie.Value]; ok || len(store.sessions) != 1 {
		t.Errorf("the raw session ID must not be stored")
	}
	saved := store.sessions[hashID(cookie.Value)]
	if d := time.Until(saved.ExpiresTime); d <= 0 || d > sessionTTL {
		t.Errorf("expires in %v", d)
	}
	// リフレッシュトークンは暗号化して保存する。
	if bytes.Contains(saved.RefreshToken, []byte("refresh-1")) {
		t.Error("the refresh token must be encrypted")
	}
	// ログインのたびに、違う ID になる。
	if other, _ := start(t, s, time.Now().Add(time.Hour)); other.Value == cookie.Value {
		t.Error("session ID must be new")
	}

	want := model.User{Sub: "1", Email: "a@example.com"}
	if got, ok, err := s.CurrentUser(request(cookie.Value)); err != nil || !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v, %v", got, ok, err)
	}
	if _, ok, err := s.CurrentUser(request("unknown")); ok || err != nil {
		t.Errorf("unknown ID: got %v, %v", ok, err)
	}
	if _, ok, err := s.CurrentUser(httptest.NewRequest(http.MethodGet, "/", nil)); ok || err != nil {
		t.Errorf("no cookie: got %v, %v", ok, err)
	}

	// ログアウトしたセッションは使えず、リフレッシュトークンも無効にする。
	if err := s.EndSession(request(cookie.Value)); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.CurrentUser(request(cookie.Value)); ok {
		t.Error("ended session must be rejected")
	}
	if !slices.Equal(f.revoked, []string{"refresh-1"}) {
		t.Errorf("revoked = %v", f.revoked)
	}

	// DB を読めないときは、ログインしていないことにせず、エラーにする。
	store.err = errors.New("db down")
	if _, ok, err := s.CurrentUser(request(cookie.Value)); ok || err == nil {
		t.Errorf("db error: got %v, %v", ok, err)
	}
}

func TestRefresh(t *testing.T) {
	f := newFakeIssuer(t)
	s := newTestService(t, f.url)
	cookie, store := start(t, s, time.Now().Add(-time.Second))
	expires := store.sessions[hashID(cookie.Value)].ExpiresTime

	// ID トークンの期限が過ぎていれば取り直して、グループの変更を反映する。
	f.groups = []string{"sysadmin"}
	for range 2 {
		u, ok, err := s.CurrentUser(request(cookie.Value))
		if err != nil || !ok || !u.Sysadmin {
			t.Fatalf("got %+v, %v, %v", u, ok, err)
		}
	}
	// 取り直したあとは、次の期限まで Cognito に確認しない。
	if f.refreshes != 1 {
		t.Errorf("refreshes = %d, want 1", f.refreshes)
	}
	// 取り直しても、セッションの期限は延びない。
	if !store.sessions[hashID(cookie.Value)].ExpiresTime.Equal(expires) {
		t.Error("the session must not be extended")
	}
}

func TestRefreshFails(t *testing.T) {
	for _, tt := range []struct {
		name    string
		change  func(f *fakeIssuer, s *Service)
		wantErr bool
		kept    bool
	}{
		// 期限切れ、無効化、ユーザーの停止は、ログアウトさせる。
		{name: "invalid_grant", change: func(f *fakeIssuer, _ *Service) {
			f.refreshStatus, f.refreshError = http.StatusBadRequest, "invalid_grant"
		}},
		// SESSION_KEY を変えると、保存したトークンは読めない。
		{name: "key changed", change: func(_ *fakeIssuer, s *Service) {
			s.tokens, _ = newTokenCipher(strings.Repeat("x", 32))
		}},
		// 一時的な失敗ではログアウトさせず、エラーにする。
		{name: "server error", change: func(f *fakeIssuer, _ *Service) {
			f.refreshStatus, f.refreshError = http.StatusInternalServerError, "server_error"
		}, wantErr: true, kept: true},
		{name: "other user", change: func(f *fakeIssuer, _ *Service) { f.sub = "2" }, wantErr: true, kept: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeIssuer(t)
			s := newTestService(t, f.url)
			cookie, store := start(t, s, time.Now().Add(-time.Second))
			tt.change(f, s)

			_, ok, err := s.CurrentUser(request(cookie.Value))
			if ok || (err != nil) != tt.wantErr {
				t.Errorf("got %v, %v", ok, err)
			}
			if _, kept := store.sessions[hashID(cookie.Value)]; kept != tt.kept {
				t.Errorf("session kept = %v, want %v", kept, tt.kept)
			}
		})
	}
}
