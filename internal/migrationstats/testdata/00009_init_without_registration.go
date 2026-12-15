package testdata

import "github.com/pressly/goose/v3"

func init() {
	setup()
}

var Migration9 = goose.NewGoMigration(9, &goose.GoFunc{RunTx: upTx}, nil)
