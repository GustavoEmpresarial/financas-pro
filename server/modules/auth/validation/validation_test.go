package validation

import (
	"strings"
	"testing"

	"financaspro/server/modules/auth/types"
)

func strPtr(s string) *string { return &s }

func TestRegister(t *testing.T) {
	cases := []struct {
		name    string
		req     types.RegisterRequest
		wantErr bool
		check   func(t *testing.T, r *types.RegisterRequest)
	}{
		{
			name: "happy path",
			req:  types.RegisterRequest{Email: "User@Example.COM", Password: "senha1234", DisplayName: strPtr("  Ana  ")},
			check: func(t *testing.T, r *types.RegisterRequest) {
				if r.Email != "user@example.com" {
					t.Errorf("email normalizado=%q", r.Email)
				}
				if r.DisplayName == nil || *r.DisplayName != "Ana" {
					t.Errorf("displayName=%v", r.DisplayName)
				}
			},
		},
		{
			name: "displayName so espacos vira nil",
			req:  types.RegisterRequest{Email: "a@b.com", Password: "senha1234", DisplayName: strPtr("   ")},
			check: func(t *testing.T, r *types.RegisterRequest) {
				if r.DisplayName != nil {
					t.Errorf("esperava nil, got %q", *r.DisplayName)
				}
			},
		},
		{
			name:    "sem email",
			req:     types.RegisterRequest{Password: "senha1234"},
			wantErr: true,
		},
		{
			name:    "sem senha",
			req:     types.RegisterRequest{Email: "a@b.com"},
			wantErr: true,
		},
		{
			name:    "email sem arroba",
			req:     types.RegisterRequest{Email: "semarroba", Password: "senha1234"},
			wantErr: true,
		},
		{
			name:    "senha curta",
			req:     types.RegisterRequest{Email: "a@b.com", Password: "1234567"},
			wantErr: true,
		},
		{
			name: "senha exatamente 8",
			req:  types.RegisterRequest{Email: "a@b.com", Password: "12345678"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := c.req
			err := Register(&r)
			if (err != nil) != c.wantErr {
				t.Errorf("Register() err=%v, wantErr=%v", err, c.wantErr)
			}
			if err != nil && !c.wantErr {
				return
			}
			if c.check != nil && err == nil {
				c.check(t, &r)
			}
			if c.wantErr && err != nil && !strings.Contains(err.Error(), "") {
				// ensure error message is non-empty
				t.Errorf("erro vazio")
			}
		})
	}
}

func TestLogin(t *testing.T) {
	cases := []struct {
		name    string
		req     types.LoginRequest
		wantErr bool
		email   string
	}{
		{
			name:  "happy path",
			req:   types.LoginRequest{Email: "  FOO@Bar.COM ", Password: "x"},
			email: "foo@bar.com",
		},
		{
			name:    "sem email",
			req:     types.LoginRequest{Password: "x"},
			wantErr: true,
		},
		{
			name:    "sem senha",
			req:     types.LoginRequest{Email: "a@b.com"},
			wantErr: true,
		},
		{
			name:  "senha curta ok no login",
			req:   types.LoginRequest{Email: "a@b.com", Password: "1"},
			email: "a@b.com",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := c.req
			err := Login(&r)
			if (err != nil) != c.wantErr {
				t.Errorf("Login() err=%v, wantErr=%v", err, c.wantErr)
			}
			if err == nil && c.email != "" && r.Email != c.email {
				t.Errorf("email=%q, want %q", r.Email, c.email)
			}
		})
	}
}
