package validation

import (
	"testing"

	"financaspro/server/shared/crud"
)

func TestCreate(t *testing.T) {
	cases := []struct {
		name    string
		body    crud.Body
		wantErr bool
	}{
		{
			name: "happy path",
			body: crud.Body{
				"name": "PETR4", "amountInvested": 1000.0, "currentValue": 1200.0,
				"purchaseDate": "2025-01-10",
			},
		},
		{
			name: "valores zero ok",
			body: crud.Body{"name": "ZERADO", "amountInvested": 0.0, "currentValue": 0.0},
		},
		{name: "sem nome", body: crud.Body{"amountInvested": 10.0}, wantErr: true},
		{name: "nome vazio", body: crud.Body{"name": " "}, wantErr: true},
		{name: "amountInvested negativo", body: crud.Body{"name": "X", "amountInvested": -1.0}, wantErr: true},
		{name: "currentValue negativo", body: crud.Body{"name": "X", "currentValue": -0.01}, wantErr: true},
		{name: "purchaseDate invalida", body: crud.Body{"name": "X", "purchaseDate": "10/01/2025"}, wantErr: true},
		{name: "amountInvested string", body: crud.Body{"name": "X", "amountInvested": "100"}, wantErr: true},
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
		{name: "trim name e ticker", body: crud.Body{"name": "  Acao  ", "ticker": "  petr4  "}},
		{name: "vazio ok", body: crud.Body{}},
		{name: "amountInvested negativo", body: crud.Body{"amountInvested": -5.0}, wantErr: true},
		{name: "currentValue negativo", body: crud.Body{"currentValue": -1.0}, wantErr: true},
		{name: "date invalida", body: crud.Body{"purchaseDate": "bad"}, wantErr: true},
		{name: "valores ok", body: crud.Body{"amountInvested": 0.0, "currentValue": 0.0}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Update(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Update() err=%v, wantErr=%v", err, c.wantErr)
			}
			if c.name == "trim name e ticker" {
				if c.body["name"] != "Acao" || c.body["ticker"] != "petr4" {
					t.Errorf("trim falhou: %v", c.body)
				}
			}
		})
	}
}
