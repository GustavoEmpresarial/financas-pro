package sqlbuilder

import (
	"strings"
	"testing"

	"financaspro/server/shared/utils"
)

func TestColumnsHas(t *testing.T) {
	c := NewColumns("name", "amount")
	if !c.Has("name") || c.Has("notes") {
		t.Fatalf("Has falhou: %#v", c)
	}
	empty := NewColumns()
	if empty.Has("name") {
		t.Fatal("allowlist vazia nao deveria ter colunas")
	}
}

func TestPatchEmptyESet(t *testing.T) {
	p := NewPatch(map[string]any{"hack": 1}, NewColumns("name"), utils.CamelToSnake)
	if !p.Empty() {
		t.Fatal("deveria estar vazio")
	}
	p.Set("user_id", "u1").Set("id", "i1")
	if p.Empty() {
		t.Fatal("Set deveria preencher")
	}
	q, args, err := p.Insert("accounts")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(q, "INSERT INTO accounts") || !strings.Contains(q, "RETURNING id") {
		t.Fatalf("sql=%s", q)
	}
	if len(args) != 2 || args[0] != "u1" || args[1] != "i1" {
		t.Fatalf("args=%v", args)
	}
}

func TestInsertErroQuandoVazio(t *testing.T) {
	p := NewPatch(nil, NewColumns("name"), utils.CamelToSnake)
	if _, _, err := p.Insert("t"); err == nil {
		t.Fatal("insert vazio deveria falhar")
	}
}

func TestInsertComCorpo(t *testing.T) {
	cols := NewColumns("name", "amount")
	p := NewPatch(map[string]any{"name": "X", "amount": 1.5}, cols, utils.CamelToSnake)
	q, args, err := p.Insert("goals")
	if err != nil {
		t.Fatal(err)
	}
	// ordem alfabetica: amount, name
	if !strings.Contains(q, "amount, name") {
		t.Fatalf("sql=%s", q)
	}
	if args[0] != 1.5 || args[1] != "X" {
		t.Fatalf("args=%v", args)
	}
	for _, ph := range []string{"$1", "$2"} {
		if !strings.Contains(q, ph) {
			t.Fatalf("faltou %s em %s", ph, q)
		}
	}
}

func TestNormalizeNaoId(t *testing.T) {
	if got := normalize("notes", "  "); got != "  " {
		t.Fatalf("texto com espaco nao e id: %#v", got)
	}
	if got := normalize("category_id", "abc"); got != "abc" {
		t.Fatalf("id preenchido: %#v", got)
	}
	if got := normalize("category_id", nil); got != nil {
		t.Fatalf("nil: %#v", got)
	}
}
