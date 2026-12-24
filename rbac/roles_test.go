package rbac

import "testing"

func TestIsModeratorOrHigher(t *testing.T) {
	for _, tc := range []struct {
		name        string
		roles       []string
		super, want bool
	}{
		{"none", nil, false, false}, {"user", []string{"user"}, false, false}, {"moderator", []string{RoleModerator}, false, true}, {"admin", []string{RoleAdmin}, false, true}, {"owner", []string{RoleOwner}, false, true}, {"mixed", []string{"user", RoleAdmin}, false, true}, {"scoped", []string{"moderator@chat:1", "admin@chat:1", "owner@chat:1"}, false, false}, {"case sensitive", []string{"Admin"}, false, false}, {"superuser", nil, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsModeratorOrHigher(tc.roles, tc.super); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
