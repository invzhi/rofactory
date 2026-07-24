package sqlc

import (
	"context"
	_ "embed"
	"fmt"
)

//go:embed schema.sql
var ddl string

func NewQueries(db DBTX) (*Queries, error) {
	if _, err := db.ExecContext(context.Background(), ddl); err != nil {
		return nil, fmt.Errorf("cannot run DDL on database: %w", err)
	}

	queries := New(db)
	return queries, nil
}
