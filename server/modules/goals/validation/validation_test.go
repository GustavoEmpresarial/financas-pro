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
			name: "happy path minimo",
			body: crud.Body{"name": "Viagem"},
		},
		{
			name: "happy path completo",
			body: crud.Body{
				"name": "Casa", "targetAmount": 100000.0, "currentAmount": 1000.0,
				"monthlyTarget": 500.0, "deadline": "2028-12-31",
				"priority": "high", "status": "active",
			},
		},
		{name: "currentAmount zero ok", body: crud.Body{"name": "X", "currentAmount": 0.0}},
		{name: "sem nome", body: crud.Body{}, wantErr: true},
		{name: "nome vazio", body: crud.Body{"name": " "}, wantErr: true},
		{name: "targetAmount zero", body: crud.Body{"name": "X", "targetAmount": 0.0}, wantErr: true},
		{name: "targetAmount negativo", body: crud.Body{"name": "X", "targetAmount": -1.0}, wantErr: true},
		{name: "currentAmount negativo", body: crud.Body{"name": "X", "currentAmount": -1.0}, wantErr: true},
		{name: "monthlyTarget negativo", body: crud.Body{"name": "X", "monthlyTarget": -10.0}, wantErr: true},
		{name: "deadline invalida", body: crud.Body{"name": "X", "deadline": "31/12/2028"}, wantErr: true},
		{name: "priority invalida", body: crud.Body{"name": "X", "priority": "critical"}, wantErr: true},
		{name: "status invalido", body: crud.Body{"name": "X", "status": "done"}, wantErr: true},
		{name: "status paused", body: crud.Body{"name": "X", "status": "paused"}},
		{name: "priority medium", body: crud.Body{"name": "X", "priority": "medium"}},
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
		{name: "trim name", body: crud.Body{"name": "  Meta  "}},
		{name: "vazio ok", body: crud.Body{}},
		{name: "targetAmount ok", body: crud.Body{"targetAmount": 10.0}},
		{name: "targetAmount zero", body: crud.Body{"targetAmount": 0.0}, wantErr: true},
		{name: "currentAmount negativo", body: crud.Body{"currentAmount": -1.0}, wantErr: true},
		{name: "status cancelled", body: crud.Body{"status": "cancelled"}},
		{name: "status invalido", body: crud.Body{"status": "archived"}, wantErr: true},
		{name: "deadline invalida", body: crud.Body{"deadline": "x"}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Update(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Update() err=%v, wantErr=%v", err, c.wantErr)
			}
			if c.name == "trim name" && c.body["name"] != "Meta" {
				t.Errorf("name=%v", c.body["name"])
			}
		})
	}
}
