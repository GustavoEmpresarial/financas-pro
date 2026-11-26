package validation

import (
	"testing"

	"financaspro/server/shared/crud"
)

func TestCreate(t *testing.T) {
	cases := []struct {
		name         string
		body         crud.Body
		wantErr      bool
		wantCurrency string
	}{
		{
			name:         "happy path BRL explicito",
			body:         crud.Body{"name": "CDB", "investedAmount": 1000.0, "currentValue": 1100.0, "purchaseDate": "2026-01-15", "currency": "BRL"},
			wantCurrency: "BRL",
		},
		{
			name:         "happy path USD",
			body:         crud.Body{"name": "Stock", "investedAmount": 500.0, "currency": "USD"},
			wantCurrency: "USD",
		},
		{
			name:         "happy path CRYPTO",
			body:         crud.Body{"name": "BTC bag", "investedAmount": 0.0, "currency": "CRYPTO"},
			wantCurrency: "CRYPTO",
		},
		{
			name:         "currency ausente vira BRL",
			body:         crud.Body{"name": "Tesouro", "investedAmount": 200.0},
			wantCurrency: "BRL",
		},
		{
			name:         "currency vazio vira BRL",
			body:         crud.Body{"name": "Tesouro", "investedAmount": 200.0, "currency": ""},
			wantCurrency: "BRL",
		},
		{
			name:         "currency nil vira BRL",
			body:         crud.Body{"name": "Tesouro", "investedAmount": 200.0, "currency": nil},
			wantCurrency: "BRL",
		},
		{
			name:    "com maturityDate",
			body:    crud.Body{"name": "LCI", "investedAmount": 100.0, "maturityDate": "2027-12-31"},
			wantCurrency: "BRL",
		},
		{
			name:    "sem nome",
			body:    crud.Body{"investedAmount": 100.0},
			wantErr: true,
		},
		{
			name:    "sem investedAmount",
			body:    crud.Body{"name": "CDB"},
			wantErr: true,
		},
		{
			name:    "investedAmount negativo",
			body:    crud.Body{"name": "CDB", "investedAmount": -1.0},
			wantErr: true,
		},
		{
			name:    "currentValue negativo",
			body:    crud.Body{"name": "CDB", "investedAmount": 10.0, "currentValue": -5.0},
			wantErr: true,
		},
		{
			name:    "purchaseDate invalida",
			body:    crud.Body{"name": "CDB", "investedAmount": 10.0, "purchaseDate": "15/01/2026"},
			wantErr: true,
		},
		{
			name:    "maturityDate invalida",
			body:    crud.Body{"name": "CDB", "investedAmount": 10.0, "maturityDate": "2026-13-01"},
			wantErr: true,
		},
		{
			name:    "currency invalida",
			body:    crud.Body{"name": "CDB", "investedAmount": 10.0, "currency": "EUR"},
			wantErr: true,
		},
		{
			name:    "investedAmount nao numerico",
			body:    crud.Body{"name": "CDB", "investedAmount": "mil"},
			wantErr: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Create(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Create() err=%v, wantErr=%v", err, c.wantErr)
			}
			if !c.wantErr && c.wantCurrency != "" {
				if got, _ := c.body["currency"].(string); got != c.wantCurrency {
					t.Errorf("currency=%q, want %q", got, c.wantCurrency)
				}
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	t.Run("currency e removida", func(t *testing.T) {
		body := crud.Body{"currency": "USD", "investedAmount": 50.0}
		if err := Update(&body); err != nil {
			t.Fatalf("Update() err=%v", err)
		}
		if _, ok := body["currency"]; ok {
			t.Errorf("currency deveria ser removida, ainda presente: %v", body["currency"])
		}
	})

	cases := []struct {
		name    string
		body    crud.Body
		wantErr bool
	}{
		{name: "happy path", body: crud.Body{"name": "  Novo  ", "currentValue": 0.0}},
		{name: "vazio ok", body: crud.Body{}},
		{name: "investedAmount negativo", body: crud.Body{"investedAmount": -1.0}, wantErr: true},
		{name: "currentValue negativo", body: crud.Body{"currentValue": -0.01}, wantErr: true},
		{name: "purchaseDate invalida", body: crud.Body{"purchaseDate": "ontem"}, wantErr: true},
		{name: "maturityDate invalida", body: crud.Body{"maturityDate": "2026-02-30"}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Update(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("Update() err=%v, wantErr=%v", err, c.wantErr)
			}
			if c.name == "happy path" && c.body["name"] != "Novo" {
				t.Errorf("name deveria ser trimado, got %v", c.body["name"])
			}
		})
	}
}

func TestCreateEarning(t *testing.T) {
	cases := []struct {
		name     string
		body     crud.Body
		wantErr  bool
		wantType string
	}{
		{
			name:     "happy path dividend",
			body:     crud.Body{"amount": 10.0, "type": "dividend", "date": "2026-03-01"},
			wantType: "dividend",
		},
		{
			name:     "type ausente vira appreciation",
			body:     crud.Body{"amount": 5.0, "date": "2026-03-01"},
			wantType: "appreciation",
		},
		{
			name:     "type vazio vira appreciation",
			body:     crud.Body{"amount": 5.0, "date": "2026-03-01", "type": ""},
			wantType: "appreciation",
		},
		{
			name:     "interest",
			body:     crud.Body{"amount": 1.0, "type": "interest", "date": "2026-01-01"},
			wantType: "interest",
		},
		{
			name:     "redemption",
			body:     crud.Body{"amount": 100.0, "type": "redemption", "date": "2026-01-01"},
			wantType: "redemption",
		},
		{
			name:    "sem amount",
			body:    crud.Body{"date": "2026-01-01"},
			wantErr: true,
		},
		{
			name:    "amount zero",
			body:    crud.Body{"amount": 0.0, "date": "2026-01-01"},
			wantErr: true,
		},
		{
			name:    "amount negativo",
			body:    crud.Body{"amount": -1.0, "date": "2026-01-01"},
			wantErr: true,
		},
		{
			name:    "sem date",
			body:    crud.Body{"amount": 10.0},
			wantErr: true,
		},
		{
			name:    "date invalida",
			body:    crud.Body{"amount": 10.0, "date": "2026/01/01"},
			wantErr: true,
		},
		{
			name:    "type invalido",
			body:    crud.Body{"amount": 10.0, "date": "2026-01-01", "type": "bonus"},
			wantErr: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := CreateEarning(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("CreateEarning() err=%v, wantErr=%v", err, c.wantErr)
			}
			if !c.wantErr && c.wantType != "" {
				if got, _ := c.body["type"].(string); got != c.wantType {
					t.Errorf("type=%q, want %q", got, c.wantType)
				}
			}
		})
	}
}

func TestUpdateEarning(t *testing.T) {
	cases := []struct {
		name    string
		body    crud.Body
		wantErr bool
	}{
		{name: "happy path", body: crud.Body{"amount": 20.0, "type": "dividend", "date": "2026-04-01"}},
		{name: "so amount", body: crud.Body{"amount": 1.0}},
		{name: "vazio ok", body: crud.Body{}},
		{name: "amount zero", body: crud.Body{"amount": 0.0}, wantErr: true},
		{name: "amount negativo", body: crud.Body{"amount": -2.0}, wantErr: true},
		{name: "type invalido", body: crud.Body{"type": "gift"}, wantErr: true},
		{name: "date invalida", body: crud.Body{"date": "bad"}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := UpdateEarning(&c.body)
			if (err != nil) != c.wantErr {
				t.Errorf("UpdateEarning() err=%v, wantErr=%v", err, c.wantErr)
			}
		})
	}
}
