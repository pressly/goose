package testdata

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

var Migration6 = goose.NewGoMigration(6,
	&goose.GoFunc{RunTx: func(ctx context.Context, tx *sql.Tx) error { return nil }},
	nil,
)
