package validation

import (
	"testing"

	"financaspro/server/modules/subscriptions/types"
	"financaspro/server/shared/crud"
)

func strPtr(s string) *string { return &s }
func int32Ptr(n int32) *int32 { return &n }

func TestCreate(t *testing.T) {
	cases := []struct {
		name    string
		req     types.CreateRequest
		wantErr bool
		wantName string
	}{
		{
			name:     "happy path",
			req:      types.CreateRequest{Name: "  Netflix  ", Amount: 55.9, Frequency: strPtr("monthly")},
			wantName: "Netflix",
		},
		{
			name: "com billingDay e nextBillingDate",
			req: types.CreateRequest{
				Name: "Spotify", Amount: 21.9,
				NextBillingDate: strPtr("2026-03-15"), BillingDay: int32Ptr(15),
			},
		},
		{name: "sem nome", req: types.CreateRequest{Amount: 10}, wantErr: true},
		{name: "nome vazio", req: types.CreateRequest{Name: "   ", Amount: 10}, wantErr: true},
		{name: "amount zero", req: types.CreateRequest{Name: "X", Amount: 0}, wantErr: true},
		{name: "amount negativo", req: types.CreateRequest{Name: "X", Amount: -1}, wantErr: true},
		{name: "frequency invalida", req: types.CreateRequest{Name: "X", Amount: 1, Frequency: strPtr("daily")}, wantErr: true},
		{name: "frequency weekly", req: types.CreateRequest{Name: "X", Amount: 1, Frequency: strPtr("weekly")}},
		{name: "nextBillingDate invalida", req: types.CreateRequest{Name: "X", Amount: 1, NextBillingDate: strPtr("bad")}, wantErr: true},
		{name: "nextBillingDate vazia ok", req: types.CreateRequest{Name: "X", Amount: 1, NextBillingDate: strPtr("")}},
		{name: "billingDay 0", req: types.CreateRequest{Name: "X", Amount: 1, BillingDay: int32Ptr(0)}, wantErr: true},
		{name: "billingDay 32", req: types.CreateRequest{Name: "X", Amount: 1, BillingDay: int32Ptr(32)}, wantErr: true},
		{name: "billingDay 1", req: types.CreateRequest{Name: "X", Amount: 1, BillingDay: int32Ptr(1)}},
		{name: "billingDay 31", req: types.CreateRequest{Name: "X", Amount: 1, BillingDay: int32Ptr(31)}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := c.req
			err := Create(&r)
			if (err != nil) != c.wantErr {
				t.Errorf("Create() err=%v, wantErr=%v", err, c.wantErr)
			}
			if err == nil && c.wantName != "" && r.Name != c.wantName {
				t.Errorf("name=%q, want %q", r.Name, c.wantName)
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
		{name: "trim name", body: crud.Body{"name": "  HBO  "}},
		{name: "vazio ok", body: crud.Body{}},
		{name: "amount ok", body: crud.Body{"amount": 10.0}},
		{name: "amount zero", body: crud.Body{"amount": 0.0}, wantErr: true},
		{name: "frequency yearly", body: crud.Body{"frequency": "yearly"}},
		{name: "frequency invalida", body: crud.Body{"frequency": "biweekly"}, wantErr: true},
		{name: "status paused", body: crud.Body{"status": "paused"}},
		{name: "status invalido", body: crud.Body{"status": "expired"}, wantErr: true},
		{name: "nextBillingDate invalida", body: crud.Body{"nextBillingDate": "x"}, wantErr: true},
		{name: "nextBillingDate ok", body: crud.Body{"nextBillingDate": "2026-06-01"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Update(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Update() err=%v, wantErr=%v", err, c.wantErr)
			}
			if c.name == "trim name" && c.body["name"] != "HBO" {
				t.Errorf("name=%v", c.body["name"])
			}
		})
	}
}

func TestCharge(t *testing.T) {
	cases := []struct {
		name    string
		date    *string
		wantErr bool
	}{
		{name: "nil ok", date: nil},
		{name: "vazio ok", date: strPtr("")},
		{name: "data valida", date: strPtr("2026-01-01")},
		{name: "data invalida", date: strPtr("01/01/2026"), wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Charge(&types.ChargeRequest{Date: c.date})
			if (err != nil) != c.wantErr {
				t.Errorf("Charge() err=%v, wantErr=%v", err, c.wantErr)
			}
		})
	}
}
