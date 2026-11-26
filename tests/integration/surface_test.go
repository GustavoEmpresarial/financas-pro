//go:build integration

package integration

import (
	"net/http"
	"testing"
)

// TestAPISurface percorre os endpoints que os testes focados ainda nao
// exercitam — CRUD "simples", acoes de bills/subscriptions, alt-investments
// com moedas, upload, perfil, diagnostics — para cobertura com -coverpkg.
func TestAPISurface(t *testing.T) {
	email := "surface" + randomSuffix() + "@teste.com"
	anon := &client{t: t}

	var reg struct {
		Token string `json:"token"`
		User  struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"user"`
	}
	anon.do("POST", "/api/auth/register", map[string]any{
		"email": email, "password": "segredo123",
	}, &reg, http.StatusOK)
	c := &client{t: t, token: reg.Token}

	t.Run("health", func(t *testing.T) {
		var out struct {
			OK   bool   `json:"ok"`
			Time string `json:"time"`
		}
		(&client{t: t}).do("GET", "/api/health", nil, &out, http.StatusOK)
		if !out.OK || out.Time == "" {
			t.Errorf("health incompleto: %+v", out)
		}
	})

	t.Run("login", func(t *testing.T) {
		anon.t = t
		c.t = t
		var out struct{ Token string }
		anon.do("POST", "/api/auth/login", map[string]any{
			"email": email, "password": "segredo123",
		}, &out, http.StatusOK)
		if out.Token == "" {
			t.Fatal("login sem token")
		}
		c.do("GET", "/api/auth/me", nil, nil, http.StatusOK)
	})

	t.Run("profile", func(t *testing.T) {
		c.t = t
		c.do("PUT", "/api/profile", map[string]any{
			"displayName":     "Surface User",
			"themePreference": "dark",
		}, nil, http.StatusOK)
		var out struct {
			Data struct {
				DisplayName     *string `json:"displayName"`
				ThemePreference *string `json:"themePreference"`
			} `json:"data"`
		}
		c.do("GET", "/api/profile", nil, &out, http.StatusOK)
		if out.Data.DisplayName == nil || *out.Data.DisplayName != "Surface User" {
			t.Errorf("displayName = %v", out.Data.DisplayName)
		}
	})

	t.Run("diagnostics", func(t *testing.T) {
		c.t = t
		c.do("POST", "/api/diagnostics/errors", map[string]any{
			"level":   "error",
			"message": "surface integration boom",
			"stack":   "at TestAPISurface",
			"path":    "/surface",
			"context": map[string]any{"from": "integration"},
		}, nil, http.StatusOK)
		var list struct {
			Data []map[string]any `json:"data"`
		}
		c.do("GET", "/api/diagnostics/errors?limit=5", nil, &list, http.StatusOK)
		if len(list.Data) == 0 {
			t.Error("esperava ao menos um erro reportado")
		}
	})

	c.t = t
	acc := c.createID("/api/accounts", map[string]any{
		"name": "Surface Corrente", "type": "checking", "balance": 5000,
	})
	acc2 := c.createID("/api/accounts", map[string]any{
		"name": "Surface Poupanca", "type": "savings", "balance": 1000,
	})
	c.do("PUT", "/api/accounts/"+acc, map[string]any{"name": "Surface Corrente+", "bank": "Nubank"}, nil, http.StatusOK)
	c.do("GET", "/api/accounts", nil, nil, http.StatusOK)

	cat := c.createID("/api/categories", map[string]any{
		"name": "Surface Cat", "type": "expense", "color": "#112233", "icon": "home",
	})
	c.do("PUT", "/api/categories/"+cat, map[string]any{"name": "Surface Cat+"}, nil, http.StatusOK)
	c.do("GET", "/api/categories", nil, nil, http.StatusOK)

	t.Run("category_budgets", func(t *testing.T) {
		c.t = t
		bud := c.createID("/api/category-budgets", map[string]any{
			"categoryId": cat, "month": "2026-09", "amount": 800,
		})
		c.do("GET", "/api/category-budgets?month=2026-09", nil, nil, http.StatusOK)
		c.do("DELETE", "/api/category-budgets/"+bud, nil, nil, http.StatusOK)
	})

	c.t = t
	pm := c.createID("/api/payment-methods", map[string]any{
		"name": "Surface PIX", "type": "pix",
	})
	c.do("PUT", "/api/payment-methods/"+pm, map[string]any{"name": "Surface PIX+"}, nil, http.StatusOK)
	c.do("GET", "/api/payment-methods", nil, nil, http.StatusOK)

	card := c.createID("/api/credit-cards", map[string]any{
		"name": "Surface Visa", "totalLimit": 3000, "closingDay": 10, "dueDay": 17,
	})
	c.do("PUT", "/api/credit-cards/"+card, map[string]any{"totalLimit": 3500}, nil, http.StatusOK)
	c.do("GET", "/api/credit-cards", nil, nil, http.StatusOK)

	t.Run("transactions", func(t *testing.T) {
		c.t = t
		tx := c.createID("/api/transactions", map[string]any{
			"type": "expense", "amount": 40, "date": "2026-09-05",
			"title": "Cafe", "accountId": acc, "categoryId": cat,
			"paymentMethodId": pm,
		})
		c.do("PUT", "/api/transactions/"+tx, map[string]any{"title": "Cafe+"}, nil, http.StatusOK)
		c.do("PUT", "/api/transactions/"+tx+"/status", map[string]any{"status": "pending"}, nil, http.StatusOK)
		c.do("GET", "/api/transactions", nil, nil, http.StatusOK)

		c.do("POST", "/api/transactions/bulk", map[string]any{
			"transactions": []map[string]any{
				{"type": "expense", "amount": 11, "date": "2026-09-06", "title": "Bulk1", "accountId": acc},
				{"type": "income", "amount": 22, "date": "2026-09-06", "title": "Bulk2", "accountId": acc},
			},
		}, nil, http.StatusOK)

		recurring := c.createID("/api/transactions", map[string]any{
			"type": "expense", "amount": 15, "date": "2026-09-07",
			"title": "Assinatura futura", "accountId": acc,
			"isRecurring": true, "recurrenceInterval": "monthly",
		})
		c.do("POST", "/api/transactions/"+recurring+"/convert-recurring", map[string]any{
			"frequency": "monthly",
		}, nil, http.StatusOK)

		// Soft-delete individual no fim do bloco; bulk delete cobre o outro caminho.
		extra := c.createID("/api/transactions", map[string]any{
			"type": "expense", "amount": 5, "date": "2026-09-08", "title": "Lixo", "accountId": acc,
		})
		c.do("PUT", "/api/transactions/bulk", map[string]any{
			"ids": []string{extra}, "updates": map[string]any{"title": "Lixo+"},
		}, nil, http.StatusOK)
		c.do("DELETE", "/api/transactions/bulk", map[string]any{
			"ids": []string{extra},
		}, nil, http.StatusOK)
		c.do("DELETE", "/api/transactions/"+tx, nil, nil, http.StatusOK)
	})

	t.Run("transfers", func(t *testing.T) {
		c.t = t
		id := c.createID("/api/transfers", map[string]any{
			"fromAccountId": acc, "toAccountId": acc2, "amount": 50, "fee": 0, "date": "2026-09-09",
		})
		c.do("GET", "/api/transfers", nil, nil, http.StatusOK)
		c.do("DELETE", "/api/transfers/"+id, nil, nil, http.StatusOK)
	})

	t.Run("bills", func(t *testing.T) {
		c.t = t
		bill := c.createID("/api/bills", map[string]any{
			"title": "Luz surface", "amount": 120, "dueDate": "2026-09-20",
			"categoryId": cat, "accountId": acc, "priority": "medium",
		})
		c.do("PUT", "/api/bills/"+bill, map[string]any{"amount": 130}, nil, http.StatusOK)
		c.do("PUT", "/api/bills/"+bill+"/toggle-paid", nil, nil, http.StatusOK)
		c.do("PUT", "/api/bills/"+bill+"/toggle-paid", nil, nil, http.StatusOK) // despagar
		c.do("POST", "/api/bills/"+bill+"/postpone", map[string]any{"months": 1}, nil, http.StatusOK)

		toSplit := c.createID("/api/bills", map[string]any{
			"title": "Parcelavel", "amount": 300, "dueDate": "2026-10-01",
		})
		c.do("POST", "/api/bills/"+toSplit+"/split", map[string]any{"parcels": 3}, nil, http.StatusOK)
		c.do("GET", "/api/bills?month=2026-09", nil, nil, http.StatusOK)
		c.do("DELETE", "/api/bills/"+bill, nil, nil, http.StatusOK)
	})

	t.Run("earnings", func(t *testing.T) {
		c.t = t
		id := c.createID("/api/earnings", map[string]any{
			"sourceName": "Bonus", "amount": 300, "date": "2026-09-10", "accountId": acc,
		})
		c.do("PUT", "/api/earnings/"+id, map[string]any{"amount": 350}, nil, http.StatusOK)
		c.do("GET", "/api/earnings", nil, nil, http.StatusOK)
		c.do("DELETE", "/api/earnings/"+id, nil, nil, http.StatusOK)
	})

	t.Run("subscriptions", func(t *testing.T) {
		c.t = t
		sub := c.createID("/api/subscriptions", map[string]any{
			"name": "Netflix Surface", "amount": 55.9,
			"frequency": "monthly", "nextBillingDate": "2026-09-15",
			"accountId": acc, "categoryId": cat, "paymentMethodId": pm,
		})
		c.do("PUT", "/api/subscriptions/"+sub, map[string]any{"amount": 59.9}, nil, http.StatusOK)
		c.do("POST", "/api/subscriptions/charge/"+sub, map[string]any{
			"date": "2026-10-15",
		}, nil, http.StatusOK)
		c.do("GET", "/api/subscriptions", nil, nil, http.StatusOK)
		c.do("DELETE", "/api/subscriptions/"+sub, nil, nil, http.StatusOK)
	})

	t.Run("goals", func(t *testing.T) {
		c.t = t
		id := c.createID("/api/goals", map[string]any{
			"name": "Emergencia", "targetAmount": 10000, "currentAmount": 100,
			"priority": "high", "status": "active", "deadline": "2027-01-01",
		})
		c.do("PUT", "/api/goals/"+id, map[string]any{"currentAmount": 250}, nil, http.StatusOK)
		c.do("GET", "/api/goals", nil, nil, http.StatusOK)
		c.do("DELETE", "/api/goals/"+id, nil, nil, http.StatusOK)
	})

	t.Run("investments", func(t *testing.T) {
		c.t = t
		id := c.createID("/api/investments", map[string]any{
			"name": "CDB Surface", "amountInvested": 2000, "currentValue": 2100,
			"purchaseDate": "2026-01-15",
		})
		c.do("PUT", "/api/investments/"+id, map[string]any{"currentValue": 2200}, nil, http.StatusOK)
		c.do("GET", "/api/investments", nil, nil, http.StatusOK)
		c.do("DELETE", "/api/investments/"+id, nil, nil, http.StatusOK)
	})

	t.Run("crypto", func(t *testing.T) {
		c.t = t
		id := c.createID("/api/crypto", map[string]any{
			"name": "Bitcoin", "symbol": "BTC", "quantity": 0.01,
			"avgPrice": 300000, "currentPrice": 350000, "purchaseDate": "2026-02-01",
		})
		c.do("PUT", "/api/crypto/"+id, map[string]any{"currentPrice": 360000}, nil, http.StatusOK)
		c.do("GET", "/api/crypto", nil, nil, http.StatusOK)
		c.do("DELETE", "/api/crypto/"+id, nil, nil, http.StatusOK)
	})

	t.Run("alt_investments", func(t *testing.T) {
		c.t = t
		for _, cur := range []string{"BRL", "USD", "CRYPTO"} {
			inv := c.createID("/api/alt-investments", map[string]any{
				"name": "Alt " + cur, "investedAmount": 1000, "currentValue": 1100,
				"purchaseDate": "2026-03-01", "currency": cur,
			})
			c.do("PUT", "/api/alt-investments/"+inv, map[string]any{"currentValue": 1150}, nil, http.StatusOK)

			earn := c.createID("/api/alt-investments/"+inv+"/earnings", map[string]any{
				"amount": 50, "type": "dividend", "date": "2026-09-01",
			})
			c.do("PUT", "/api/alt-investments/earnings/"+earn, map[string]any{
				"amount": 55, "type": "interest",
			}, nil, http.StatusOK)
			c.do("GET", "/api/alt-investments/"+inv+"/earnings", nil, nil, http.StatusOK)
			c.do("DELETE", "/api/alt-investments/earnings/"+earn, nil, nil, http.StatusOK)
			c.do("DELETE", "/api/alt-investments/"+inv, nil, nil, http.StatusOK)
		}
		c.do("GET", "/api/alt-investments", nil, nil, http.StatusOK)
	})

	t.Run("upload", func(t *testing.T) {
		c.t = t
		url := c.uploadPNG("avatars")
		if url == "" || url[:9] != "/uploads/" {
			t.Errorf("url inesperada: %q", url)
		}
		c.do("PUT", "/api/profile", map[string]any{"avatarUrl": url}, nil, http.StatusOK)
	})

	t.Run("audit", func(t *testing.T) {
		c.t = t
		c.do("GET", "/api/audit/financial_accounts/"+acc, nil, nil, http.StatusOK)
	})

	// Soft-delete final dos recursos CRUD que ficaram vivos.
	c.t = t
	c.do("DELETE", "/api/payment-methods/"+pm, nil, nil, http.StatusOK)
	c.do("DELETE", "/api/credit-cards/"+card, nil, nil, http.StatusOK)
	c.do("DELETE", "/api/categories/"+cat, nil, nil, http.StatusOK)
	c.do("DELETE", "/api/accounts/"+acc2, nil, nil, http.StatusOK)
	c.do("DELETE", "/api/accounts/"+acc, nil, nil, http.StatusOK)
}
