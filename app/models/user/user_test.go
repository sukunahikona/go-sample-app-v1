package user

import "testing"

func TestHasRole(t *testing.T) {
	for _, tt := range []struct {
		user User
		want bool
	}{
		{user: User{}, want: false},
		{user: User{Roles: []string{RoleAdmin}}, want: true},
		{user: User{Roles: []string{"other"}}, want: false},
		// sysadmin は、ロールがなくてもすべての権限を使える。
		{user: User{Sysadmin: true}, want: true},
	} {
		if got := tt.user.HasRole(RoleAdmin); got != tt.want {
			t.Errorf("%+v: got %v", tt.user, got)
		}
	}
}
