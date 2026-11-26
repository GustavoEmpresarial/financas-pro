package crud

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"financaspro/server/core/http/middleware"
	apperrors "financaspro/server/shared/errors"
)

func withUser(ctx context.Context, id string) context.Context {
	return middleware.WithUserID(ctx, id)
}

func TestSoftDelete(t *testing.T) {
	cases := []struct {
		name    string
		rows    int64
		err     error
		wantErr error
	}{
		{name: "ok", rows: 1},
		{name: "zero rows", rows: 0, wantErr: apperrors.ErrNotFound},
		{name: "pgx no rows", err: pgx.ErrNoRows, wantErr: apperrors.ErrNotFound},
		{name: "outro erro", err: errors.New("timeout"), wantErr: errors.New("timeout")},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := NewRepo(nil, SQL[item]{
				Table: "things",
				List:  func(context.Context, string) ([]item, error) { return nil, nil },
				Get:   func(context.Context, string, string) (item, error) { return item{}, nil },
				Delete: func(_ context.Context, id, userID string) (int64, error) {
					if id != "x" || userID != "u-1" {
						t.Fatalf("id=%s user=%s", id, userID)
					}
					return c.rows, c.err
				},
			})
			err := repo.SoftDelete(withUser(context.Background(), "u-1"), "x")
			if c.wantErr == nil {
				if err != nil {
					t.Fatalf("err = %v", err)
				}
				return
			}
			if c.name == "outro erro" {
				if err == nil || !errors.Is(err, c.err) {
					t.Fatalf("err = %v, want wrap de %v", err, c.err)
				}
				return
			}
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("err = %v, want %v", err, c.wantErr)
			}
		})
	}
}
