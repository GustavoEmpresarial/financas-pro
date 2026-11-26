package validation

import (
	"testing"

	"financaspro/server/modules/transfers/types"
	"financaspro/server/shared/dates"
)

func floatPtr(f float64) *float64 { return &f }

func TestCreate(t *testing.T) {
	cases := []struct {
		name     string
		req      types.CreateRequest
		wantErr  bool
		wantDate bool // expect Date filled with today when empty
	}{
		{
			name: "happy path",
			req:  types.CreateRequest{FromAccountID: "a1", ToAccountID: "a2", Amount: 100, Date: "2026-01-15"},
		},
		{
			name:     "date vazia vira hoje",
			req:      types.CreateRequest{FromAccountID: "a1", ToAccountID: "a2", Amount: 10},
			wantDate: true,
		},
		{
			name: "fee zero ok",
			req:  types.CreateRequest{FromAccountID: "a1", ToAccountID: "a2", Amount: 10, Date: "2026-01-01", Fee: floatPtr(0)},
		},
		{
			name: "fee positiva ok",
			req:  types.CreateRequest{FromAccountID: "a1", ToAccountID: "a2", Amount: 10, Date: "2026-01-01", Fee: floatPtr(2.5)},
		},
		{name: "sem from", req: types.CreateRequest{ToAccountID: "a2", Amount: 10, Date: "2026-01-01"}, wantErr: true},
		{name: "sem to", req: types.CreateRequest{FromAccountID: "a1", Amount: 10, Date: "2026-01-01"}, wantErr: true},
		{name: "from vazio", req: types.CreateRequest{FromAccountID: "  ", ToAccountID: "a2", Amount: 10, Date: "2026-01-01"}, wantErr: true},
		{name: "mesma conta", req: types.CreateRequest{FromAccountID: "a1", ToAccountID: "a1", Amount: 10, Date: "2026-01-01"}, wantErr: true},
		{name: "amount zero", req: types.CreateRequest{FromAccountID: "a1", ToAccountID: "a2", Amount: 0, Date: "2026-01-01"}, wantErr: true},
		{name: "amount negativo", req: types.CreateRequest{FromAccountID: "a1", ToAccountID: "a2", Amount: -1, Date: "2026-01-01"}, wantErr: true},
		{name: "fee negativa", req: types.CreateRequest{FromAccountID: "a1", ToAccountID: "a2", Amount: 10, Date: "2026-01-01", Fee: floatPtr(-1)}, wantErr: true},
		{name: "date invalida", req: types.CreateRequest{FromAccountID: "a1", ToAccountID: "a2", Amount: 10, Date: "bad"}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := c.req
			err := Create(&r)
			if (err != nil) != c.wantErr {
				t.Errorf("Create() err=%v, wantErr=%v", err, c.wantErr)
			}
			if err == nil && c.wantDate {
				if r.Date != dates.Today() {
					t.Errorf("Date=%q, want today %q", r.Date, dates.Today())
				}
			}
		})
	}
}
