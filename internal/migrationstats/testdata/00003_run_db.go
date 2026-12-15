package testdata

import "github.com/pressly/goose/v3"

var Migration3 = goose.NewGoMigration(3, &goose.GoFunc{RunDB: upDB}, &goose.GoFunc{RunDB: downDB})
