package database_test

import (
	"context"
	"testing"
	"time"

	"financaspro/server/core/database"
)

func TestConnect_InvalidDSN(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_, err := database.Connect(ctx, "://not-a-dsn")
	if err == nil {
		t.Fatal("esperava erro para DSN invalida")
	}
}

func TestConnect_Unreachable(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Porta fechada: ParseConfig ok, Ping falha.
	_, err := database.Connect(ctx, "postgres://t:t@127.0.0.1:1/t?sslmode=disable")
	if err == nil {
		t.Fatal("esperava erro para banco inacessivel")
	}
}
