package routers

import (
	stdcontext "context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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

func newAuthService(t *testing.T) *authservice.Service {
	t.Helper()
	issuer := &oidctest.Server{}
	server := httptest.NewServer(issuer)
	t.Cleanup(server.Close)
	issuer.SetIssuer(server.URL)

	a, err := authservice.NewService(config.Auth{Issuer: server.URL, SessionKey: strings.Repeat("k", 32)})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestRequireLogin(t *testing.T) {
	a := newAuthService(t)

	// ログインなしで使えるパス以外は、/login に送る。
	for _, path := range []string{"/dashboard", "/dashboard/", "/tasks", "/tasks/1/edit", "/users", "//", "/unknown"} {
		if _, rec := serve(a, fakeRoles{}, path); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/login" {
			t.Errorf("%s: got %d %q", path, rec.Code, rec.Header().Get("Location"))
		}
	}
	for _, path := range []string{"/", "/login", "/auth/callback"} {
		if _, rec := serve(a, fakeRoles{}, path); rec.Header().Get("Location") != "" {
			t.Errorf("%s: must be public", path)
		}
	}
}

func TestRequireLoginRoles(t *testing.T) {
	a := newAuthService(t)
	cookie, err := a.NewSessionCookie(model.User{Sub: "1", Email: "a@example.com"})
	if err != nil {
		t.Fatal(err)
	}

	// 同じ Cookie でも、ロールはそのときの DB の内容になる。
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
	sysadmin, err := a.NewSessionCookie(model.User{Sub: "9", Email: "s@example.com", Sysadmin: true})
	if err != nil {
		t.Fatal(err)
	}
	sysadminCtx, _ := serve(a, fakeRoles{}, "/users", sysadmin)
	if u, ok := base.CurrentUser(sysadminCtx); !ok || !u.Admin() {
		t.Errorf("sysadmin: got %+v, %v", u, ok)
	}

	// users にいない利用者は、Cookie があってもログインしていないものとして扱う。
	removed, rec := serve(a, fakeRoles{err: model.ErrNotFound}, "/dashboard", cookie)
	if _, ok := base.CurrentUser(removed); ok || rec.Header().Get("Location") != "/login" {
		t.Errorf("removed: got %q, %v", rec.Header().Get("Location"), ok)
	}
	if c := rec.Result().Cookies(); len(c) != 1 || c[0].Name != authservice.SessionCookie || c[0].MaxAge >= 0 {
		t.Errorf("removed: cookie must be deleted: %v", c)
	}
	// sysadmin は users にいなくても使える。
	unregistered, _ := serve(a, fakeRoles{err: model.ErrNotFound}, "/users", sysadmin)
	if u, ok := base.CurrentUser(unregistered); !ok || !u.Admin() {
		t.Errorf("unregistered sysadmin: got %+v, %v", u, ok)
	}

	// ロールを読めないときは、先に進めない。
	ctx, rec := serve(a, fakeRoles{err: errors.New("db down")}, "/users", cookie)
	if _, ok := base.CurrentUser(ctx); ok || rec.Code != http.StatusInternalServerError {
		t.Errorf("got %d, %v", rec.Code, ok)
	}
}

func TestRequireLoginDisabled(t *testing.T) {
	a, err := authservice.NewService(config.Auth{Disabled: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, rec := serve(a, fakeRoles{err: errors.New("must not be called")}, "/users")
	u, ok := base.CurrentUser(ctx)
	if !ok || !u.Admin() || rec.Header().Get("Location") != "" {
		t.Errorf("got %+v, %v", u, ok)
	}
}
