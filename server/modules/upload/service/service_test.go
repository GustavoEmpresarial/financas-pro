package service

import (
	"bytes"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"testing"

	httperrors "financaspro/server/core/http/errors"
)

func TestValidBucket(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"uploads", true},
		{"avatars_1", true},
		{"A-Z_0", true},
		{"", false},
		{"../../etc", false},
		{"has space", false},
		{strings.Repeat("a", 41), false},
		{strings.Repeat("a", 40), true},
	}
	for _, c := range cases {
		if got := validBucket(c.in); got != c.want {
			t.Errorf("validBucket(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestSave(t *testing.T) {
	dir := t.TempDir()
	svc := New(dir)

	makeFile := func(name string, size int) (multipart.File, *multipart.FileHeader) {
		body := bytes.Repeat([]byte("x"), size)
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		part, err := w.CreateFormFile("file", name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(body); err != nil {
			t.Fatal(err)
		}
		w.Close()

		r := multipart.NewReader(&buf, w.Boundary())
		form, err := r.ReadForm(int64(size) + 1024)
		if err != nil {
			t.Fatal(err)
		}
		files := form.File["file"]
		if len(files) == 0 {
			t.Fatal("sem arquivo")
		}
		fh := files[0]
		f, err := fh.Open()
		if err != nil {
			t.Fatal(err)
		}
		return f, fh
	}

	t.Run("png ok com bucket default", func(t *testing.T) {
		f, h := makeFile("foto.PNG", 32)
		defer f.Close()
		url, err := svc.Save(f, h, "")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(url, "/uploads/uploads/") || !strings.HasSuffix(url, ".png") {
			t.Fatalf("url = %q", url)
		}
		rel := strings.TrimPrefix(url, "/uploads/")
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("bucket custom", func(t *testing.T) {
		f, h := makeFile("doc.pdf", 16)
		defer f.Close()
		url, err := svc.Save(f, h, "invoices")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(url, "/uploads/invoices/") {
			t.Fatalf("url = %q", url)
		}
	})

	t.Run("bucket invalido", func(t *testing.T) {
		f, h := makeFile("a.png", 8)
		defer f.Close()
		_, err := svc.Save(f, h, "../etc")
		if err == nil || err.(*httperrors.AppError).Message == "" {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("extensao proibida", func(t *testing.T) {
		f, h := makeFile("x.html", 8)
		defer f.Close()
		_, err := svc.Save(f, h, "uploads")
		if err == nil {
			t.Fatal("esperava erro")
		}
	})

	t.Run("arquivo grande demais", func(t *testing.T) {
		f, h := makeFile("big.png", 64)
		defer f.Close()
		h.Size = MaxFileSize + 1
		_, err := svc.Save(f, h, "uploads")
		if err == nil {
			t.Fatal("esperava erro de tamanho")
		}
	})
}
