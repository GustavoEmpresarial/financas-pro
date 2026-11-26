package crud

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	apperrors "financaspro/server/shared/errors"
)

type nopWriter struct{}

func (nopWriter) Write(p []byte) (int, error) { return len(p), nil }

func silentLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(nopWriter{}, nil))
}

type item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type createIn struct {
	Name string `json:"name"`
}

type updateIn struct {
	Name string `json:"name"`
}

type fakeRepo struct {
	list    []item
	listErr error
	create  item
	createErr error
	updateErr error
	deleteErr error
	lastID    string
}

func (f *fakeRepo) List(context.Context) ([]item, error) {
	return f.list, f.listErr
}
func (f *fakeRepo) Create(_ context.Context, in createIn) (item, error) {
	if f.createErr != nil {
		return item{}, f.createErr
	}
	if f.create.ID == "" {
		return item{ID: "1", Name: in.Name}, nil
	}
	return f.create, nil
}
func (f *fakeRepo) Update(_ context.Context, id string, in updateIn) (item, error) {
	f.lastID = id
	return item{ID: id, Name: in.Name}, f.updateErr
}
func (f *fakeRepo) SoftDelete(_ context.Context, id string) error {
	f.lastID = id
	return f.deleteErr
}

func withID(r *http.Request, id string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func TestControllerList(t *testing.T) {
	repo := &fakeRepo{list: []item{{ID: "1", Name: "A"}}}
	c := New(repo, silentLogger(), nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c.List(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}

	repo.listErr = errors.New("boom")
	rec = httptest.NewRecorder()
	c.List(rec, req)
	if rec.Code != 500 {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestControllerCreate(t *testing.T) {
	repo := &fakeRepo{}
	validate := func(in *createIn) error {
		if in.Name == "" {
			return apperrors.ErrInvalidInput
		}
		return nil
	}
	c := New(repo, silentLogger(), validate, nil)

	t.Run("ok", func(t *testing.T) {
		body, _ := json.Marshal(createIn{Name: "X"})
		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		c.Create(rec, req)
		if rec.Code != 200 {
			t.Fatalf("status = %d %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("json invalido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader([]byte("{")))
		rec := httptest.NewRecorder()
		c.Create(rec, req)
		if rec.Code != 400 && rec.Code != 500 {
			// Decode pode virar 400 via AppError ou generico
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("validacao", func(t *testing.T) {
		body, _ := json.Marshal(createIn{Name: ""})
		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		c.Create(rec, req)
		if rec.Code != 400 {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("erro repo", func(t *testing.T) {
		repo.createErr = errors.New("db")
		body, _ := json.Marshal(createIn{Name: "X"})
		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		c.Create(rec, req)
		if rec.Code != 500 {
			t.Fatalf("status = %d", rec.Code)
		}
	})
}

func TestControllerUpdateDelete(t *testing.T) {
	repo := &fakeRepo{}
	c := New(repo, silentLogger(), nil, nil)
	id := "11111111-1111-1111-1111-111111111111"

	t.Run("update ok", func(t *testing.T) {
		body, _ := json.Marshal(updateIn{Name: "Y"})
		req := withID(httptest.NewRequest(http.MethodPut, "/x", bytes.NewReader(body)), id)
		rec := httptest.NewRecorder()
		c.Update(rec, req)
		if rec.Code != 200 || repo.lastID != id {
			t.Fatalf("status=%d id=%s body=%s", rec.Code, repo.lastID, rec.Body.String())
		}
		var m map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &m)
		if m["ok"] != true {
			t.Fatalf("%v", m)
		}
	})

	t.Run("update id invalido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/", bytes.NewReader([]byte(`{"name":"Y"}`)))
		rec := httptest.NewRecorder()
		c.Update(rec, req)
		if rec.Code == 200 {
			t.Fatal("esperava erro sem id")
		}
	})

	t.Run("update validacao", func(t *testing.T) {
		c2 := New(repo, silentLogger(), nil, func(in *updateIn) error {
			if in.Name == "" {
				return apperrors.ErrInvalidInput
			}
			return nil
		})
		body, _ := json.Marshal(updateIn{Name: ""})
		req := withID(httptest.NewRequest(http.MethodPut, "/x", bytes.NewReader(body)), id)
		rec := httptest.NewRecorder()
		c2.Update(rec, req)
		if rec.Code != 400 {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("update erro repo", func(t *testing.T) {
		repo.updateErr = apperrors.ErrNotFound
		body, _ := json.Marshal(updateIn{Name: "Y"})
		req := withID(httptest.NewRequest(http.MethodPut, "/x", bytes.NewReader(body)), id)
		rec := httptest.NewRecorder()
		c.Update(rec, req)
		if rec.Code != 404 {
			t.Fatalf("status = %d", rec.Code)
		}
		repo.updateErr = nil
	})

	t.Run("delete ok", func(t *testing.T) {
		req := withID(httptest.NewRequest(http.MethodDelete, "/x", nil), id)
		rec := httptest.NewRecorder()
		c.Delete(rec, req)
		if rec.Code != 200 || repo.lastID != id {
			t.Fatalf("status=%d id=%s", rec.Code, repo.lastID)
		}
	})

	t.Run("delete not found", func(t *testing.T) {
		repo.deleteErr = apperrors.ErrNotFound
		req := withID(httptest.NewRequest(http.MethodDelete, "/x", nil), id)
		rec := httptest.NewRecorder()
		c.Delete(rec, req)
		if rec.Code != 404 {
			t.Fatalf("status = %d", rec.Code)
		}
	})
}

func TestMount(t *testing.T) {
	repo := &fakeRepo{list: []item{}}
	c := New(repo, silentLogger(), nil, nil)
	r := chi.NewRouter()
	Mount(r, "/things", c)

	req := httptest.NewRequest(http.MethodGet, "/things/", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestNewRepoListWiring(t *testing.T) {
	listed := false
	repo := NewRepo(nil, SQL[item]{
		Table: "things",
		List: func(ctx context.Context, userID string) ([]item, error) {
			listed = true
			if userID != "u-1" {
				t.Fatalf("userID = %q", userID)
			}
			return []item{{ID: "1"}}, nil
		},
		Get:    func(context.Context, string, string) (item, error) { return item{}, nil },
		Delete: func(context.Context, string, string) (int64, error) { return 0, nil },
	})

	items, err := repo.List(withUser(context.Background(), "u-1"))
	if err != nil || !listed || len(items) != 1 {
		t.Fatalf("err=%v listed=%v items=%v", err, listed, items)
	}
}
