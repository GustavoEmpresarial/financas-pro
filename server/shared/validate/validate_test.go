package validate

import (
	"errors"
	"testing"
)

func TestRequired(t *testing.T) {
	cases := []struct {
		name    string
		body    Body
		wantErr bool
		wantVal any
	}{
		{"ausente", Body{}, true, nil},
		{"nil", Body{"name": nil}, true, nil},
		{"string vazia", Body{"name": ""}, true, nil},
		{"so espacos", Body{"name": "  \t  "}, true, nil},
		{"string ok", Body{"name": "  Mercado  "}, false, "Mercado"},
		{"numero ok", Body{"name": float64(1)}, false, float64(1)},
		{"bool ok", Body{"name": true}, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Required(c.body, "name", "Nome")
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v, wantErr=%v", err, c.wantErr)
			}
			if c.wantErr {
				if err == nil || err.Error() != "Nome é obrigatório" {
					t.Fatalf("mensagem: %v", err)
				}
				return
			}
			if c.body["name"] != c.wantVal {
				t.Fatalf("valor=%#v, queria %#v", c.body["name"], c.wantVal)
			}
		})
	}
}

func TestTrim(t *testing.T) {
	b := Body{
		"a": "  x  ",
		"b": "y",
		"c": float64(1),
		"d": nil,
	}
	Trim(b, "a", "b", "c", "d", "ausente")
	if b["a"] != "x" {
		t.Errorf("a=%#v", b["a"])
	}
	if b["b"] != "y" {
		t.Errorf("b=%#v", b["b"])
	}
	if b["c"] != float64(1) {
		t.Errorf("c nao deveria mudar: %#v", b["c"])
	}
	if b["d"] != nil {
		t.Errorf("d=%#v", b["d"])
	}
}

func TestDefault(t *testing.T) {
	cases := []struct {
		name string
		body Body
		want any
	}{
		{"ausente", Body{}, "#64748b"},
		{"nil", Body{"color": nil}, "#64748b"},
		{"presente", Body{"color": "red"}, "red"},
		{"zero", Body{"color": ""}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			Default(c.body, "color", "#64748b")
			if c.body["color"] != c.want {
				t.Fatalf("got %#v, want %#v", c.body["color"], c.want)
			}
		})
	}
}

func TestNumber(t *testing.T) {
	cases := []struct {
		name      string
		body      Body
		want      float64
		present   bool
		wantErr   bool
	}{
		{"ausente", Body{}, 0, false, false},
		{"nil", Body{"amount": nil}, 0, false, false},
		{"float", Body{"amount": 12.5}, 12.5, true, false},
		{"zero", Body{"amount": float64(0)}, 0, true, false},
		{"string", Body{"amount": "10"}, 0, false, true},
		{"int json nao", Body{"amount": 10}, 0, false, true}, // JSON e float64
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, present, err := Number(c.body, "amount", "Valor")
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, c.wantErr)
			}
			if present != c.present || got != c.want {
				t.Fatalf("got=%v present=%v, want %v/%v", got, present, c.want, c.present)
			}
		})
	}
}

func TestPositive(t *testing.T) {
	cases := []struct {
		name    string
		body    Body
		wantErr bool
	}{
		{"ausente", Body{}, false},
		{"nil", Body{"amount": nil}, false},
		{"positivo", Body{"amount": 1.5}, false},
		{"zero", Body{"amount": float64(0)}, true},
		{"negativo", Body{"amount": -1.0}, true},
		{"nao numero", Body{"amount": "x"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Positive(c.body, "amount", "Valor")
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, c.wantErr)
			}
		})
	}
}

func TestNotNegative(t *testing.T) {
	cases := []struct {
		name    string
		body    Body
		wantErr bool
	}{
		{"ausente", Body{}, false},
		{"zero", Body{"amount": float64(0)}, false},
		{"positivo", Body{"amount": 2.0}, false},
		{"negativo", Body{"amount": -0.01}, true},
		{"nao numero", Body{"amount": true}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := NotNegative(c.body, "amount", "Saldo")
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, c.wantErr)
			}
		})
	}
}

func TestIntRange(t *testing.T) {
	cases := []struct {
		name    string
		body    Body
		wantErr bool
	}{
		{"ausente", Body{}, false},
		{"no meio", Body{"n": float64(5)}, false},
		{"min", Body{"n": float64(1)}, false},
		{"max", Body{"n": float64(10)}, false},
		{"abaixo", Body{"n": float64(0)}, true},
		{"acima", Body{"n": float64(11)}, true},
		{"fracao", Body{"n": 5.5}, true},
		{"nao numero", Body{"n": "5"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := IntRange(c.body, "n", "N", 1, 10)
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, c.wantErr)
			}
		})
	}
}

func TestOneOf(t *testing.T) {
	allowed := []string{"expense", "income"}
	cases := []struct {
		name    string
		body    Body
		wantErr bool
	}{
		{"ausente", Body{}, false},
		{"nil", Body{"type": nil}, false},
		{"valido", Body{"type": "expense"}, false},
		{"outro valido", Body{"type": "income"}, false},
		{"invalido", Body{"type": "transfer"}, true},
		{"nao string", Body{"type": float64(1)}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := OneOf(c.body, "type", "Tipo", allowed...)
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, c.wantErr)
			}
		})
	}
}

func TestDate(t *testing.T) {
	cases := []struct {
		name    string
		body    Body
		wantErr bool
	}{
		{"ausente", Body{}, false},
		{"nil", Body{"due": nil}, false},
		{"valida", Body{"due": "2026-01-15"}, false},
		{"bissexto", Body{"due": "2028-02-29"}, false},
		{"inexistente", Body{"due": "2026-02-30"}, true},
		{"formato", Body{"due": "01/01/2026"}, true},
		{"nao string", Body{"due": float64(1)}, true},
		{"vazia", Body{"due": ""}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Date(c.body, "due", "Vencimento")
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, c.wantErr)
			}
		})
	}
}

func TestMonth(t *testing.T) {
	cases := []struct {
		name    string
		body    Body
		wantErr bool
	}{
		{"ausente", Body{}, false},
		{"nil", Body{"month": nil}, false},
		{"valido", Body{"month": "2026-01"}, false},
		{"mes 13", Body{"month": "2026-13"}, true},
		{"data completa", Body{"month": "2026-01-01"}, true},
		{"nao string", Body{"month": 1}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Month(c.body, "month", "Mês")
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, c.wantErr)
			}
		})
	}
}

func TestFirst(t *testing.T) {
	e1 := errors.New("primeiro")
	e2 := errors.New("segundo")
	cases := []struct {
		name string
		errs []error
		want error
	}{
		{"vazio", nil, nil},
		{"todos nil", []error{nil, nil}, nil},
		{"primeiro", []error{e1, e2}, e1},
		{"depois de nil", []error{nil, e2}, e2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := First(c.errs...)
			if !errors.Is(got, c.want) && got != c.want {
				t.Fatalf("got=%v want=%v", got, c.want)
			}
		})
	}
}
