package validation

import (
	"testing"

	"financaspro/server/modules/bills/types"
	"financaspro/server/shared/crud"
)

func intPtr(n int) *int { return &n }

func TestCreate(t *testing.T) {
	cases := []struct {
		name    string
		body    crud.Body
		wantErr bool
	}{
		{
			name: "happy path minimo",
			body: crud.Body{"title": "Aluguel", "amount": 1500.0, "dueDate": "2026-02-01"},
		},
		{
			name: "happy path completo",
			body: crud.Body{
				"title": "Luz", "amount": 200.0, "dueDate": "2026-02-10",
				"paidDate": "2026-02-09", "paidAmount": 200.0,
				"status": "paid", "priority": "high",
			},
		},
		{name: "sem title", body: crud.Body{"amount": 10.0, "dueDate": "2026-01-01"}, wantErr: true},
		{name: "title vazio", body: crud.Body{"title": " ", "amount": 10.0, "dueDate": "2026-01-01"}, wantErr: true},
		{name: "sem amount", body: crud.Body{"title": "X", "dueDate": "2026-01-01"}, wantErr: true},
		{name: "amount zero", body: crud.Body{"title": "X", "amount": 0.0, "dueDate": "2026-01-01"}, wantErr: true},
		{name: "amount negativo", body: crud.Body{"title": "X", "amount": -1.0, "dueDate": "2026-01-01"}, wantErr: true},
		{name: "sem dueDate", body: crud.Body{"title": "X", "amount": 1.0}, wantErr: true},
		{name: "dueDate invalida", body: crud.Body{"title": "X", "amount": 1.0, "dueDate": "01-02-2026"}, wantErr: true},
		{name: "paidDate invalida", body: crud.Body{"title": "X", "amount": 1.0, "dueDate": "2026-01-01", "paidDate": "bad"}, wantErr: true},
		{name: "paidAmount negativo", body: crud.Body{"title": "X", "amount": 1.0, "dueDate": "2026-01-01", "paidAmount": -1.0}, wantErr: true},
		{name: "status invalido", body: crud.Body{"title": "X", "amount": 1.0, "dueDate": "2026-01-01", "status": "done"}, wantErr: true},
		{name: "priority invalida", body: crud.Body{"title": "X", "amount": 1.0, "dueDate": "2026-01-01", "priority": "urgent"}, wantErr: true},
		{name: "status pending ok", body: crud.Body{"title": "X", "amount": 1.0, "dueDate": "2026-01-01", "status": "pending"}},
		{name: "priority low ok", body: crud.Body{"title": "X", "amount": 1.0, "dueDate": "2026-01-01", "priority": "low"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Create(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Create() err=%v, wantErr=%v", err, c.wantErr)
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	cases := []struct {
		name    string
		body    crud.Body
		wantErr bool
	}{
		{name: "trim title", body: crud.Body{"title": "  Conta  "}},
		{name: "vazio ok", body: crud.Body{}},
		{name: "amount zero", body: crud.Body{"amount": 0.0}, wantErr: true},
		{name: "dueDate invalida", body: crud.Body{"dueDate": "x"}, wantErr: true},
		{name: "status overdue", body: crud.Body{"status": "overdue"}},
		{name: "status invalido", body: crud.Body{"status": "open"}, wantErr: true},
		{name: "paidAmount negativo", body: crud.Body{"paidAmount": -0.5}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Update(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Update() err=%v, wantErr=%v", err, c.wantErr)
			}
			if c.name == "trim title" && c.body["title"] != "Conta" {
				t.Errorf("title=%v", c.body["title"])
			}
		})
	}
}

func TestPostpone(t *testing.T) {
	cases := []struct {
		name    string
		months  *int
		wantErr bool
	}{
		{name: "nil vira 1", months: nil},
		{name: "1 mes", months: intPtr(1)},
		{name: "120 meses", months: intPtr(120)},
		{name: "zero", months: intPtr(0), wantErr: true},
		{name: "negativo", months: intPtr(-1), wantErr: true},
		{name: "acima do max", months: intPtr(121), wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Postpone(&types.PostponeRequest{Months: c.months})
			if (err != nil) != c.wantErr {
				t.Errorf("Postpone() err=%v, wantErr=%v", err, c.wantErr)
			}
		})
	}
}

func TestSplit(t *testing.T) {
	cases := []struct {
		name    string
		parcels int
		wantErr bool
	}{
		{name: "2 parcelas", parcels: 2},
		{name: "120 parcelas", parcels: 120},
		{name: "1 parcela", parcels: 1, wantErr: true},
		{name: "0 parcelas", parcels: 0, wantErr: true},
		{name: "121 parcelas", parcels: 121, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Split(&types.SplitRequest{Parcels: c.parcels})
			if (err != nil) != c.wantErr {
				t.Errorf("Split() err=%v, wantErr=%v", err, c.wantErr)
			}
		})
	}
}
