package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"financaspro/server/core/diagnostics"
)

func TestRequestLogger(t *testing.T) {
	h := RequestLogger(silentLogger())(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("ok"))
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/ping", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestRequestLoggerDefaultStatusOK(t *testing.T) {
	// Handler que so escreve body sem WriteHeader: statusWriter assume 200.
	h := RequestLogger(silentLogger())(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestRecoverComUserID(t *testing.T) {
	fake := &fakeReporter{}
	diagnostics.Set(fake)
	t.Cleanup(func() { diagnostics.Reset() })

	handler := Recover(silentLogger())(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("com dono")
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/boom", nil)
	req = req.WithContext(WithUserID(req.Context(), "u-99"))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	if len(fake.got) != 1 {
		t.Fatalf("reports = %d", len(fake.got))
	}
	if fake.got[0].UserID == nil || *fake.got[0].UserID != "u-99" {
		t.Fatalf("UserID = %#v", fake.got[0].UserID)
	}
}
