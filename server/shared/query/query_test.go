package query

import (
	"net/http"
	"net/url"
	"testing"
)

func req(rawQuery string) *http.Request {
	return &http.Request{URL: &url.URL{RawQuery: rawQuery}}
}

func TestMonth(t *testing.T) {
	cases := []struct {
		name    string
		query   string
		wantNil bool
		want    string
		wantErr bool
	}{
		{"ausente", "", true, "", false},
		{"vazio", "month=", true, "", false},
		{"valido", "month=2026-03", false, "2026-03", false},
		{"invalido", "month=lixo", false, "", true},
		{"mes 13", "month=2026-13", false, "", true},
		{"data completa", "month=2026-03-01", false, "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Month(req(c.query), "month")
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, c.wantErr)
			}
			if c.wantErr {
				return
			}
			if c.wantNil {
				if got != nil {
					t.Fatalf("esperava nil, veio %v", *got)
				}
				return
			}
			if got == nil || *got != c.want {
				t.Fatalf("got=%v want=%q", got, c.want)
			}
		})
	}
}

func TestString(t *testing.T) {
	cases := []struct {
		name    string
		query   string
		wantNil bool
		want    string
	}{
		{"ausente", "", true, ""},
		{"vazio", "q=", true, ""},
		{"valor", "q=abc", false, "abc"},
		{"outro param", "x=1", true, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := String(req(c.query), "q")
			if c.wantNil {
				if got != nil {
					t.Fatalf("esperava nil, veio %v", *got)
				}
				return
			}
			if got == nil || *got != c.want {
				t.Fatalf("got=%v want=%q", got, c.want)
			}
		})
	}
}
