package testdata

import "github.com/pressly/goose/v3"

const version2 = 2

func NewMigration2() *goose.Migration {
	return goose.NewGoMigration(version2, &goose.GoFunc{RunDB: upDB}, nil)
}
