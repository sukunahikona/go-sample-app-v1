package user

import (
	"context"
	"errors"
	"slices"
	"testing"

	model "go-sample-app-v1/models/user"
)

type fakeDirectory struct {
	email    string
	accounts []model.Account
	err      error
}

func (f *fakeDirectory) List(context.Context) ([]model.Account, error) { return f.accounts, f.err }

func (f *fakeDirectory) Create(_ context.Context, email string) (string, error) {
	f.email = email
	return "sub-1", f.err
}

type fakeStore struct {
	admins     []string
	registered []string
	added      []string
	err        error
}

func (f *fakeStore) Register(_ context.Context, sub string) error {
	f.registered = append(f.registered, sub)
	return f.err
}

func (f *fakeStore) RolesOf(context.Context, string) ([]string, error) { return nil, f.err }

func (f *fakeStore) SubsWithRole(context.Context, string) ([]string, error) { return f.admins, f.err }

func (f *fakeStore) AddRole(_ context.Context, sub, role string) error {
	f.added = append(f.added, sub+":"+role)
	return f.err
}

func TestCreate(t *testing.T) {
	for _, tt := range []struct {
		admin bool
		want  []string
	}{
		{admin: true, want: []string{"sub-1:admin"}},
		{admin: false},
	} {
		d, s := &fakeDirectory{}, &fakeStore{}
		if err := NewService(d, s).Create(context.Background(), " a@example.com ", tt.admin); err != nil {
			t.Fatal(err)
		}
		if d.email != "a@example.com" || !slices.Equal(s.registered, []string{"sub-1"}) || !slices.Equal(s.added, tt.want) {
			t.Errorf("admin=%v: got %q, %v, %v", tt.admin, d.email, s.registered, s.added)
		}
	}
}

func TestCreateInvalid(t *testing.T) {
	for _, email := range []string{"", "abc", "A <a@example.com>"} {
		d := &fakeDirectory{}
		var invalid ValidationErrors
		if err := NewService(d, &fakeStore{}).Create(context.Background(), email, false); !errors.As(err, &invalid) {
			t.Errorf("%q: got %v", email, err)
		}
		if d.email != "" {
			t.Errorf("%q: must not reach the directory", email)
		}
	}
}

func TestCreateExisting(t *testing.T) {
	var invalid ValidationErrors
	s := &fakeStore{}
	err := NewService(&fakeDirectory{err: model.ErrExists}, s).Create(context.Background(), "a@example.com", true)
	if !errors.As(err, &invalid) || invalid["Email"] == "" {
		t.Errorf("got %v", err)
	}
	// 登録済みのユーザーには、何もしない。
	if len(s.registered) != 0 || len(s.added) != 0 {
		t.Errorf("registered %v, added %v", s.registered, s.added)
	}
}

func TestList(t *testing.T) {
	d := &fakeDirectory{accounts: []model.Account{{Sub: "1"}, {Sub: "2"}}}
	accounts, err := NewService(d, &fakeStore{admins: []string{"2"}}).List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if accounts[0].Admin || !accounts[1].Admin {
		t.Errorf("got %+v", accounts)
	}
}
