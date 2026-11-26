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
				"name": "Bitcoin", "symbol": "BTC",
				"quantity": 0.5, "avgPrice": 100000.0, "currentPrice": 110000.0,
				"purchaseDate": "2025-06-01",
			},
		},
		{
			name: "precos zero ok",
			body: crud.Body{"name": "ETH", "symbol": "ETH", "quantity": 1.0, "avgPrice": 0.0, "currentPrice": 0.0},
		},
		{name: "sem nome", body: crud.Body{"symbol": "BTC"}, wantErr: true},
		{name: "sem symbol", body: crud.Body{"name": "Bitcoin"}, wantErr: true},
		{name: "symbol vazio", body: crud.Body{"name": "Bitcoin", "symbol": " "}, wantErr: true},
		{name: "quantity zero", body: crud.Body{"name": "X", "symbol": "X", "quantity": 0.0}, wantErr: true},
		{name: "quantity negativo", body: crud.Body{"name": "X", "symbol": "X", "quantity": -1.0}, wantErr: true},
		{name: "avgPrice negativo", body: crud.Body{"name": "X", "symbol": "X", "avgPrice": -1.0}, wantErr: true},
		{name: "currentPrice negativo", body: crud.Body{"name": "X", "symbol": "X", "currentPrice": -0.01}, wantErr: true},
		{name: "purchaseDate invalida", body: crud.Body{"name": "X", "symbol": "X", "purchaseDate": "2025/06/01"}, wantErr: true},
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
		{name: "trim campos", body: crud.Body{"name": "  BTC  ", "symbol": "  btc  "}},
		{name: "vazio ok", body: crud.Body{}},
		{name: "quantity ok", body: crud.Body{"quantity": 2.0}},
		{name: "quantity zero", body: crud.Body{"quantity": 0.0}, wantErr: true},
		{name: "avgPrice negativo", body: crud.Body{"avgPrice": -1.0}, wantErr: true},
		{name: "date invalida", body: crud.Body{"purchaseDate": "nope"}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Update(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Update() err=%v, wantErr=%v", err, c.wantErr)
			}
			if c.name == "trim campos" {
				if c.body["name"] != "BTC" || c.body["symbol"] != "btc" {
					t.Errorf("trim falhou: %v", c.body)
				}
			}
		})
	}
}
