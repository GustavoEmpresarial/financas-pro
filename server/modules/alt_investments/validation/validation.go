// Package validation valida a entrada do modulo alt_investments.
package validation

import (
	"financaspro/server/shared/crud"
	"financaspro/server/shared/validate"
)

// earningTypes vem do comentario do schema.prisma em AltInvestmentEarning.
var earningTypes = []string{"dividend", "interest", "redemption", "appreciation"}

var currencies = []string{"BRL", "USD", "CRYPTO"}

func Create(b *crud.Body) error {
	body := validate.Body(*b)
	if _, ok := body["currency"]; !ok || body["currency"] == nil || body["currency"] == "" {
		body["currency"] = "BRL"
	}
	return validate.First(
		validate.Required(body, "name", "Nome"),
		// invested_amount e NOT NULL sem default — sem Required o INSERT estoura 500.
		validate.Required(body, "investedAmount", "Valor investido"),
		validate.NotNegative(body, "investedAmount", "Valor investido"),
		validate.NotNegative(body, "currentValue", "Valor atual"),
		validate.Date(body, "purchaseDate", "Data da compra"),
		validate.Date(body, "maturityDate", "Data de vencimento"),
		validate.OneOf(body, "currency", "Moeda", currencies...),
	)
}

func Update(b *crud.Body) error {
	body := validate.Body(*b)
	validate.Trim(body, "name")
	// Moeda e imutavel apos create — relabel USD↔BRL sem conversao corrompe ganhos.
	delete(body, "currency")
	return validate.First(
		validate.NotNegative(body, "investedAmount", "Valor investido"),
		validate.NotNegative(body, "currentValue", "Valor atual"),
		validate.Date(body, "purchaseDate", "Data da compra"),
		validate.Date(body, "maturityDate", "Data de vencimento"),
	)
}

// CreateEarning valida o sub-recurso /alt-investments/{id}/earnings.
func CreateEarning(b *crud.Body) error {
	body := validate.Body(*b)
	// A tela de ganhos diarios nao pede tipo — appreciation cobre "recebi valor".
	if _, ok := body["type"]; !ok || body["type"] == nil || body["type"] == "" {
		body["type"] = "appreciation"
	}
	return validate.First(
		validate.Required(body, "amount", "Valor"),
		validate.Positive(body, "amount", "Valor"),
		validate.OneOf(body, "type", "Tipo", earningTypes...),
		validate.Required(body, "date", "Data"),
		validate.Date(body, "date", "Data"),
	)
}

// UpdateEarning valida PUT /alt-investments/earnings/{id}.
func UpdateEarning(b *crud.Body) error {
	body := validate.Body(*b)
	return validate.First(
		validate.Positive(body, "amount", "Valor"),
		validate.OneOf(body, "type", "Tipo", earningTypes...),
		validate.Date(body, "date", "Data"),
	)
}
