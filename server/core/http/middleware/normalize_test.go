package middleware

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := []struct {
		name        string
		contentType string
		body        string
		wantJSON    bool
		want        map[string]any
		wantRaw     string
	}{
		{
			name:        "converte snake para camel",
			contentType: "application/json",
			body:        `{"display_name":"Ana","account_id":"1"}`,
			wantJSON:    true,
			want:        map[string]any{"displayName": "Ana", "accountId": "1"},
		},
		{
			name:        "ignora nao-json",
			contentType: "text/plain",
			body:        `{"display_name":"Ana"}`,
			wantRaw:     `{"display_name":"Ana"}`,
		},
		{
			name:    "ignora sem content-type",
			body:    `{"display_name":"Ana"}`,
			wantRaw: `{"display_name":"Ana"}`,
		},
		{
			name:        "charset no content-type",
			contentType: "application/json; charset=utf-8",
			body:        `{"next_billing_date":"2026-01-01"}`,
			wantJSON:    true,
			want:        map[string]any{"nextBillingDate": "2026-01-01"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got string
			h := Normalize(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatal(err)
				}
				got = string(b)
				w.WriteHeader(http.StatusNoContent)
			}))

			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(c.body))
			if c.contentType != "" {
				req.Header.Set("Content-Type", c.contentType)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if c.wantJSON {
				var m map[string]any
				if err := json.Unmarshal([]byte(got), &m); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(m, c.want) {
					t.Fatalf("body = %#v, esperava %#v", m, c.want)
				}
				return
			}
			if strings.TrimSpace(got) != strings.TrimSpace(c.wantRaw) {
				t.Fatalf("body = %s, esperava %s", got, c.wantRaw)
			}
		})
	}
}

func TestNormalizeNilBody(t *testing.T) {
	called := false
	h := Normalize(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Body = nil
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !called {
		t.Fatal("handler deveria ter sido chamado")
	}
}
