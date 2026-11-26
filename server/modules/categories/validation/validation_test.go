package validation

import (
	"testing"

	"financaspro/server/shared/crud"
)

func TestCreate(t *testing.T) {
	cases := []struct {
		name      string
		body      crud.Body
		wantErr   bool
		wantColor string
		wantIcon  string
		wantDef   bool
	}{
		{
			name:      "happy path expense com defaults",
			body:      crud.Body{"name": "Mercado", "type": "expense"},
			wantColor: defaultColor,
			wantIcon:  defaultIcon,
			wantDef:   false,
		},
		{
			name: "happy path income com overrides",
			body: crud.Body{"name": "Salário", "type": "income", "color": "#fff", "icon": "cash", "isDefault": true},
		},
		{name: "sem nome", body: crud.Body{"type": "expense"}, wantErr: true},
		{name: "nome vazio", body: crud.Body{"name": "  ", "type": "expense"}, wantErr: true},
		{name: "sem tipo", body: crud.Body{"name": "X"}, wantErr: true},
		{name: "tipo invalido", body: crud.Body{"name": "X", "type": "transfer"}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Create(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Create() err=%v, wantErr=%v", err, c.wantErr)
			}
			if err != nil {
				return
			}
			if c.wantColor != "" && c.body["color"] != c.wantColor {
				t.Errorf("color=%v, want %v", c.body["color"], c.wantColor)
			}
			if c.wantIcon != "" && c.body["icon"] != c.wantIcon {
				t.Errorf("icon=%v, want %v", c.body["icon"], c.wantIcon)
			}
			if c.name == "happy path expense com defaults" {
				if c.body["isDefault"] != false {
					t.Errorf("isDefault=%v", c.body["isDefault"])
				}
			}
			if c.name == "happy path income com overrides" {
				if c.body["color"] != "#fff" || c.body["icon"] != "cash" {
					t.Errorf("overrides perdidos: %v", c.body)
				}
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
		{name: "trim name", body: crud.Body{"name": "  Foo  "}},
		{name: "tipo income", body: crud.Body{"type": "income"}},
		{name: "vazio ok", body: crud.Body{}},
		{name: "tipo invalido", body: crud.Body{"type": "other"}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Update(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Update() err=%v, wantErr=%v", err, c.wantErr)
			}
			if c.name == "trim name" && c.body["name"] != "Foo" {
				t.Errorf("name=%v", c.body["name"])
			}
		})
	}
}
