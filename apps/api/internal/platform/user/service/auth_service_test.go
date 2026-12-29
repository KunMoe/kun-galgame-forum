package service

import (
	"slices"
	"testing"

	authService "kun-galgame-api/internal/platform/auth/service"
	"kun-galgame-api/pkg/oauthclient"
)

func TestNewLoginUserProfileMergesSiteRoles(t *testing.T) {
	u := &oauthclient.UserInfo{
		ID:        7,
		Sub:       "uuid-7",
		Name:      "kun",
		Roles:     []string{"creator"},
		SiteRoles: []string{"moderator"},
	}

	got := authService.NewLoginUserProfile(u, "avatar.webp", 42)

	if want := []string{"creator", "moderator"}; !slices.Equal(got.Roles, want) {
		t.Fatalf("login response roles = %v, want the union %v", got.Roles, want)
	}
	if got.ID != 7 || got.Sub != "uuid-7" || got.Name != "kun" ||
		got.Avatar != "avatar.webp" || got.Moemoepoint != 42 {
		t.Fatalf("login profile passthrough wrong: %+v", got)
	}
}

func TestNewLoginUserProfilePlainUser(t *testing.T) {
	got := authService.NewLoginUserProfile(&oauthclient.UserInfo{ID: 1}, "", 0)
	if len(got.Roles) != 0 {
		t.Fatalf("plain user roles = %v, want empty", got.Roles)
	}
}
