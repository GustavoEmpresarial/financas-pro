package validation

import (
	"testing"

	"financaspro/server/shared/crud"
)

func TestCreate(t *testing.T) {
	cases := []struct {
		name         string
		body         crud.Body
		wantErr      bool
		wantCurrency string
	}{
		{
			name:         "happy path com default currency",
			body:         crud.Body{"sourceName": "Dividendos", "amount": 50.0, "date": "2026-01-15"},
			wantCurrency: "BRL",
		},
		{
			name: "currency explicita",
			body: crud.Body{"sourceName": "Yield", "amount": 10.0, "date": "2026-01-15", "currency": "USD"},
		},
		{name: "sem sourceName", body: crud.Body{"amount": 10.0, "date": "2026-01-15"}, wantErr: true},
		{name: "sourceName vazio", body: crud.Body{"sourceName": " ", "amount": 10.0, "date": "2026-01-15"}, wantErr: true},
		{name: "sem amount", body: crud.Body{"sourceName": "X", "date": "2026-01-15"}, wantErr: true},
		{name: "amount zero", body: crud.Body{"sourceName": "X", "amount": 0.0, "date": "2026-01-15"}, wantErr: true},
		{name: "amount negativo", body: crud.Body{"sourceName": "X", "amount": -1.0, "date": "2026-01-15"}, wantErr: true},
		{name: "sem date", body: crud.Body{"sourceName": "X", "amount": 1.0}, wantErr: true},
		{name: "date invalida", body: crud.Body{"sourceName": "X", "amount": 1.0, "date": "15-01-2026"}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Create(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Create() err=%v, wantErr=%v", err, c.wantErr)
			}
			if !c.wantErr && c.wantCurrency != "" && c.body["currency"] != c.wantCurrency {
				t.Errorf("currency=%v, want %v", c.body["currency"], c.wantCurrency)
			}
			if !c.wantErr && c.name == "currency explicita" && c.body["currency"] != "USD" {
				t.Errorf("currency explicita perdida: %v", c.body["currency"])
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
		{name: "trim sourceName", body: crud.Body{"sourceName": "  Foo  "}},
		{name: "vazio ok", body: crud.Body{}},
		{name: "amount ok", body: crud.Body{"amount": 1.0}},
		{name: "amount zero", body: crud.Body{"amount": 0.0}, wantErr: true},
		{name: "date invalida", body: crud.Body{"date": "bad"}, wantErr: true},
		{name: "date ok", body: crud.Body{"date": "2026-05-01"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Update(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Update() err=%v, wantErr=%v", err, c.wantErr)
			}
			if c.name == "trim sourceName" && c.body["sourceName"] != "Foo" {
				t.Errorf("sourceName=%v", c.body["sourceName"])
			}
		})
	}
}
