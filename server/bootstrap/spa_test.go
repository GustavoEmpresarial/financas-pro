package bootstrap

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"financaspro/server/core/config"
	"financaspro/server/core/logger"
)

func TestIsAssetRequest(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"/assets/index.js", true},
		{"/foo.js", true},
		{"/sw.js", true},
		{"/manifest.webmanifest", true},
		{"/transactions", false},
		{"/accounts/", false},
		{"/", false},
	}
	for _, tc := range cases {
		if got := isAssetRequest(tc.path); got != tc.want {
			t.Fatalf("%s: got %v want %v", tc.path, got, tc.want)
		}
	}
}

func TestMountSPA_ServesIndexAndAssets(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>ok</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	assets := filepath.Join(dir, "assets")
	if err := os.MkdirAll(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assets, "app.js"), []byte("console.log(1)"), 0o644); err != nil {
		t.Fatal(err)
	}

	app := &App{
		Config: &config.Config{PublicDir: dir, UploadDir: t.TempDir()},
		Log:    logger.New("error"),
	}
	r := app.Router()

	t.Run("index", func(t *testing.T) {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != 200 {
			t.Fatalf("status %d", rec.Code)
		}
		if got := rec.Header().Get("Cache-Control"); got == "" {
			t.Fatal("index sem Cache-Control")
		}
	})

	t.Run("spa route fallback", func(t *testing.T) {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/transactions", nil))
		if rec.Code != 200 {
			t.Fatalf("status %d", rec.Code)
		}
		if body := rec.Body.String(); body != "<html>ok</html>" {
			t.Fatalf("body=%q", body)
		}
	})

	t.Run("hashed asset", func(t *testing.T) {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
		if rec.Code != 200 {
			t.Fatalf("status %d", rec.Code)
		}
		if got := rec.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
			t.Fatalf("cache=%q", got)
		}
	})

	t.Run("missing asset is real 404", func(t *testing.T) {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/missing.js", nil))
		if rec.Code != 404 {
			t.Fatalf("status %d want 404", rec.Code)
		}
	})
}

func TestMountSPA_MissingPublicDir(t *testing.T) {
	app := &App{
		Config: &config.Config{PublicDir: filepath.Join(t.TempDir(), "nope"), UploadDir: t.TempDir()},
		Log:    logger.New("error"),
	}
	// Nao deve panicar — so loga e serve a API.
	_ = app.Router()
}
