package sqlc

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var FS embed.FS

func NewQueries(db *sql.DB, logger *slog.Logger) (*Queries, error) {
	migrations, err := fs.Sub(FS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("cannot load migrations: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectSQLite3, db, migrations,
		goose.WithVerbose(true),
		goose.WithSlog(logger),
	)
	if err != nil {
		return nil, fmt.Errorf("cannot create migration provider: %w", err)
	}

	if _, err := provider.Up(context.Background()); err != nil {
		return nil, fmt.Errorf("cannot run database migrations: %w", err)
	}

	return New(db), nil
}
