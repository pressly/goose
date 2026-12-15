package testdata

import "github.com/pressly/goose/v3"

var Migration4 = goose.NewGoMigration(4,
	&goose.GoFunc{RunDB: upDB, Mode: goose.TransactionDisabled},
	&goose.GoFunc{Mode: goose.TransactionDisabled},
)
