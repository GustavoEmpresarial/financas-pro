package types

import (
	"encoding/json"
	"testing"
)

func TestOptionalUnmarshal(t *testing.T) {
	type body struct {
		Notes Optional[string] `json:"notes"`
	}

	t.Run("ausente", func(t *testing.T) {
		var b body
		if err := json.Unmarshal([]byte(`{}`), &b); err != nil {
			t.Fatal(err)
		}
		if b.Notes.Set {
			t.Fatal("campo ausente nao deveria Set")
		}
		if b.Notes.Ptr() != nil {
			t.Fatal("Ptr deveria ser nil")
		}
	})

	t.Run("null", func(t *testing.T) {
		var b body
		if err := json.Unmarshal([]byte(`{"notes":null}`), &b); err != nil {
			t.Fatal(err)
		}
		if !b.Notes.Set || !b.Notes.Null {
			t.Fatalf("Set=%v Null=%v", b.Notes.Set, b.Notes.Null)
		}
		if b.Notes.Ptr() != nil {
			t.Fatal("Ptr deveria ser nil")
		}
	})

	t.Run("valor", func(t *testing.T) {
		var b body
		if err := json.Unmarshal([]byte(`{"notes":"oi"}`), &b); err != nil {
			t.Fatal(err)
		}
		if !b.Notes.Set || b.Notes.Null || b.Notes.Value != "oi" {
			t.Fatalf("%+v", b.Notes)
		}
		p := b.Notes.Ptr()
		if p == nil || *p != "oi" {
			t.Fatalf("Ptr=%v", p)
		}
	})

	t.Run("json invalido", func(t *testing.T) {
		var o Optional[int]
		if err := o.UnmarshalJSON([]byte(`"x"`)); err == nil {
			t.Fatal("deveria falhar")
		}
	})
}

func TestOptionalMarshal(t *testing.T) {
	cases := []struct {
		name string
		o    Optional[string]
		want string
	}{
		{"nao set", Optional[string]{}, "null"},
		{"null", Optional[string]{Set: true, Null: true}, "null"},
		{"valor", Optional[string]{Set: true, Value: "x"}, `"x"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, err := json.Marshal(c.o)
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != c.want {
				t.Fatalf("got=%s want=%s", b, c.want)
			}
		})
	}
}

func TestOptionalInt(t *testing.T) {
	var o Optional[int]
	if err := o.UnmarshalJSON([]byte(`42`)); err != nil {
		t.Fatal(err)
	}
	if !o.Set || o.Null || o.Value != 42 {
		t.Fatalf("%+v", o)
	}
	b, err := o.MarshalJSON()
	if err != nil || string(b) != "42" {
		t.Fatalf("marshal=%s err=%v", b, err)
	}
}
