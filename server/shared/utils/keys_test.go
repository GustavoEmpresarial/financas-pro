package utils

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestSnakeToCamel(t *testing.T) {
	cases := []struct{ in, want string }{
		{"payment_method_id", "paymentMethodId"},
		{"name", "name"},
		{"", ""},
		{"_Foo", "_Foo"},
		{"__x", "_X"},
		{"a_b_c", "aBC"},
		{"trailing_", "trailing_"},
		{"alreadyCamel", "alreadyCamel"},
		{"with_Digit1", "with_Digit1"}, // digito apos _ nao converte
	}
	for _, c := range cases {
		if got := SnakeToCamel(c.in); got != c.want {
			t.Errorf("SnakeToCamel(%q)=%q want %q", c.in, got, c.want)
		}
	}
}

func TestCamelToSnake(t *testing.T) {
	cases := []struct{ in, want string }{
		{"paymentMethodId", "payment_method_id"},
		{"name", "name"},
		{"", ""},
		{"HTTP", "_h_t_t_p"},
		{"userID", "user_i_d"},
	}
	for _, c := range cases {
		if got := CamelToSnake(c.in); got != c.want {
			t.Errorf("CamelToSnake(%q)=%q want %q", c.in, got, c.want)
		}
	}
}

func TestConvertKeys(t *testing.T) {
	in := map[string]any{
		"user_id": "u1",
		"meta": map[string]any{
			"created_at": "x",
		},
		"items": []any{
			map[string]any{"account_id": "a1"},
			"solto",
			float64(1),
		},
	}
	got := ConvertKeys(in, SnakeToCamel).(map[string]any)
	if got["userId"] != "u1" {
		t.Fatalf("userId=%#v", got["userId"])
	}
	meta := got["meta"].(map[string]any)
	if meta["createdAt"] != "x" {
		t.Fatalf("createdAt=%#v", meta["createdAt"])
	}
	items := got["items"].([]any)
	first := items[0].(map[string]any)
	if first["accountId"] != "a1" {
		t.Fatalf("accountId=%#v", first["accountId"])
	}
	if items[1] != "solto" || items[2] != float64(1) {
		t.Fatalf("itens escalares: %#v", items)
	}

	if got := ConvertKeys("texto", SnakeToCamel); got != "texto" {
		t.Fatalf("escalar: %#v", got)
	}
}

func TestNormalizeJSON(t *testing.T) {
	cases := []struct {
		name string
		in   []byte
		want string
	}{
		{"vazio", nil, ""},
		{"vazio slice", []byte{}, ""},
		{"objeto", []byte(`{"user_id":"1","ok":true}`), `{"ok":true,"userId":"1"}`},
		{"array", []byte(`[{"account_id":"a"}]`), `[{"accountId":"a"}]`},
		{"invalido", []byte(`{`), `{`},
		{"escalar", []byte(`42`), `42`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := NormalizeJSON(c.in)
			if c.want == "" {
				if len(got) != 0 {
					t.Fatalf("got=%q", got)
				}
				return
			}
			if c.name == "invalido" || c.name == "escalar" {
				if string(got) != c.want {
					t.Fatalf("got=%q want=%q", got, c.want)
				}
				return
			}
			var a, b any
			if err := json.Unmarshal(got, &a); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(c.want), &b); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(a, b) {
				t.Fatalf("got=%s want=%s", got, c.want)
			}
		})
	}
}
