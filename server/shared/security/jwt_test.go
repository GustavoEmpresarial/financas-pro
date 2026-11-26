package security

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestSignAndVerify(t *testing.T) {
	s := NewSigner("segredo-de-teste-bem-longo")
	tok, err := s.Sign("user-1", "a@b.com")
	if err != nil {
		t.Fatal(err)
	}
	if tok == "" {
		t.Fatal("token vazio")
	}
	claims, err := s.Verify(tok)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != "user-1" || claims.Email != "a@b.com" {
		t.Fatalf("claims=%+v", claims)
	}
	if claims.ExpiresAt == nil || claims.IssuedAt == nil {
		t.Fatal("faltam datas no token")
	}
	ttl := claims.ExpiresAt.Sub(claims.IssuedAt.Time)
	if ttl < 6*24*time.Hour || ttl > 8*24*time.Hour {
		t.Fatalf("ttl inesperado: %v", ttl)
	}
}

func TestVerifyRejeita(t *testing.T) {
	s := NewSigner("segredo-certo")
	outro := NewSigner("segredo-errado")
	tok, err := s.Sign("u1", "e@x.com")
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name  string
		token string
	}{
		{"vazio", ""},
		{"lixo", "nao.e.jwt"},
		{"assinatura errada", mustSign(t, outro, "u1", "e@x.com")},
		{"userId vazio", mustSignClaims(t, s.secret, Claims{
			UserID: "",
			Email:  "e@x.com",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
		})},
		{"expirado", mustSignClaims(t, s.secret, Claims{
			UserID: "u1",
			Email:  "e@x.com",
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
			},
		})},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := s.Verify(c.token)
			if !errors.Is(err, ErrInvalidToken) {
				t.Fatalf("err=%v", err)
			}
		})
	}
	_ = tok
}

func TestVerifyRejeitaAlgoritmoDiferente(t *testing.T) {
	// Token assinado com metodo que nao e HS256 deve cair em ErrInvalidToken.
	s := NewSigner("segredo")
	tok := jwt.NewWithClaims(jwt.SigningMethodNone, Claims{
		UserID: "u1",
		Email:  "e@x.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})
	raw, err := tok.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Verify(raw); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("err=%v", err)
	}
	if !strings.Contains(ErrInvalidToken.Error(), "token") {
		t.Fatalf("mensagem: %v", ErrInvalidToken)
	}
}

func mustSign(t *testing.T, s *Signer, userID, email string) string {
	t.Helper()
	tok, err := s.Sign(userID, email)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func mustSignClaims(t *testing.T, secret []byte, claims Claims) string {
	t.Helper()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}
