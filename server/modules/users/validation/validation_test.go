package validation

import (
	"testing"

	"financaspro/server/modules/users/types"
)

func strPtr(s string) *string { return &s }

func TestUpdateProfile(t *testing.T) {
	cases := []struct {
		name    string
		req     types.UpdateProfileRequest
		wantErr bool
		check   func(t *testing.T, r *types.UpdateProfileRequest)
	}{
		{
			name: "happy path theme light",
			req:  types.UpdateProfileRequest{ThemePreference: strPtr("light"), DisplayName: strPtr("  Ana  ")},
			check: func(t *testing.T, r *types.UpdateProfileRequest) {
				if r.DisplayName == nil || *r.DisplayName != "Ana" {
					t.Errorf("DisplayName=%v", r.DisplayName)
				}
			},
		},
		{name: "theme dark", req: types.UpdateProfileRequest{ThemePreference: strPtr("dark")}},
		{name: "theme system", req: types.UpdateProfileRequest{ThemePreference: strPtr("system")}},
		{name: "sem campos ok", req: types.UpdateProfileRequest{}},
		{name: "theme invalido", req: types.UpdateProfileRequest{ThemePreference: strPtr("solarized")}, wantErr: true},
		{
			name: "displayName so espacos vira string vazia trimada",
			req:  types.UpdateProfileRequest{DisplayName: strPtr("   ")},
			check: func(t *testing.T, r *types.UpdateProfileRequest) {
				if r.DisplayName == nil || *r.DisplayName != "" {
					t.Errorf("DisplayName=%v, want empty string", r.DisplayName)
				}
			},
		},
		{
			name: "avatarURL sem validacao",
			req:  types.UpdateProfileRequest{AvatarURL: strPtr("https://x.com/a.png")},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := c.req
			err := UpdateProfile(&r)
			if (err != nil) != c.wantErr {
				t.Errorf("UpdateProfile() err=%v, wantErr=%v", err, c.wantErr)
			}
			if err == nil && c.check != nil {
				c.check(t, &r)
			}
		})
	}
}
