package testdata

import "github.com/pressly/goose/v3"

var Migration7 = goose.NewGoMigration(versionFromOtherFile, &goose.GoFunc{RunTx: upTx}, nil)
