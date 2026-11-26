package config

import (
	"testing"
)

func TestLoad(t *testing.T) {
	t.Run("exige DATABASE_URL", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "")
		_, err := Load()
		if err == nil {
			t.Fatal("esperava erro sem DATABASE_URL")
		}
	})

	t.Run("defaults", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://localhost/db")
		t.Setenv("JWT_SECRET", "")
		t.Setenv("PORT", "")
		t.Setenv("HOST", "")
		t.Setenv("UPLOAD_DIR", "")
		t.Setenv("PUBLIC_DIR", "")
		t.Setenv("LOG_LEVEL", "")

		c, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if c.DatabaseURL != "postgres://localhost/db" {
			t.Fatalf("DatabaseURL = %q", c.DatabaseURL)
		}
		if !c.UsingDevSecret() {
			t.Fatal("deveria usar dev secret")
		}
		if c.Port != "9101" || c.Host != "0.0.0.0" {
			t.Fatalf("addr parts = %s %s", c.Host, c.Port)
		}
		if c.Addr() != "0.0.0.0:9101" {
			t.Fatalf("Addr = %q", c.Addr())
		}
		if c.UploadDir != "/uploads" || c.PublicDir != "./public" {
			t.Fatalf("dirs = %q %q", c.UploadDir, c.PublicDir)
		}
		if c.LogLevel != "info" {
			t.Fatalf("LogLevel = %q", c.LogLevel)
		}
	})

	t.Run("overrides", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://prod/db")
		t.Setenv("JWT_SECRET", "super-secret")
		t.Setenv("PORT", "8080")
		t.Setenv("HOST", "127.0.0.1")
		t.Setenv("UPLOAD_DIR", "/data/uploads")
		t.Setenv("PUBLIC_DIR", "/var/www")
		t.Setenv("LOG_LEVEL", "DEBUG")

		c, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if c.UsingDevSecret() {
			t.Fatal("nao deveria usar dev secret")
		}
		if c.JWTSecret != "super-secret" {
			t.Fatalf("JWTSecret = %q", c.JWTSecret)
		}
		if c.Addr() != "127.0.0.1:8080" {
			t.Fatalf("Addr = %q", c.Addr())
		}
		if c.LogLevel != "debug" {
			t.Fatalf("LogLevel deveria ser lowercased: %q", c.LogLevel)
		}
		if c.UploadDir != "/data/uploads" || c.PublicDir != "/var/www" {
			t.Fatalf("dirs = %q %q", c.UploadDir, c.PublicDir)
		}
	})
}
