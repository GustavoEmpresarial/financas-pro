package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"financaspro/server/shared/security"
)

func TestAuth(t *testing.T) {
	signer := security.NewSigner("test-secret")
	token, err := signer.Sign("user-1", "a@b.com")
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name       string
		authHeader string
		wantStatus int
		wantUser   string
	}{
		{name: "sem header", wantStatus: http.StatusUnauthorized},
		{name: "sem Bearer", authHeader: "Basic xyz", wantStatus: http.StatusUnauthorized},
		{name: "token invalido", authHeader: "Bearer not-a-jwt", wantStatus: http.StatusUnauthorized},
		{name: "token valido", authHeader: "Bearer " + token, wantStatus: http.StatusOK, wantUser: "user-1"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var gotUser string
			h := Auth(signer)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotUser = UserID(r.Context())
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if c.authHeader != "" {
				req.Header.Set("Authorization", c.authHeader)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != c.wantStatus {
				t.Fatalf("status = %d, esperava %d", rec.Code, c.wantStatus)
			}
			if gotUser != c.wantUser {
				t.Fatalf("userID = %q, esperava %q", gotUser, c.wantUser)
			}
		})
	}
}

func TestOptionalAuth(t *testing.T) {
	signer := security.NewSigner("test-secret")
	token, err := signer.Sign("user-2", "c@d.com")
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name       string
		authHeader string
		wantUser   string
	}{
		{name: "sem header", wantUser: ""},
		{name: "token invalido nao bloqueia", authHeader: "Bearer bad", wantUser: ""},
		{name: "token valido injeta", authHeader: "Bearer " + token, wantUser: "user-2"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var gotUser string
			h := OptionalAuth(signer)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotUser = UserID(r.Context())
				w.WriteHeader(http.StatusNoContent)
			}))

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if c.authHeader != "" {
				req.Header.Set("Authorization", c.authHeader)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusNoContent {
				t.Fatalf("status = %d, esperava 204", rec.Code)
			}
			if gotUser != c.wantUser {
				t.Fatalf("userID = %q, esperava %q", gotUser, c.wantUser)
			}
		})
	}
}

func TestWithUserID(t *testing.T) {
	ctx := WithUserID(httptest.NewRequest(http.MethodGet, "/", nil).Context(), "cron-user")
	if got := UserID(ctx); got != "cron-user" {
		t.Fatalf("UserID = %q", got)
	}
	if got := UserID(httptest.NewRequest(http.MethodGet, "/", nil).Context()); got != "" {
		t.Fatalf("contexto vazio deveria devolver \"\", veio %q", got)
	}
}
