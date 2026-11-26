package validation

import (
	"testing"

	"financaspro/server/modules/transactions/types"
)

func strPtr(s string) *string { return &s }

func TestCreate(t *testing.T) {
	cases := []struct {
		name    string
		req     types.CreateRequest
		wantErr bool
		check   func(t *testing.T, r *types.CreateRequest)
	}{
		{
			name: "happy path",
			req:  types.CreateRequest{Amount: 100, Date: "2026-01-15", Type: strPtr("expense"), Status: strPtr("paid")},
		},
		{
			name: "trim title vazio vira nil",
			req:  types.CreateRequest{Amount: 1, Date: "2026-01-15", Title: strPtr("   ")},
			check: func(t *testing.T, r *types.CreateRequest) {
				if r.Title != nil {
					t.Errorf("Title deveria ser nil, got %q", *r.Title)
				}
			},
		},
		{
			name: "trim description",
			req:  types.CreateRequest{Amount: 1, Date: "2026-01-15", Description: strPtr("  nota  ")},
			check: func(t *testing.T, r *types.CreateRequest) {
				if r.Description == nil || *r.Description != "nota" {
					t.Errorf("Description=%v", r.Description)
				}
			},
		},
		{name: "amount zero", req: types.CreateRequest{Amount: 0, Date: "2026-01-15"}, wantErr: true},
		{name: "amount negativo", req: types.CreateRequest{Amount: -5, Date: "2026-01-15"}, wantErr: true},
		{name: "sem date", req: types.CreateRequest{Amount: 1}, wantErr: true},
		{name: "date invalida", req: types.CreateRequest{Amount: 1, Date: "15/01/2026"}, wantErr: true},
		{name: "type invalido", req: types.CreateRequest{Amount: 1, Date: "2026-01-15", Type: strPtr("transfer")}, wantErr: true},
		{name: "status invalido", req: types.CreateRequest{Amount: 1, Date: "2026-01-15", Status: strPtr("done")}, wantErr: true},
		{name: "recurrence invalida", req: types.CreateRequest{Amount: 1, Date: "2026-01-15", RecurrenceInterval: strPtr("daily")}, wantErr: true},
		{name: "income ok", req: types.CreateRequest{Amount: 1, Date: "2026-01-15", Type: strPtr("income")}},
		{name: "recurrence monthly", req: types.CreateRequest{Amount: 1, Date: "2026-01-15", RecurrenceInterval: strPtr("monthly")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := c.req
			err := Create(&r)
			if (err != nil) != c.wantErr {
				t.Errorf("Create() err=%v, wantErr=%v", err, c.wantErr)
			}
			if err == nil && c.check != nil {
				c.check(t, &r)
			}
		})
	}
}

func TestBulkCreate(t *testing.T) {
	ok := types.CreateRequest{Amount: 1, Date: "2026-01-01"}
	t.Run("happy path", func(t *testing.T) {
		if err := BulkCreate(&types.BulkCreateRequest{Transactions: []types.CreateRequest{ok, ok}}); err != nil {
			t.Errorf("BulkCreate() err=%v", err)
		}
	})
	t.Run("vazio", func(t *testing.T) {
		if err := BulkCreate(&types.BulkCreateRequest{}); err == nil {
			t.Error("esperava erro")
		}
	})
	t.Run("item invalido", func(t *testing.T) {
		bad := types.CreateRequest{Amount: 0, Date: "2026-01-01"}
		if err := BulkCreate(&types.BulkCreateRequest{Transactions: []types.CreateRequest{ok, bad}}); err == nil {
			t.Error("esperava erro no item invalido")
		}
	})
	t.Run("acima do max", func(t *testing.T) {
		txs := make([]types.CreateRequest, maxBulk+1)
		for i := range txs {
			txs[i] = ok
		}
		if err := BulkCreate(&types.BulkCreateRequest{Transactions: txs}); err == nil {
			t.Error("esperava erro de max")
		}
	})
	t.Run("exato max", func(t *testing.T) {
		txs := make([]types.CreateRequest, maxBulk)
		for i := range txs {
			txs[i] = ok
		}
		if err := BulkCreate(&types.BulkCreateRequest{Transactions: txs}); err != nil {
			t.Errorf("max exato deveria passar: %v", err)
		}
	})
}

func TestBulkIDs(t *testing.T) {
	if err := BulkIDs([]string{"a", "b"}); err != nil {
		t.Errorf("BulkIDs ok: %v", err)
	}
	if err := BulkIDs(nil); err == nil {
		t.Error("nil deveria falhar")
	}
	if err := BulkIDs([]string{}); err == nil {
		t.Error("vazio deveria falhar")
	}
}

func TestStatus(t *testing.T) {
	cases := []struct {
		name    string
		status  string
		wantErr bool
	}{
		{name: "paid", status: "paid"},
		{name: "pending", status: "pending"},
		{name: "scheduled", status: "scheduled"},
		{name: "canceled", status: "canceled"},
		{name: "vazio", status: "", wantErr: true},
		{name: "invalido", status: "done", wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Status(&types.StatusRequest{Status: c.status})
			if (err != nil) != c.wantErr {
				t.Errorf("Status() err=%v, wantErr=%v", err, c.wantErr)
			}
		})
	}
}

func TestConvertRecurring(t *testing.T) {
	cases := []struct {
		name    string
		freq    *string
		wantErr bool
	}{
		{name: "nil ok", freq: nil},
		{name: "weekly", freq: strPtr("weekly")},
		{name: "invalida", freq: strPtr("daily"), wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ConvertRecurring(&types.ConvertRecurringRequest{Frequency: c.freq})
			if (err != nil) != c.wantErr {
				t.Errorf("ConvertRecurring() err=%v, wantErr=%v", err, c.wantErr)
			}
		})
	}
}
