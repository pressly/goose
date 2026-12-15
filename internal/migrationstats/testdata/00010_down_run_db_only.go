package testdata

import "github.com/pressly/goose/v3"

var Migration10 = goose.NewGoMigration(10, nil, &goose.GoFunc{RunDB: downDB})
