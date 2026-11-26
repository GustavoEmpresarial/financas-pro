package service

import (
	"errors"
	"math"
	"testing"

	"github.com/jackc/pgx/v5"

	apperrors "financaspro/server/shared/errors"
)

func TestSplitInstallmentAmounts(t *testing.T) {
	cases := []struct {
		name           string
		total          float64
		parcels        int
		wantEach       float64
		wantLast       float64
		wantSumEquals  bool
	}{
		{name: "divisao exata", total: 100, parcels: 4, wantEach: 25, wantLast: 25, wantSumEquals: true},
		{name: "centavos no resto", total: 100, parcels: 3, wantEach: 33.33, wantLast: 33.34, wantSumEquals: true},
		{name: "valor tipico", total: 199.99, parcels: 3, wantEach: 66.66, wantLast: 66.67, wantSumEquals: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			each, last := splitInstallmentAmounts(c.total, c.parcels)
			if each != c.wantEach || last != c.wantLast {
				t.Fatalf("each=%v last=%v, want %v %v", each, last, c.wantEach, c.wantLast)
			}
			sum := each*float64(c.parcels-1) + last
			if c.wantSumEquals && math.Abs(sum-c.total) > 0.001 {
				t.Fatalf("soma %v != total %v", sum, c.total)
			}
		})
	}
}

func TestStripInstallmentSuffix(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Aluguel", "Aluguel"},
		{"Aluguel (2/12)", "Aluguel"},
		{"Netflix (1/1)", "Netflix"},
		{"Conta (10/12) extra", "Conta (10/12) extra"},
	}
	for _, c := range cases {
		if got := stripInstallmentSuffix(c.in); got != c.want {
			t.Errorf("strip(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNotFound(t *testing.T) {
	if !errors.Is(notFound(pgx.ErrNoRows), apperrors.ErrNotFound) {
		t.Fatal("pgx")
	}
	other := errors.New("x")
	if notFound(other) != other {
		t.Fatal("other")
	}
}
