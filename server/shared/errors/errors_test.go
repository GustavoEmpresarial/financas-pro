package errors

import (
	stderrors "errors"
	"fmt"
	"testing"
)

type myErr struct{ msg string }

func (e *myErr) Error() string { return e.msg }

func TestSentinelas(t *testing.T) {
	cases := []error{ErrNotFound, ErrConflict, ErrUnauthorized, ErrInvalidInput}
	for _, e := range cases {
		if e == nil || e.Error() == "" {
			t.Fatalf("sentinela invalida: %#v", e)
		}
		if !Is(e, e) {
			t.Fatalf("Is falhou para %v", e)
		}
		wrapped := fmt.Errorf("wrap: %w", e)
		if !Is(wrapped, e) {
			t.Fatalf("Is nao desembrulhou %v", e)
		}
	}
	if Is(ErrNotFound, ErrConflict) {
		t.Fatal("sentinelas distintas nao devem casar")
	}
}

func TestAsReexport(t *testing.T) {
	err := &myErr{msg: "x"}
	var target *myErr
	if !As(err, &target) {
		t.Fatal("As deveria achar *myErr")
	}
	if target.msg != "x" {
		t.Fatalf("msg=%q", target.msg)
	}
	if As(stderrors.New("outro"), &target) {
		t.Fatal("As nao deveria casar com erro generico")
	}
}
