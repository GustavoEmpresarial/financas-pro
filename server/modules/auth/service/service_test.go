package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"financaspro/server/core/database/gen"
	httperrors "financaspro/server/core/http/errors"
	"financaspro/server/modules/auth/types"
	"financaspro/server/shared/crypto"
	apperrors "financaspro/server/shared/errors"
	"financaspro/server/shared/security"
)

type fakeStore struct {
	byEmail map[string]gen.User
	byID    map[string]gen.User
	create  func(email, hash string, displayName *string) (gen.User, error)
}

func (f *fakeStore) FindByEmail(_ context.Context, email string) (gen.User, error) {
	u, ok := f.byEmail[email]
	if !ok {
		return gen.User{}, apperrors.ErrNotFound
	}
	return u, nil
}

func (f *fakeStore) FindByID(_ context.Context, id string) (gen.User, error) {
	u, ok := f.byID[id]
	if !ok {
		return gen.User{}, apperrors.ErrNotFound
	}
	return u, nil
}

func (f *fakeStore) CreateWithProfile(_ context.Context, email, passwordHash string, displayName *string) (gen.User, error) {
	if f.create != nil {
		return f.create(email, passwordHash, displayName)
	}
	u := gen.User{
		ID:           "new-id",
		Email:        email,
		PasswordHash: passwordHash,
		DisplayName:  displayName,
		CreatedAt:    time.Now().UTC(),
	}
	if f.byEmail == nil {
		f.byEmail = map[string]gen.User{}
	}
	if f.byID == nil {
		f.byID = map[string]gen.User{}
	}
	f.byEmail[email] = u
	f.byID[u.ID] = u
	return u, nil
}

func TestRegister(t *testing.T) {
	signer := security.NewSigner("test")
	name := "Ana"

	t.Run("sucesso", func(t *testing.T) {
		svc := New(&fakeStore{}, signer)
		resp, err := svc.Register(context.Background(), types.RegisterRequest{
			Email: "ana@ex.com", Password: "senha-forte", DisplayName: &name,
		})
		if err != nil {
			t.Fatal(err)
		}
		if resp.Token == "" || resp.User.Email != "ana@ex.com" || resp.User.ID == "" {
			t.Fatalf("%#v", resp)
		}
	})

	t.Run("email ja cadastrado", func(t *testing.T) {
		store := &fakeStore{byEmail: map[string]gen.User{"ana@ex.com": {ID: "1", Email: "ana@ex.com"}}}
		svc := New(store, signer)
		_, err := svc.Register(context.Background(), types.RegisterRequest{Email: "ana@ex.com", Password: "x"})
		var app *httperrors.AppError
		if !errors.As(err, &app) || app.Status != 409 {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("erro inesperado no find", func(t *testing.T) {
		svc := New(&errFindStore{err: errors.New("db")}, signer)
		_, err := svc.Register(context.Background(), types.RegisterRequest{Email: "a@b.com", Password: "x"})
		if err == nil || err.Error() != "db" {
			t.Fatalf("err = %v", err)
		}
	})
}

type errFindStore struct{ err error }

func (e *errFindStore) FindByEmail(context.Context, string) (gen.User, error) {
	return gen.User{}, e.err
}
func (e *errFindStore) FindByID(context.Context, string) (gen.User, error) {
	return gen.User{}, e.err
}
func (e *errFindStore) CreateWithProfile(context.Context, string, string, *string) (gen.User, error) {
	return gen.User{}, e.err
}

func TestLogin(t *testing.T) {
	signer := security.NewSigner("test")
	hash, err := crypto.HashPassword("segredo")
	if err != nil {
		t.Fatal(err)
	}
	store := &fakeStore{byEmail: map[string]gen.User{
		"ana@ex.com": {ID: "u1", Email: "ana@ex.com", PasswordHash: hash},
	}}
	svc := New(store, signer)

	t.Run("sucesso", func(t *testing.T) {
		resp, err := svc.Login(context.Background(), types.LoginRequest{Email: "ana@ex.com", Password: "segredo"})
		if err != nil {
			t.Fatal(err)
		}
		if resp.Token == "" || resp.User.ID != "u1" {
			t.Fatalf("%#v", resp)
		}
	})

	t.Run("email inexistente", func(t *testing.T) {
		_, err := svc.Login(context.Background(), types.LoginRequest{Email: "x@y.com", Password: "segredo"})
		var app *httperrors.AppError
		if !errors.As(err, &app) || app.Status != 401 {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("senha errada", func(t *testing.T) {
		_, err := svc.Login(context.Background(), types.LoginRequest{Email: "ana@ex.com", Password: "errada"})
		var app *httperrors.AppError
		if !errors.As(err, &app) || app.Status != 401 {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestMe(t *testing.T) {
	signer := security.NewSigner("test")
	now := time.Now().UTC()
	name := "Bob"
	store := &fakeStore{byID: map[string]gen.User{
		"u1": {ID: "u1", Email: "b@ex.com", DisplayName: &name, CreatedAt: now},
	}}
	svc := New(store, signer)

	resp, err := svc.Me(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	if resp.User.Email != "b@ex.com" || resp.User.CreatedAt == nil {
		t.Fatalf("%#v", resp)
	}

	_, err = svc.Me(context.Background(), "missing")
	if !errors.Is(err, apperrors.ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
}
