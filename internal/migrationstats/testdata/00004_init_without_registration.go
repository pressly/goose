package testdata

import "github.com/pressly/goose/v3"

func init() {
	setup()
}

var Migration4 = goose.NewGoMigration(4, &goose.GoFunc{RunTx: upTx}, nil)
