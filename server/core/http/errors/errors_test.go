package errors

import (
	stderrors "errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	apperrors "financaspro/server/shared/errors"
)

func TestConstructors(t *testing.T) {
	cases := []struct {
		err     *AppError
		status  int
		message string
	}{
		{BadRequest("x"), http.StatusBadRequest, "x"},
		{Unauthorized("y"), http.StatusUnauthorized, "y"},
		{NotFound("z"), http.StatusNotFound, "z"},
		{Conflict("w"), http.StatusConflict, "w"},
	}
	for _, c := range cases {
		if c.err.Status != c.status || c.err.Message != c.message || c.err.Error() != c.message {
			t.Fatalf("%#v", c.err)
		}
	}
}

func TestAppErrorUnwrap(t *testing.T) {
	inner := stderrors.New("inner")
	err := &AppError{Status: 400, Message: "msg", err: inner}
	if !stderrors.Is(err, inner) {
		t.Fatal("Unwrap deveria expor o erro interno")
	}
}

func TestResolve(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantMsg    string
	}{
		{"AppError", BadRequest("Nome é obrigatório"), 400, "Nome é obrigatório"},
		{"ErrNotFound", apperrors.ErrNotFound, 404, "Registro não encontrado"},
		{"pgx.ErrNoRows", pgx.ErrNoRows, 404, "Registro não encontrado"},
		{"ErrConflict", apperrors.ErrConflict, 409, "Registro já existe"},
		{"ErrUnauthorized", apperrors.ErrUnauthorized, 401, "Não autorizado"},
		{"ErrInvalidInput", apperrors.ErrInvalidInput, 400, "Dados inválidos"},
		{"unique_violation", &pgconn.PgError{Code: "23505"}, 409, "Registro já existe"},
		{"fk_violation", &pgconn.PgError{Code: "23503"}, 400, "Referência inválida"},
		{"not_null", &pgconn.PgError{Code: "23502"}, 400, "Campo obrigatório ausente"},
		{"invalid_text", &pgconn.PgError{Code: "22P02"}, 400, "Dados inválidos"},
		{"datetime_overflow", &pgconn.PgError{Code: "22008"}, 400, "Data inválida"},
		{"check_violation", &pgconn.PgError{Code: "23514"}, 400, "Dados inválidos"},
		{"pg desconhecido", &pgconn.PgError{Code: "99999"}, 500, "Erro interno"},
		{"generico", stderrors.New("boom"), 500, "Erro interno"},
		{"wrapped AppError", fmt.Errorf("wrap: %w", NotFound("sumiu")), 404, "sumiu"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			status, msg := Resolve(c.err)
			if status != c.wantStatus || msg != c.wantMsg {
				t.Fatalf("Resolve = (%d, %q), esperava (%d, %q)", status, msg, c.wantStatus, c.wantMsg)
			}
		})
	}
}
