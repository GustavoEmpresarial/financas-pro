package service

import (
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"financaspro/server/modules/transactions/types"
	"financaspro/server/shared/dates"
	apperrors "financaspro/server/shared/errors"
)

func str(s string) *string { return &s }
func bo(b bool) *bool      { return &b }

func TestDefaults(t *testing.T) {
	t.Run("preenche implicits", func(t *testing.T) {
		params, err := defaults(&types.CreateRequest{
			Amount: 10,
			Date:   "2026-03-15",
		})
		if err != nil {
			t.Fatal(err)
		}
		if params.Type != "expense" || params.Status != "paid" || params.PaymentMethod != "pix" {
			t.Fatalf("%#v", params)
		}
		if params.PaidAt == nil {
			t.Fatal("paid deve ter paidAt")
		}
		if params.Tags == nil || len(params.Tags) != 0 {
			t.Fatalf("tags = %#v", params.Tags)
		}
		if params.IsRecurring || params.RecurrenceInterval != nil {
			t.Fatal("nao recorrente nao deve ter intervalo")
		}
		if params.Date.String() != "2026-03-15" {
			t.Fatalf("date = %s", params.Date)
		}
	})

	t.Run("title cai para description", func(t *testing.T) {
		params, err := defaults(&types.CreateRequest{
			Amount: 1, Date: "2026-01-01", Description: str("desc"),
		})
		if err != nil {
			t.Fatal(err)
		}
		if params.Title == nil || *params.Title != "desc" {
			t.Fatalf("title = %#v", params.Title)
		}
	})

	t.Run("recorrente com intervalo default", func(t *testing.T) {
		params, err := defaults(&types.CreateRequest{
			Amount: 1, Date: "2026-01-01", IsRecurring: bo(true),
		})
		if err != nil {
			t.Fatal(err)
		}
		if params.RecurrenceInterval == nil || *params.RecurrenceInterval != "monthly" {
			t.Fatalf("%#v", params.RecurrenceInterval)
		}
	})

	t.Run("pending sem paidAt", func(t *testing.T) {
		params, err := defaults(&types.CreateRequest{
			Amount: 1, Date: "2026-01-01", Status: str("pending"),
		})
		if err != nil {
			t.Fatal(err)
		}
		if params.PaidAt != nil {
			t.Fatal("pending nao deve ter paidAt")
		}
	})

	t.Run("empty ids viram nil", func(t *testing.T) {
		empty := ""
		params, err := defaults(&types.CreateRequest{
			Amount: 1, Date: "2026-01-01",
			CategoryID: &empty, AccountID: str("acc-1"),
		})
		if err != nil {
			t.Fatal(err)
		}
		if params.CategoryID != nil {
			t.Fatal("CategoryID deveria ser nil")
		}
		if params.AccountID == nil || *params.AccountID != "acc-1" {
			t.Fatalf("%#v", params.AccountID)
		}
	})

	t.Run("data invalida", func(t *testing.T) {
		_, err := defaults(&types.CreateRequest{Amount: 1, Date: "15-03-2026"})
		if err == nil {
			t.Fatal("esperava erro")
		}
	})
}

func TestSyncPaidAt(t *testing.T) {
	t.Run("paid preenche", func(t *testing.T) {
		body := map[string]any{"status": "paid"}
		syncPaidAt(body)
		s, ok := body["paidAt"].(string)
		if !ok || s == "" {
			t.Fatalf("%#v", body["paidAt"])
		}
		if _, err := time.Parse(time.RFC3339, s); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("pending zera", func(t *testing.T) {
		body := map[string]any{"status": "pending", "paidAt": "x"}
		syncPaidAt(body)
		if body["paidAt"] != nil {
			t.Fatalf("%#v", body["paidAt"])
		}
	})

	t.Run("sem status nao mexe", func(t *testing.T) {
		body := map[string]any{"amount": 1.0}
		syncPaidAt(body)
		if _, ok := body["paidAt"]; ok {
			t.Fatal("nao deveria inventar paidAt")
		}
	})
}

func TestHelpers(t *testing.T) {
	if deref(nil, "x") != "x" || deref(str(""), "x") != "x" || deref(str("y"), "x") != "y" {
		t.Fatal("deref")
	}
	if derefBool(nil, true) != true || derefBool(bo(false), true) != false {
		t.Fatal("derefBool")
	}
	if emptyToNil(nil) != nil || emptyToNil(str("")) != nil {
		t.Fatal("emptyToNil empty")
	}
	if got := emptyToNil(str("id")); got == nil || *got != "id" {
		t.Fatal("emptyToNil value")
	}

	d := dates.NewDate(time.Date(2026, 5, 17, 0, 0, 0, 0, time.UTC))
	if day := billingDay(d); day == nil || *day != 17 {
		t.Fatalf("%v", day)
	}

	if !errors.Is(notFound(pgx.ErrNoRows), apperrors.ErrNotFound) {
		t.Fatal("notFound pgx")
	}
	other := errors.New("x")
	if notFound(other) != other {
		t.Fatal("notFound other")
	}
}
