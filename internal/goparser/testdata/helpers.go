package testdata

import (
	"context"
	"database/sql"
)

func upTx(context.Context, *sql.Tx) error   { return nil }
func downTx(context.Context, *sql.Tx) error { return nil }
func upDB(context.Context, *sql.DB) error   { return nil }

func setup() {}

// postgres is a setting of the application.
var postgres = true
