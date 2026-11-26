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
			body: crud.Body{"name": "Nubank", "totalLimit": 5000.0, "closingDay": 10.0, "dueDay": 17.0},
		},
		{
			name: "limites de dia",
			body: crud.Body{"name": "Visa", "totalLimit": 1.0, "closingDay": 1.0, "dueDay": 31.0},
		},
		{name: "sem nome", body: crud.Body{"totalLimit": 100.0}, wantErr: true},
		{name: "nome vazio", body: crud.Body{"name": " ", "totalLimit": 100.0}, wantErr: true},
		{name: "totalLimit zero", body: crud.Body{"name": "X", "totalLimit": 0.0}, wantErr: true},
		{name: "totalLimit negativo", body: crud.Body{"name": "X", "totalLimit": -10.0}, wantErr: true},
		{name: "closingDay 0", body: crud.Body{"name": "X", "closingDay": 0.0}, wantErr: true},
		{name: "closingDay 32", body: crud.Body{"name": "X", "closingDay": 32.0}, wantErr: true},
		{name: "closingDay fracional", body: crud.Body{"name": "X", "closingDay": 10.5}, wantErr: true},
		{name: "dueDay 0", body: crud.Body{"name": "X", "dueDay": 0.0}, wantErr: true},
		{name: "dueDay 32", body: crud.Body{"name": "X", "dueDay": 32.0}, wantErr: true},
		{name: "sem dias ok", body: crud.Body{"name": "X"}},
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
		{name: "trim name", body: crud.Body{"name": "  Card  "}},
		{name: "vazio ok", body: crud.Body{}},
		{name: "totalLimit ok", body: crud.Body{"totalLimit": 100.0}},
		{name: "totalLimit zero", body: crud.Body{"totalLimit": 0.0}, wantErr: true},
		{name: "closingDay invalido", body: crud.Body{"closingDay": 40.0}, wantErr: true},
		{name: "dueDay ok", body: crud.Body{"dueDay": 15.0}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Update(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Update() err=%v, wantErr=%v", err, c.wantErr)
			}
			if c.name == "trim name" && c.body["name"] != "Card" {
				t.Errorf("name=%v", c.body["name"])
			}
		})
	}
}
