package testdata

import "github.com/pressly/goose/v3"

var Migration11 = goose.NewGoMigration(int64(11), &goose.GoFunc{RunTx: upTx}, &goose.GoFunc{RunDB: downDB})
