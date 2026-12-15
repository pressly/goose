package testdata

import "github.com/pressly/goose/v3"

var Migration1 = goose.NewGoMigration(1, &goose.GoFunc{RunTx: upTx}, &goose.GoFunc{RunTx: downTx})
