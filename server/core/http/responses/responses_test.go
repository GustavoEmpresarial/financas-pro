package responses

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"financaspro/server/core/diagnostics"
	httperrors "financaspro/server/core/http/errors"
	"financaspro/server/core/http/reqctx"
)

type fakeReporter struct{ got []diagnostics.Report }

func (f *fakeReporter) Report(_ context.Context, r diagnostics.Report) { f.got = append(f.got, r) }

type nopWriter struct{}

func (nopWriter) Write(p []byte) (int, error) { return len(p), nil }

func silentLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(nopWriter{}, nil))
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("json: %v body=%s", err, rec.Body.String())
	}
	return m
}

func TestJSONHelpers(t *testing.T) {
	t.Run("JSON", func(t *testing.T) {
		rec := httptest.NewRecorder()
		JSON(rec, http.StatusAccepted, map[string]any{"token": "abc"})
		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Fatalf("content-type = %q", ct)
		}
		m := decode(t, rec)
		if m["token"] != "abc" {
			t.Fatalf("%v", m)
		}
	})

	t.Run("JSON nil", func(t *testing.T) {
		rec := httptest.NewRecorder()
		JSON(rec, http.StatusNoContent, nil)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d", rec.Code)
		}
		if rec.Body.Len() != 0 {
			t.Fatalf("body deveria estar vazio: %s", rec.Body.String())
		}
	})

	t.Run("JSON marshal falha", func(t *testing.T) {
		rec := httptest.NewRecorder()
		JSON(rec, http.StatusOK, make(chan int)) // nao serializa
		if rec.Code != http.StatusOK {
			t.Fatalf("status ja enviado = %d", rec.Code)
		}
	})

	t.Run("Data", func(t *testing.T) {
		rec := httptest.NewRecorder()
		Data(rec, []string{"a"})
		m := decode(t, rec)
		if rec.Code != 200 {
			t.Fatalf("status = %d", rec.Code)
		}
		data, ok := m["data"].([]any)
		if !ok || len(data) != 1 || data[0] != "a" {
			t.Fatalf("%v", m)
		}
	})

	t.Run("Created", func(t *testing.T) {
		rec := httptest.NewRecorder()
		Created(rec, map[string]any{"id": "1"})
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d", rec.Code)
		}
		m := decode(t, rec)
		inner, _ := m["data"].(map[string]any)
		if inner["id"] != "1" {
			t.Fatalf("%v", m)
		}
	})

	t.Run("OK", func(t *testing.T) {
		rec := httptest.NewRecorder()
		OK(rec)
		m := decode(t, rec)
		if m["ok"] != true {
			t.Fatalf("%v", m)
		}
	})
}

func TestError(t *testing.T) {
	fake := &fakeReporter{}
	diagnostics.Set(fake)
	t.Cleanup(func() { diagnostics.Reset() })

	t.Run("400 sem report", func(t *testing.T) {
		fake.got = nil
		req := httptest.NewRequest(http.MethodPost, "/api/x", nil)
		rec := httptest.NewRecorder()
		Error(rec, req, silentLogger(), httperrors.BadRequest("falhou"))
		if rec.Code != 400 {
			t.Fatalf("status = %d", rec.Code)
		}
		if len(fake.got) != 0 {
			t.Fatalf("nao deveria reportar: %d", len(fake.got))
		}
		m := decode(t, rec)
		if m["error"] != "falhou" {
			t.Fatalf("%v", m)
		}
	})

	t.Run("500 com report e user", func(t *testing.T) {
		fake.got = nil
		req := httptest.NewRequest(http.MethodGet, "/api/y", nil)
		req = req.WithContext(reqctx.WithUserID(req.Context(), "u-1"))
		rec := httptest.NewRecorder()
		Error(rec, req, silentLogger(), errors.New("db down"))
		if rec.Code != 500 {
			t.Fatalf("status = %d", rec.Code)
		}
		if len(fake.got) != 1 || fake.got[0].Level != "error" {
			t.Fatalf("%#v", fake.got)
		}
		if fake.got[0].UserID == nil || *fake.got[0].UserID != "u-1" {
			t.Fatalf("user = %#v", fake.got[0].UserID)
		}
	})

	t.Run("500 sem logger", func(t *testing.T) {
		fake.got = nil
		req := httptest.NewRequest(http.MethodGet, "/api/z", nil)
		rec := httptest.NewRecorder()
		Error(rec, req, nil, errors.New("x"))
		if rec.Code != 500 || len(fake.got) != 1 {
			t.Fatalf("code=%d reports=%d", rec.Code, len(fake.got))
		}
	})
}
