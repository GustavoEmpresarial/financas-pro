package ledger

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"financaspro/server/core/database/gen"
)

func TestDelta(t *testing.T) {
	cases := []struct {
		txType string
		amount float64
		want   float64
	}{
		{"expense", 10, -10},
		{"income", 10, 10},
		{"expense", 0, 0},
		{"income", 0, 0},
		{"transfer", 10, 0},
		{"", 5, 0},
		{"other", -3, 0},
	}
	for _, c := range cases {
		if got := Delta(c.txType, c.amount); got != c.want {
			t.Errorf("Delta(%q,%v)=%v want %v", c.txType, c.amount, got, c.want)
		}
	}
}

type stubDB struct {
	execErr error
	calls   int
	lastSQL string
	lastArgs []any
}

func (s *stubDB) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	s.calls++
	s.lastSQL = sql
	s.lastArgs = append([]any(nil), args...)
	if s.execErr != nil {
		return pgconn.CommandTag{}, s.execErr
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}
func (s *stubDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("nao usado")
}
func (s *stubDB) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func TestApplyEarlyReturn(t *testing.T) {
	db := &stubDB{}
	q := gen.New(db)
	ctx := context.Background()
	id := "acc-1"

	cases := []struct {
		name string
		acc  *string
		delta float64
	}{
		{"nil", nil, 10},
		{"vazio", ptr(""), 10},
		{"delta zero", &id, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db.calls = 0
			if err := Apply(ctx, q, c.acc, "u1", c.delta); err != nil {
				t.Fatal(err)
			}
			if db.calls != 0 {
				t.Fatalf("nao deveria chamar o banco, calls=%d", db.calls)
			}
		})
	}
}

func TestApplyChamaBanco(t *testing.T) {
	db := &stubDB{}
	q := gen.New(db)
	id := "acc-1"
	if err := Apply(context.Background(), q, &id, "u1", -25); err != nil {
		t.Fatal(err)
	}
	if db.calls != 1 {
		t.Fatalf("calls=%d", db.calls)
	}
	if db.lastArgs[0] != float64(-25) || db.lastArgs[1] != id || db.lastArgs[2] != "u1" {
		t.Fatalf("args=%v", db.lastArgs)
	}
}

func TestApplyPropagaErro(t *testing.T) {
	db := &stubDB{execErr: errors.New("db down")}
	q := gen.New(db)
	id := "acc-1"
	if err := Apply(context.Background(), q, &id, "u1", 1); err == nil {
		t.Fatal("esperava erro")
	}
}

func TestRevert(t *testing.T) {
	db := &stubDB{}
	q := gen.New(db)
	id := "acc-1"
	if err := Revert(context.Background(), q, &id, "u1", "expense", 40); err != nil {
		t.Fatal(err)
	}
	// expense Delta=-40; Revert aplica -Delta => +40
	if db.lastArgs[0] != float64(40) {
		t.Fatalf("delta revertido=%v", db.lastArgs[0])
	}

	db.calls = 0
	if err := Revert(context.Background(), q, nil, "u1", "income", 10); err != nil {
		t.Fatal(err)
	}
	if db.calls != 0 {
		t.Fatal("nil account nao deveria tocar o banco")
	}
}

func ptr(s string) *string { return &s }
