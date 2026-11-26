package http

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/go-chi/chi/v5"

	apperrors "financaspro/server/shared/errors"
)

func reqWithParam(param, value string) *http.Request {
	r := &http.Request{}
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(param, value)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func TestPathID(t *testing.T) {
	valid := "3f2504e0-4f89-11d3-9a0c-0305e82c3301"
	cases := []struct {
		name    string
		value   string
		want    string
		wantErr error
	}{
		{"valido", valid, valid, nil},
		{"vazio", "", "", apperrors.ErrNotFound},
		{"malformado", "abc", "", apperrors.ErrNotFound},
		{"quase uuid", "3f2504e0-4f89-11d3-9a0c", "", apperrors.ErrNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := PathID(reqWithParam("id", c.value), "id")
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("err=%v want=%v", err, c.wantErr)
			}
			if got != c.want {
				t.Fatalf("got=%q want=%q", got, c.want)
			}
		})
	}
}

func TestPathIDParamAusente(t *testing.T) {
	r := &http.Request{}
	rctx := chi.NewRouteContext()
	r = r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
	if _, err := PathID(r, "id"); !errors.Is(err, apperrors.ErrNotFound) {
		t.Fatalf("err=%v", err)
	}
}
