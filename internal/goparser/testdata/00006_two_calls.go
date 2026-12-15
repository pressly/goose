package testdata

import "github.com/pressly/goose/v3"

func NewMigration6() *goose.Migration {
	if postgres {
		return goose.NewGoMigration(6, &goose.GoFunc{RunTx: upTx}, nil)
	}
	return goose.NewGoMigration(6, &goose.GoFunc{RunDB: upDB}, nil)
}
