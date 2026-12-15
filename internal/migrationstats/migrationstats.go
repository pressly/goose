package migrationstats

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/internal/goparser"
)

// FileWalker walks all files for GatherStats.
type FileWalker interface {
	// Walk invokes fn for each file.
	Walk(fn func(filename string, r io.Reader) error) error
}

// Stats contains the stats for a migration file.
type Stats struct {
	// FileName is the name of the file.
	FileName string
	// Version is the version of the migration.
	Version int64
	// Tx is true if the .sql migration file has no +goose NO TRANSACTION annotation, or the .go
	// migration file does not call AddMigrationNoTx or AddMigrationNoTxContext. It is not set if
	// Constructed is true.
	Tx bool
	// UpCount is the number of statements in the Up migration.
	UpCount int
	// DownCount is the number of statements in the Down migration.
	DownCount int
	// Constructed is true for a .go migration file that calls goose.NewGoMigration and does not
	// register a migration in init. goose checks the arguments of this call when the application
	// creates the Provider, so Tx, UpCount and DownCount are not set.
	Constructed bool
}

// GatherStats returns the migration file stats.
func GatherStats(fw FileWalker, debug bool) ([]*Stats, error) {
	var stats []*Stats
	err := fw.Walk(func(filename string, r io.Reader) error {
		version, err := goose.NumericComponent(filename)
		if err != nil {
			return fmt.Errorf("failed to get version from file %q: %w", filename, err)
		}
		var up, down int
		var tx, constructed bool
		switch filepath.Ext(filename) {
		case ".sql":
			m, err := parseSQLFile(r, debug)
			if err != nil {
				return fmt.Errorf("failed to parse file %q: %w", filename, err)
			}
			up, down = m.upCount, m.downCount
			tx = m.useTx
		case ".go":
			m, err := goparser.Parse(r)
			if err != nil {
				return fmt.Errorf("failed to parse file %q: %w", filename, err)
			}
			if m.Constructed {
				constructed = true
				break
			}
			up, down = nilAsNumber(m.UpFuncNil), nilAsNumber(m.DownFuncNil)
			tx = m.UseTx
		}
		stats = append(stats, &Stats{
			FileName:    filename,
			Version:     version,
			Tx:          tx,
			UpCount:     up,
			DownCount:   down,
			Constructed: constructed,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return stats, nil
}

func nilAsNumber(isNil bool) int {
	if isNil {
		return 0
	}
	return 1
}
