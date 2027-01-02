package user

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	model "go-sample-app-v1/models/user"
)

type fakeDirectory struct {
	email    string
	accounts []model.Account
	err      error
}

func (f *fakeDirectory) List(context.Context) ([]model.Account, error) { return f.accounts, f.err }

func (f *fakeDirectory) Find(_ context.Context, sub string) (model.Account, error) {
	for _, a := range f.accounts {
		if a.Sub == sub {
			return a, f.err
		}
	}
	return model.Account{}, model.ErrNotFound
}

func (f *fakeDirectory) Create(_ context.Context, email string) (string, error) {
	f.email = email
	return "sub-1", f.err
}

type fakeStore struct {
	admins     []string
	registered []string
	added      []string
	profiles   map[string]model.Profile
	saved      map[string]model.Profile
	err        error
}

func (f *fakeStore) Register(_ context.Context, sub string) error {
	f.registered = append(f.registered, sub)
	return f.err
}

// RolesOf と ProfileOf は、profiles にいるユーザーを登録済みとする。
func (f *fakeStore) RolesOf(_ context.Context, sub string) ([]string, error) {
	if _, ok := f.profiles[sub]; !ok {
		return nil, model.ErrNotFound
	}
	return nil, f.err
}

func (f *fakeStore) SubsWithRole(context.Context, string) ([]string, error) { return f.admins, f.err }

func (f *fakeStore) AddRole(_ context.Context, sub, role string) error {
	f.added = append(f.added, sub+":"+role)
	return f.err
}

func (f *fakeStore) Profiles(context.Context) (map[string]model.Profile, error) {
	return f.profiles, f.err
}

func (f *fakeStore) ProfileOf(_ context.Context, sub string) (model.Profile, error) {
	p, ok := f.profiles[sub]
	if !ok {
		return model.Profile{}, model.ErrNotFound
	}
	return p, f.err
}

func (f *fakeStore) SaveProfile(_ context.Context, sub string, p model.Profile) error {
	if f.saved == nil {
		f.saved = map[string]model.Profile{}
	}
	f.saved[sub] = p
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
		if err := NewService(d, s).Create(context.Background(), " a@example.com ", tt.admin, model.Profile{}); err != nil {
			t.Fatal(err)
		}
		if d.email != "a@example.com" || !slices.Equal(s.registered, []string{"sub-1"}) || !slices.Equal(s.added, tt.want) {
			t.Errorf("admin=%v: got %q, %v, %v", tt.admin, d.email, s.registered, s.added)
		}
		// 個人情報がなければ、保存しない。
		if len(s.saved) != 0 {
			t.Errorf("saved %v", s.saved)
		}
	}
}

func TestCreateProfile(t *testing.T) {
	s := &fakeStore{}
	profile := model.Profile{Name: " 山田 太郎 ", Address: " 東京都 "}
	if err := NewService(&fakeDirectory{}, s).Create(context.Background(), "a@example.com", false, profile); err != nil {
		t.Fatal(err)
	}
	if want := (model.Profile{Name: "山田 太郎", Address: "東京都"}); s.saved["sub-1"] != want {
		t.Errorf("got %+v", s.saved)
	}
}

func TestCreateInvalid(t *testing.T) {
	for _, tt := range []struct {
		email   string
		profile model.Profile
		field   string
	}{
		{email: "", field: "Email"},
		{email: "abc", field: "Email"},
		{email: "A <a@example.com>", field: "Email"},
		{email: "a@example.com", profile: model.Profile{Name: strings.Repeat("あ", maxName+1)}, field: "Name"},
		{email: "a@example.com", profile: model.Profile{Address: strings.Repeat("あ", maxAddress+1)}, field: "Address"},
	} {
		d := &fakeDirectory{}
		var invalid ValidationErrors
		err := NewService(d, &fakeStore{}).Create(context.Background(), tt.email, false, tt.profile)
		if !errors.As(err, &invalid) || invalid[tt.field] == "" {
			t.Errorf("%s: got %v", tt.field, err)
		}
		if d.email != "" {
			t.Errorf("%s: must not reach the directory", tt.field)
		}
	}
}

func TestCreateExisting(t *testing.T) {
	var invalid ValidationErrors
	s := &fakeStore{}
	err := NewService(&fakeDirectory{err: model.ErrExists}, s).
		Create(context.Background(), "a@example.com", true, model.Profile{Name: "山田"})
	if !errors.As(err, &invalid) || invalid["Email"] == "" {
		t.Errorf("got %v", err)
	}
	// 登録済みのユーザーには、何もしない。
	if len(s.registered) != 0 || len(s.added) != 0 || len(s.saved) != 0 {
		t.Errorf("registered %v, added %v, saved %v", s.registered, s.added, s.saved)
	}
}

func TestList(t *testing.T) {
	d := &fakeDirectory{accounts: []model.Account{{Sub: "1"}, {Sub: "2"}}}
	s := &fakeStore{admins: []string{"2"}, profiles: map[string]model.Profile{"1": {Name: "山田"}}}
	accounts, err := NewService(d, s).List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// users にいない "2" は含めない。
	if len(accounts) != 1 || accounts[0].Sub != "1" || accounts[0].Admin || accounts[0].Name != "山田" {
		t.Errorf("got %+v", accounts)
	}
}

func TestFind(t *testing.T) {
	d := &fakeDirectory{accounts: []model.Account{{Sub: "1"}, {Sub: "2"}}}
	s := NewService(d, &fakeStore{profiles: map[string]model.Profile{"1": {Name: "山田"}}})
	if account, err := s.Find(context.Background(), "1"); err != nil || account.Name != "山田" {
		t.Errorf("got %+v, %v", account, err)
	}
	// Cognito にいても、users にいなければ扱わない。
	if _, err := s.Find(context.Background(), "2"); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestAdmit(t *testing.T) {
	for _, tt := range []struct {
		user     model.User
		want     error
		register []string
	}{
		{user: model.User{Sub: "1"}},
		{user: model.User{Sub: "2"}, want: model.ErrNotFound},
		// sysadmin は users にいなくても入れて、登録する。
		{user: model.User{Sub: "3", Sysadmin: true}, register: []string{"3"}},
	} {
		s := &fakeStore{profiles: map[string]model.Profile{"1": {}}}
		err := NewService(&fakeDirectory{}, s).Admit(context.Background(), tt.user)
		if !errors.Is(err, tt.want) || !slices.Equal(s.registered, tt.register) {
			t.Errorf("%s: got %v, %v", tt.user.Sub, err, s.registered)
		}
	}
}

func TestUpdateProfile(t *testing.T) {
	s := &fakeStore{profiles: map[string]model.Profile{"1": {}}}
	if err := NewService(&fakeDirectory{}, s).UpdateProfile(context.Background(), "1", model.Profile{Name: " 山田 "}); err != nil {
		t.Fatal(err)
	}
	if s.saved["1"].Name != "山田" || len(s.registered) != 0 {
		t.Errorf("got %+v, %v", s.saved, s.registered)
	}

	// users にいないユーザーは、登録も保存もしない。
	err := NewService(&fakeDirectory{}, s).UpdateProfile(context.Background(), "2", model.Profile{Name: "山田"})
	if !errors.Is(err, model.ErrNotFound) || len(s.registered) != 0 || len(s.saved) != 1 {
		t.Errorf("got %v, %v, %v", err, s.registered, s.saved)
	}
}
