package testdata

import "github.com/pressly/goose/v3"

// The version comes from the call, not from the filename.
var Migration50 = goose.NewGoMigration(50, nil, nil)
