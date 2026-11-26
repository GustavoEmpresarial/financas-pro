package service

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"financaspro/server/core/database/gen"
	coreDiagnostics "financaspro/server/core/diagnostics"
	"financaspro/server/modules/diagnostics/types"
)

type nopWriter struct{}

func (nopWriter) Write(p []byte) (int, error) { return len(p), nil }

func silentLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(nopWriter{}, nil))
}

type fakeStore struct {
	mu      sync.Mutex
	creates []gen.CreateErrorReportParams
	list    []gen.ErrorReport
	listErr error
	createErr error
	lastLimit int32
	lastSource *string
}

func (f *fakeStore) Create(_ context.Context, arg gen.CreateErrorReportParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.createErr != nil {
		return f.createErr
	}
	f.creates = append(f.creates, arg)
	return nil
}

func (f *fakeStore) List(_ context.Context, source *string, limit int32) ([]gen.ErrorReport, error) {
	f.lastSource = source
	f.lastLimit = limit
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.list, nil
}

func TestClampListLimit(t *testing.T) {
	cases := []struct {
		in, want int32
	}{
		{0, defaultListLimit},
		{-1, defaultListLimit},
		{10, 10},
		{maxListLimit, maxListLimit},
		{maxListLimit + 1, maxListLimit},
		{999999, maxListLimit},
	}
	for _, c := range cases {
		if got := clampListLimit(c.in); got != c.want {
			t.Errorf("clampListLimit(%d) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestNonEmpty(t *testing.T) {
	if got := nonEmpty("", "error"); got != "error" {
		t.Fatalf("%q", got)
	}
	if got := nonEmpty("fatal", "error"); got != "fatal" {
		t.Fatalf("%q", got)
	}
}

func TestListClamps(t *testing.T) {
	store := &fakeStore{list: []gen.ErrorReport{{ID: "1"}}}
	svc := NewWithStore(store, silentLogger())
	src := "server"
	got, err := svc.List(context.Background(), &src, 9999)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || store.lastLimit != maxListLimit {
		t.Fatalf("got=%v limit=%d", got, store.lastLimit)
	}
}

func TestReportClient(t *testing.T) {
	store := &fakeStore{}
	svc := NewWithStore(store, silentLogger())

	t.Run("valido", func(t *testing.T) {
		err := svc.ReportClient(context.Background(), "u1", types.ClientReportRequest{
			Level:   "error",
			Message: "boom",
			Stack:   "at x",
			Path:    "/home",
			Context: map[string]any{"ua": "test"},
		})
		if err != nil {
			t.Fatal(err)
		}
		store.mu.Lock()
		defer store.mu.Unlock()
		if len(store.creates) != 1 {
			t.Fatalf("creates = %d", len(store.creates))
		}
		c := store.creates[0]
		if c.Source != "client" || c.UserID == nil || *c.UserID != "u1" {
			t.Fatalf("%#v", c)
		}
	})

	t.Run("sem user", func(t *testing.T) {
		store.creates = nil
		err := svc.ReportClient(context.Background(), "", types.ClientReportRequest{Message: "x"})
		if err != nil {
			t.Fatal(err)
		}
		if store.creates[0].UserID != nil {
			t.Fatal("UserID deveria ser nil")
		}
	})

	t.Run("mensagem vazia", func(t *testing.T) {
		err := svc.ReportClient(context.Background(), "", types.ClientReportRequest{Message: "  "})
		if err == nil {
			t.Fatal("esperava validacao")
		}
	})
}

func TestReportAsync(t *testing.T) {
	store := &fakeStore{}
	svc := NewWithStore(store, silentLogger())
	svc.Register()
	t.Cleanup(func() { coreDiagnostics.Reset() })

	svc.Report(context.Background(), coreDiagnostics.Report{
		Source:  "server",
		Message: "panic: x",
		Stack:   "goroutine",
		Method:  "GET",
		Path:    "/api",
		Context: map[string]any{"k": "v"},
	})

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		store.mu.Lock()
		n := len(store.creates)
		store.mu.Unlock()
		if n >= 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if len(store.creates) != 1 {
		t.Fatalf("creates = %d", len(store.creates))
	}
	c := store.creates[0]
	if c.Level != "error" || c.Stack == nil || c.Method == nil {
		t.Fatalf("%#v", c)
	}
}

func TestReportCreateFalha(t *testing.T) {
	store := &fakeStore{createErr: errors.New("db")}
	svc := NewWithStore(store, silentLogger())
	svc.Report(context.Background(), coreDiagnostics.Report{Message: "x"})
	time.Sleep(50 * time.Millisecond) // so nao panica; erro vai pro log
}
