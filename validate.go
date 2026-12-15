package goose

import (
	"fmt"
	"path/filepath"

	"github.com/pressly/goose/v3/internal/sqlparser"
)

// validate checks the migration files in dir without running them, for the validate command. It
// parses each SQL migration in both directions and checks that each Go migration file is
// registered in the binary.
func validate(dir string) error {
	migrations, err := collectMigrationsFS(baseFS, dir, minVersion, maxVersion, registeredGoMigrations)
	if err != nil {
		return err
	}
	for _, m := range migrations {
		if m.Registered {
			// A registered Go migration is built into the binary, so there is no file to check. Its
			// name must end in .go, because up selects the migration type by file extension.
			if filepath.Ext(m.Source) != ".go" {
				return fmt.Errorf("registered go migration %q must have a .go file extension", m.Source)
			}
			continue
		}
		switch filepath.Ext(m.Source) {
		case ".sql":
			if _, err := sqlparser.ParseAllFromFS(baseFS, m.Source, false); err != nil {
				return err
			}
		case ".go":
			return fmt.Errorf("go migration %q must be registered and built into a custom binary (see https://github.com/pressly/goose/tree/master/examples/go-migrations)", m.Source)
		}
	}
	return nil
}
