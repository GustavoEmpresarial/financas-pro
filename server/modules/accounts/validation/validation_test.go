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
			name: "happy path checking",
			body: crud.Body{"name": "Conta Corrente", "type": "checking", "balance": 100.0},
		},
		{
			name: "happy path saldo negativo",
			body: crud.Body{"name": "No vermelho", "type": "checking", "balance": -50.0},
		},
		{
			name: "happy path sem balance",
			body: crud.Body{"name": "Carteira", "type": "wallet"},
		},
		{
			name: "happy path savings",
			body: crud.Body{"name": "Poupança", "type": "savings", "balance": 0.0},
		},
		{
			name: "happy path investment",
			body: crud.Body{"name": "Invest", "type": "investment"},
		},
		{
			name:    "sem nome",
			body:    crud.Body{"type": "checking"},
			wantErr: true,
		},
		{
			name:    "nome vazio",
			body:    crud.Body{"name": "  ", "type": "checking"},
			wantErr: true,
		},
		{
			name:    "sem tipo",
			body:    crud.Body{"name": "Conta"},
			wantErr: true,
		},
		{
			name:    "tipo invalido",
			body:    crud.Body{"name": "Conta", "type": "crypto"},
			wantErr: true,
		},
		{
			name:    "balance nao numerico",
			body:    crud.Body{"name": "Conta", "type": "checking", "balance": "cem"},
			wantErr: true,
		},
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
		{name: "so nome", body: crud.Body{"name": "  Nova  "}},
		{name: "tipo valido", body: crud.Body{"type": "savings"}},
		{name: "balance negativo ok", body: crud.Body{"balance": -10.0}},
		{name: "vazio ok", body: crud.Body{}},
		{name: "tipo invalido", body: crud.Body{"type": "foo"}, wantErr: true},
		{name: "balance string", body: crud.Body{"balance": "x"}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Update(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Update() err=%v, wantErr=%v", err, c.wantErr)
			}
			if c.name == "so nome" && c.body["name"] != "Nova" {
				t.Errorf("Update deveria trimar name, got %v", c.body["name"])
			}
		})
	}
}
