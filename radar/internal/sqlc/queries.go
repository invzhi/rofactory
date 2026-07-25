package sqlc

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var FS embed.FS

func NewQueries(db *sql.DB) (*Queries, error) {
	migrations, err := fs.Sub(FS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("cannot load migrations: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectSQLite3, db, migrations)
	if err != nil {
		return nil, fmt.Errorf("cannot create migration provider: %w", err)
	}

	if _, err := provider.Up(context.Background()); err != nil {
		return nil, fmt.Errorf("cannot run database migrations: %w", err)
	}

	return New(db), nil
}
