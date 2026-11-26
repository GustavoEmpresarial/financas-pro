package http

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestDecode(t *testing.T) {
	type dto struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	cases := []struct {
		name    string
		body    io.Reader
		nilBody bool
		wantErr bool
		want    dto
	}{
		{
			name: "ok",
			body: strings.NewReader(`{"name":"Ana","age":30}`),
			want: dto{Name: "Ana", Age: 30},
		},
		{
			name: "ignora campo extra",
			body: strings.NewReader(`{"name":"Ana","age":30,"hack":1}`),
			want: dto{Name: "Ana", Age: 30},
		},
		{
			name:    "json invalido",
			body:    strings.NewReader(`{`),
			wantErr: true,
		},
		{
			name:    "corpo vazio string",
			body:    strings.NewReader(``),
			wantErr: true,
		},
		{
			name:    "body nil",
			nilBody: true,
			wantErr: true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var r *http.Request
			if c.nilBody {
				r = &http.Request{Body: nil}
			} else {
				r = &http.Request{Body: io.NopCloser(c.body)}
			}
			var got dto
			err := Decode(r, &got)
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, c.wantErr)
			}
			if c.wantErr {
				return
			}
			if got != c.want {
				t.Fatalf("got=%+v want=%+v", got, c.want)
			}
		})
	}
}

func TestDecodeMap(t *testing.T) {
	r := &http.Request{Body: io.NopCloser(bytes.NewBufferString(`{"a":1}`))}
	var m map[string]any
	if err := Decode(r, &m); err != nil {
		t.Fatal(err)
	}
	if m["a"] != float64(1) {
		t.Fatalf("a=%#v", m["a"])
	}
}
