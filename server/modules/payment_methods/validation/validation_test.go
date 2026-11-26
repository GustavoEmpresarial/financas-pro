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
		{name: "credit_card", body: crud.Body{"name": "Nubank", "type": "credit_card"}},
		{name: "debit_card", body: crud.Body{"name": "Debito", "type": "debit_card"}},
		{name: "cash", body: crud.Body{"name": "Dinheiro", "type": "cash"}},
		{name: "pix", body: crud.Body{"name": "Pix", "type": "pix"}},
		{name: "transfer", body: crud.Body{"name": "TED", "type": "transfer"}},
		{name: "other", body: crud.Body{"name": "Outro", "type": "other"}},
		{name: "sem nome", body: crud.Body{"type": "pix"}, wantErr: true},
		{name: "nome vazio", body: crud.Body{"name": " ", "type": "pix"}, wantErr: true},
		{name: "sem tipo", body: crud.Body{"name": "X"}, wantErr: true},
		{name: "tipo invalido", body: crud.Body{"name": "X", "type": "boleto"}, wantErr: true},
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
		{name: "trim name", body: crud.Body{"name": "  Pix  "}},
		{name: "tipo ok", body: crud.Body{"type": "cash"}},
		{name: "vazio ok", body: crud.Body{}},
		{name: "tipo invalido", body: crud.Body{"type": "cheque"}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Update(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Update() err=%v, wantErr=%v", err, c.wantErr)
			}
			if c.name == "trim name" && c.body["name"] != "Pix" {
				t.Errorf("name=%v", c.body["name"])
			}
		})
	}
}
