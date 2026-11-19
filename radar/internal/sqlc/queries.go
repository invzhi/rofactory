package sqlc

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var FS embed.FS

func NewQueries(ctx context.Context, pool *pgxpool.Pool, logger *slog.Logger) (*Queries, error) {
	migrations, err := fs.Sub(FS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("cannot load migrations: %w", err)
	}

	db := stdlib.OpenDBFromPool(pool)
	defer db.Close() // nolint:errcheck

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations,
		goose.WithVerbose(true),
		goose.WithSlog(logger),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot create migration provider: %w", err)
	}

	if _, err := provider.Up(ctx); err != nil {
		return nil, fmt.Errorf("cannot run database migrations: %w", err)
	}

	return New(pool), nil
}
