package testdata

import g "github.com/pressly/goose/v3"

var Migration8 = g.NewGoMigration(8, &g.GoFunc{RunTx: upTx}, nil)
