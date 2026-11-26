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
			body: crud.Body{"categoryId": "cat-1", "month": "2026-03", "amount": 500.0},
		},
		{name: "sem categoryId", body: crud.Body{"month": "2026-03", "amount": 10.0}, wantErr: true},
		{name: "categoryId vazio", body: crud.Body{"categoryId": " ", "month": "2026-03", "amount": 10.0}, wantErr: true},
		{name: "sem month", body: crud.Body{"categoryId": "c", "amount": 10.0}, wantErr: true},
		{name: "month invalido dia", body: crud.Body{"categoryId": "c", "month": "2026-03-01", "amount": 10.0}, wantErr: true},
		{name: "month invalido", body: crud.Body{"categoryId": "c", "month": "03/2026", "amount": 10.0}, wantErr: true},
		{name: "month mes 13", body: crud.Body{"categoryId": "c", "month": "2026-13", "amount": 10.0}, wantErr: true},
		{name: "sem amount", body: crud.Body{"categoryId": "c", "month": "2026-03"}, wantErr: true},
		{name: "amount zero", body: crud.Body{"categoryId": "c", "month": "2026-03", "amount": 0.0}, wantErr: true},
		{name: "amount negativo", body: crud.Body{"categoryId": "c", "month": "2026-03", "amount": -1.0}, wantErr: true},
		{name: "amount string", body: crud.Body{"categoryId": "c", "month": "2026-03", "amount": "100"}, wantErr: true},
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
