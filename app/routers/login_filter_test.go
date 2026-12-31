package routers

import (
	stdcontext "context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go-sample-app-v1/config"
	"go-sample-app-v1/controllers/base"
	model "go-sample-app-v1/models/user"
	authservice "go-sample-app-v1/services/auth"

	"github.com/beego/beego/v2/server/web/context"
	"github.com/coreos/go-oidc/v3/oidc/oidctest"
)

type fakeRoles struct {
	roles map[string][]string
	err   error
}

func (f fakeRoles) RolesOf(_ stdcontext.Context, sub string) ([]string, error) {
	return f.roles[sub], f.err
}

// fakeSessions は DB の代わりに、セッションをメモリに持つ。
type fakeSessions struct {
	sessions map[string]model.Session
	err      error
}

func (f *fakeSessions) Create(_ stdcontext.Context, idHash string, s model.Session) error {
	f.sessions[idHash] = s
	return nil
}

func (f *fakeSessions) Find(_ stdcontext.Context, idHash string) (model.Session, error) {
	s, ok := f.sessions[idHash]
	if f.err != nil {
		return model.Session{}, f.err
	}
	if !ok {
		return model.Session{}, model.ErrNotFound
	}
	return s, nil
}

func (f *fakeSessions) Update(_ stdcontext.Context, idHash string, s model.Session) error {
	f.sessions[idHash] = s
	return nil
}

func (f *fakeSessions) Delete(_ stdcontext.Context, idHash string) error {
	delete(f.sessions, idHash)
	return nil
}

func serve(a *authservice.Service, roles roleReader, path string, cookies ...*http.Cookie) (*context.Context, *httptest.ResponseRecorder) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	ctx := context.NewContext()
	ctx.Reset(rec, req)
	requireLogin(a, roles)(ctx)
	return ctx, rec
}

func newAuthService(t *testing.T) (*authservice.Service, *fakeSessions) {
	t.Helper()
	issuer := &oidctest.Server{}
	server := httptest.NewServer(issuer)
	t.Cleanup(server.Close)
	issuer.SetIssuer(server.URL)

	sessions := &fakeSessions{sessions: map[string]model.Session{}}
	a, err := authservice.NewService(config.Auth{Issuer: server.URL, SessionKey: strings.Repeat("k", 32)}, sessions)
	if err != nil {
		t.Fatal(err)
	}
	return a, sessions
}

func login(t *testing.T, a *authservice.Service, u model.User) *http.Cookie {
	t.Helper()
	return loginUntil(t, a, u, time.Now().Add(time.Hour))
}

// loginUntil は refreshTime を過ぎると Cognito に確認するセッションを作る。
func loginUntil(t *testing.T, a *authservice.Service, u model.User, refreshTime time.Time) *http.Cookie {
	t.Helper()
	cookie, err := a.StartSession(stdcontext.Background(), authservice.Login{User: u, RefreshToken: "r", RefreshTime: refreshTime})
	if err != nil {
		t.Fatal(err)
	}
	return cookie
}

func TestRequireLoginRefreshFails(t *testing.T) {
	a, _ := newAuthService(t)
	// テスト用の発行者はトークンを返さないので、取り直しは失敗する。
	cookie := loginUntil(t, a, model.User{Sub: "1", Email: "a@example.com"}, time.Now().Add(-time.Second))

	if ctx, rec := serve(a, fakeRoles{}, "/dashboard", cookie); rec.Code != http.StatusInternalServerError {
		_, ok := base.CurrentUser(ctx)
		t.Errorf("got %d, %v", rec.Code, ok)
	}
	// ログアウトは、Cognito に確認できなくても使える。
	ctx, rec := serve(a, fakeRoles{}, "/logout", cookie)
	if _, ok := base.CurrentUser(ctx); ok || rec.Code != http.StatusOK {
		t.Errorf("logout: got %d, %v", rec.Code, ok)
	}
}

func TestRequireLogin(t *testing.T) {
	a, _ := newAuthService(t)

	// ログインなしで使えるパス以外は、/login に送る。知らないセッション ID の Cookie でも同じ。
	unknown := &http.Cookie{Name: authservice.SessionCookie, Value: "unknown"}
	for _, path := range []string{"/dashboard", "/dashboard/", "/tasks", "/tasks/1/edit", "/users", "//", "/unknown"} {
		for _, cookies := range [][]*http.Cookie{nil, {unknown}} {
			if _, rec := serve(a, fakeRoles{}, path, cookies...); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/login" {
				t.Errorf("%s: got %d %q", path, rec.Code, rec.Header().Get("Location"))
			}
		}
	}
	for _, path := range []string{"/", "/login", "/auth/callback", "/logout"} {
		if _, rec := serve(a, fakeRoles{}, path); rec.Header().Get("Location") != "" {
			t.Errorf("%s: must be public", path)
		}
	}
}

func TestRequireLoginRoles(t *testing.T) {
	a, sessions := newAuthService(t)
	cookie := login(t, a, model.User{Sub: "1", Email: "a@example.com"})

	// 同じセッションでも、ロールはそのときの DB の内容になる。
	for _, tt := range []struct {
		roles map[string][]string
		admin bool
	}{
		{roles: map[string][]string{"1": {model.RoleAdmin}}, admin: true},
		{roles: map[string][]string{"2": {model.RoleAdmin}}, admin: false},
	} {
		ctx, _ := serve(a, fakeRoles{roles: tt.roles}, "/users", cookie)
		if u, ok := base.CurrentUser(ctx); !ok || u.Admin() != tt.admin {
			t.Errorf("%v: got %+v, %v", tt.roles, u, ok)
		}
	}

	// sysadmin は、ロールがなくても管理者の権限を使える。
	sysadmin := login(t, a, model.User{Sub: "9", Email: "s@example.com", Sysadmin: true})
	sysadminCtx, _ := serve(a, fakeRoles{}, "/users", sysadmin)
	if u, ok := base.CurrentUser(sysadminCtx); !ok || !u.Admin() {
		t.Errorf("sysadmin: got %+v, %v", u, ok)
	}

	// users にいない利用者は、ログインしていないものとして扱う。
	removed, rec := serve(a, fakeRoles{err: model.ErrNotFound}, "/dashboard", cookie)
	if _, ok := base.CurrentUser(removed); ok || rec.Header().Get("Location") != "/login" {
		t.Errorf("removed: got %q, %v", rec.Header().Get("Location"), ok)
	}

	// ロールやセッションを読めないときは、先に進めない。
	ctx, rec := serve(a, fakeRoles{err: errors.New("db down")}, "/users", cookie)
	if _, ok := base.CurrentUser(ctx); ok || rec.Code != http.StatusInternalServerError {
		t.Errorf("roles: got %d, %v", rec.Code, ok)
	}
	sessions.err = errors.New("db down")
	ctx, rec = serve(a, fakeRoles{}, "/users", cookie)
	if _, ok := base.CurrentUser(ctx); ok || rec.Code != http.StatusInternalServerError {
		t.Errorf("session: got %d, %v", rec.Code, ok)
	}
}

func TestRequireLoginDisabled(t *testing.T) {
	a, err := authservice.NewService(config.Auth{Disabled: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, rec := serve(a, fakeRoles{err: errors.New("must not be called")}, "/users")
	u, ok := base.CurrentUser(ctx)
	if !ok || !u.Admin() || rec.Header().Get("Location") != "" {
		t.Errorf("got %+v, %v", u, ok)
	}
}
