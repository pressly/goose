package testdata

import g "github.com/pressly/goose/v3"

var Migration3 = g.NewGoMigration(3, &g.GoFunc{RunTx: upTx}, nil)
