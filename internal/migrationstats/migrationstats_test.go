package migrationstats

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	// Import the Go migration files in testdata, so that each one must compile.
	_ "github.com/pressly/goose/v3/internal/migrationstats/testdata"
)

func TestParsingGoMigrations(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name                   string
		input                  string
		wantUpNil, wantDownNil bool
		wantTx                 bool
	}{
		// AddMigration
		{"upAndDown", upAndDown, false, false, true},
		{"downOnly", downOnly, true, false, true},
		{"upOnly", upOnly, false, true, true},
		{"upAndDownNil", upAndDownNil, true, true, true},
		// AddMigrationNoTx
		{"upAndDownNoTx", upAndDownNoTx, false, false, false},
		{"downOnlyNoTx", downOnlyNoTx, true, false, false},
		{"upOnlyNoTx", upOnlyNoTx, false, true, false},
		{"upAndDownNilNoTx", upAndDownNilNoTx, true, true, false},
		// Inlined function literals, see https://github.com/pressly/goose/issues/519
		{"upAndDownInline", upAndDownInline, false, false, true},
		{"upInlineDownNil", upInlineDownNil, false, true, true},
		{"upNilDownInline", upNilDownInline, true, false, true},
		{"upAndDownInlineNoTx", upAndDownInlineNoTx, false, false, false},
		{"upAndDownInlineContext", upAndDownInlineContext, false, false, true},
		{"upAndDownInlineNoTxContext", upAndDownInlineNoTxContext, false, false, false},
		{"upInlineDownNamed", upInlineDownNamed, false, false, true},
		// Functions referenced through another package
		{"upAndDownQualified", upAndDownQualified, false, false, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, err := parseGoFile(strings.NewReader(tc.input))
			require.NoError(t, err)
			require.NotNil(t, g.useTx)
			require.Equal(t, tc.wantTx, *g.useTx)
			require.Equal(t, tc.wantDownNil, g.downFuncNil)
			require.Equal(t, tc.wantUpNil, g.upFuncNil)
		})
	}
}

func TestGoMigrationStatsInline(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name             string
		input            string
		wantUp, wantDown int
		wantTx           bool
	}{
		{"upAndDownInline", upAndDownInline, 1, 1, true},
		{"upInlineDownNil", upInlineDownNil, 1, 0, true},
		{"upNilDownInline", upNilDownInline, 0, 1, true},
		{"upParenNilDownInline", upParenNilDownInline, 0, 1, true},
		{"upAndDownInlineNoTx", upAndDownInlineNoTx, 1, 1, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			filename := filepath.Join(dir, "001_"+tc.name+".go")
			require.NoError(t, os.WriteFile(filename, []byte(tc.input), 0o644))
			stats, err := GatherStats(NewFileWalker(filename), false)
			require.NoError(t, err)
			require.Len(t, stats, 1)
			checkGoStats(t, stats[0], filepath.Base(filename), 1, tc.wantUp, tc.wantDown, tc.wantTx)
		})
	}
}

func TestGoMigrationStats(t *testing.T) {
	t.Parallel()

	base := "../../tests/gomigrations/success/testdata"
	all, err := os.ReadDir(base)
	require.NoError(t, err)
	require.Len(t, all, 16)
	files := make([]string, 0, len(all))
	for _, f := range all {
		files = append(files, filepath.Join(base, f.Name()))
	}
	stats, err := GatherStats(NewFileWalker(files...), false)
	require.NoError(t, err)
	require.Len(t, stats, 16)
	checkGoStats(t, stats[0], "001_up_down.go", 1, 1, 1, true)
	checkGoStats(t, stats[1], "002_up_only.go", 2, 1, 0, true)
	checkGoStats(t, stats[2], "003_down_only.go", 3, 0, 1, true)
	checkGoStats(t, stats[3], "004_empty.go", 4, 0, 0, true)
	checkGoStats(t, stats[4], "005_up_down_no_tx.go", 5, 1, 1, false)
	checkGoStats(t, stats[5], "006_up_only_no_tx.go", 6, 1, 0, false)
	checkGoStats(t, stats[6], "007_down_only_no_tx.go", 7, 0, 1, false)
	checkGoStats(t, stats[7], "008_empty_no_tx.go", 8, 0, 0, false)
	checkGoStats(t, stats[8], "009_up_down_ctx.go", 9, 1, 1, true)
	checkGoStats(t, stats[9], "010_up_only_ctx.go", 10, 1, 0, true)
	checkGoStats(t, stats[10], "011_down_only_ctx.go", 11, 0, 1, true)
	checkGoStats(t, stats[11], "012_empty_ctx.go", 12, 0, 0, true)
	checkGoStats(t, stats[12], "013_up_down_no_tx_ctx.go", 13, 1, 1, false)
	checkGoStats(t, stats[13], "014_up_only_no_tx_ctx.go", 14, 1, 0, false)
	checkGoStats(t, stats[14], "015_down_only_no_tx_ctx.go", 15, 0, 1, false)
	checkGoStats(t, stats[15], "016_empty_no_tx_ctx.go", 16, 0, 0, false)
}

func checkGoStats(t *testing.T, stats *Stats, filename string, version int64, upCount, downCount int, tx bool) {
	t.Helper()
	require.Equal(t, filepath.Base(stats.FileName), filename)
	require.Equal(t, stats.Version, version)
	require.Equal(t, stats.UpCount, upCount)
	require.Equal(t, stats.DownCount, downCount)
	require.Equal(t, stats.Tx, tx)
}

func TestParsingGoMigrationsError(t *testing.T) {
	t.Parallel()
	_, err := parseGoFile(strings.NewReader(emptyInit))
	require.Error(t, err)
	require.Contains(t, err.Error(), "no registered goose functions")

	_, err = parseGoFile(strings.NewReader(wrongName))
	require.Error(t, err)
	require.Contains(t, err.Error(), "AddMigration, AddMigrationNoTx, AddMigrationContext, AddMigrationNoTxContext")

	_, err = parseGoFile(strings.NewReader(wrongArgCount))
	require.Error(t, err)
	require.Contains(t, err.Error(), "registered goose functions have 2 arguments: got 1")
}

var (
	upAndDown = `package foo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigration(up001, down001)
}

func up001(tx *sql.Tx) error { return nil }

func down001(tx *sql.Tx) error { return nil }`

	downOnly = `package testgo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigration(nil, down002)
}

func down002(tx *sql.Tx) error { return nil }`

	upOnly = `package testgo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigration(up003, nil)
}

func up003(tx *sql.Tx) error { return nil }`

	upAndDownNil = `package testgo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigration(nil, nil)
}`
)
var (
	upAndDownNoTx = `package foo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationNoTx(up001, down001)
}

func up001(db *sql.DB) error { return nil }

func down001(db *sql.DB) error { return nil }`

	downOnlyNoTx = `package testgo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationNoTx(nil, down002)
}

func down002(db *sql.DB) error { return nil }`

	upOnlyNoTx = `package testgo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationNoTx(up003, nil)
}

func up003(db *sql.DB) error { return nil }`

	upAndDownNilNoTx = `package testgo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationNoTx(nil, nil)
}`
)

var (
	emptyInit = `package testgo

func init() {}`

	wrongName = `package testgo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationWrongName(nil, nil)
}`

	wrongArgCount = `package testgo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigration(nil)
}`
)

var (
	upAndDownInline = `package testgo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigration(func(tx *sql.Tx) error { return nil }, func(tx *sql.Tx) error { return nil })
}`

	upInlineDownNil = `package testgo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigration(func(tx *sql.Tx) error { return nil }, nil)
}`

	upNilDownInline = `package testgo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigration(nil, func(tx *sql.Tx) error { return nil })
}`

	upParenNilDownInline = `package testgo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigration((nil), func(tx *sql.Tx) error { return nil })
}`

	upAndDownInlineNoTx = `package testgo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationNoTx(func(db *sql.DB) error { return nil }, func(db *sql.DB) error { return nil })
}`

	upAndDownInlineContext = `package testgo

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(
		func(ctx context.Context, tx *sql.Tx) error { return nil },
		func(ctx context.Context, tx *sql.Tx) error { return nil },
	)
}`

	upAndDownInlineNoTxContext = `package testgo

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationNoTxContext(
		func(ctx context.Context, db *sql.DB) error { return nil },
		func(ctx context.Context, db *sql.DB) error { return nil },
	)
}`

	upInlineDownNamed = `package testgo

import (
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigration(func(tx *sql.Tx) error { return nil }, down004)
}

func down004(tx *sql.Tx) error { return nil }`

	upAndDownQualified = `package testgo

import (
	"github.com/pressly/goose/v3"

	"example.com/migrations"
)

func init() {
	goose.AddMigration(migrations.Up005, migrations.Down005)
}`
)

func TestParsingNewGoMigration(t *testing.T) {
	t.Parallel()
	// The files are in the testdata package, which the test imports, so each file compiles.
	tests := []struct {
		filename               string
		wantUpNil, wantDownNil bool
		wantTx                 bool
		wantVersion            int64 // 0 means the version is not known in the file
	}{
		{"00001_package_var.go", false, false, true, 1},
		{"00002_inside_function.go", false, true, true, 2},
		{"00003_run_db.go", false, false, false, 3},
		{"00004_explicit_mode.go", false, true, false, 4},
		{"00005_no_functions.go", true, true, true, 5},
		{"00006_inline_function.go", false, true, true, 6},
		{"00007_version_from_other_file.go", false, true, true, 0},
		{"00008_aliased_import.go", false, true, true, 8},
		{"00009_init_without_registration.go", false, true, true, 9},
		// Txn reports the up function. The up function is nil, so goose uses a transaction.
		{"00010_down_run_db_only.go", true, false, true, 10},
		{"00011_int64_version.go", false, false, true, 11},
	}
	for _, tc := range tests {
		t.Run(tc.filename, func(t *testing.T) {
			f, err := os.Open(filepath.Join("testdata", tc.filename))
			require.NoError(t, err)
			t.Cleanup(func() { f.Close() })
			g, err := parseGoFile(f)
			require.NoError(t, err)
			require.NotNil(t, g.useTx)
			require.Equal(t, tc.wantTx, *g.useTx)
			require.Equal(t, tc.wantUpNil, g.upFuncNil)
			require.Equal(t, tc.wantDownNil, g.downFuncNil)
			if tc.wantVersion == 0 {
				require.Nil(t, g.version)
			} else {
				require.NotNil(t, g.version)
				require.Equal(t, tc.wantVersion, *g.version)
			}
		})
	}
}

func TestNewGoMigrationStatsDir(t *testing.T) {
	t.Parallel()
	// The helper files in testdata, such as helpers.go, do not have a version, so the test gives
	// only the migration files.
	all, err := filepath.Glob(filepath.Join("testdata", "0*.go"))
	require.NoError(t, err)
	require.Len(t, all, 11)
	stats, err := GatherStats(NewFileWalker(all...), false)
	require.NoError(t, err)
	require.Len(t, stats, 11)
	checkGoStats(t, stats[0], "00001_package_var.go", 1, 1, 1, true)
	checkGoStats(t, stats[2], "00003_run_db.go", 3, 1, 1, false)
	checkGoStats(t, stats[9], "00010_down_run_db_only.go", 10, 0, 1, true)
}

func TestParsingNewGoMigrationError(t *testing.T) {
	t.Parallel()
	const header = "package migrations\n\nimport \"github.com/pressly/goose/v3\"\n\n"
	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:    "two_calls",
			input:   header + "var a = goose.NewGoMigration(1, nil, nil)\nvar b = goose.NewGoMigration(2, nil, nil)\n",
			wantErr: "found 2 calls to goose.NewGoMigration: expected 1 for each file",
		},
		{
			name:    "run_tx_and_run_db",
			input:   header + "var m = goose.NewGoMigration(1, &goose.GoFunc{RunTx: up, RunDB: up}, nil)\n",
			wantErr: "goose.NewGoMigration up function: must specify exactly one of RunTx or RunDB",
		},
		{
			name:    "run_tx_with_disabled_mode",
			input:   header + "var m = goose.NewGoMigration(1, &goose.GoFunc{RunTx: up, Mode: goose.TransactionDisabled}, nil)\n",
			wantErr: "transaction mode must be enabled or unspecified when RunTx is set",
		},
		{
			name:    "function_in_a_variable",
			input:   header + "var upFunc = &goose.GoFunc{RunTx: up}\n\nvar m = goose.NewGoMigration(1, upFunc, nil)\n",
			wantErr: "goose.NewGoMigration up function: expected nil or &goose.GoFunc{...}",
		},
		{
			name:    "other_package",
			input:   "package migrations\n\nimport \"example.com/other\"\n\nvar m = other.NewGoMigration(1, nil, nil)\n",
			wantErr: "no goose migration found",
		},
		{
			name:    "down_function_error",
			input:   header + "var m = goose.NewGoMigration(1, nil, &goose.GoFunc{RunDB: down, Mode: goose.TransactionEnabled})\n",
			wantErr: "goose.NewGoMigration down function: transaction mode must be disabled or unspecified when RunDB is set",
		},
		{
			name:    "unkeyed_fields",
			input:   header + "var m = goose.NewGoMigration(1, &goose.GoFunc{up, nil, 0}, nil)\n",
			wantErr: "goose.GoFunc fields must use names, such as RunTx: up",
		},
		{
			name:    "unknown_field",
			input:   header + "var m = goose.NewGoMigration(1, &goose.GoFunc{Run: up}, nil)\n",
			wantErr: `unknown goose.GoFunc field "Run"`,
		},
		{
			name:    "mode_from_variable",
			input:   header + "var m = goose.NewGoMigration(1, &goose.GoFunc{RunTx: up, Mode: mode}, nil)\n",
			wantErr: "mode must be goose.TransactionEnabled or goose.TransactionDisabled",
		},
		{
			// An init function that registers a migration is checked first, also if the file
			// calls goose.NewGoMigration.
			name:    "init_error_and_new_go_migration",
			input:   header + "func init() {\n\tgoose.AddMigrationContext(up, nil)\n\tgoose.AddMigration(up, nil)\n}\n\nvar m = goose.NewGoMigration(1, nil, nil)\n",
			wantErr: "found duplicate registered functions",
		},
		{
			name:    "init_wrong_arg_count_and_new_go_migration",
			input:   header + "func init() { goose.AddMigrationContext(up) }\n\nvar m = goose.NewGoMigration(1, nil, nil)\n",
			wantErr: "registered goose functions have 2 arguments: got 1",
		},
		{
			name:    "init_without_registration_and_no_call",
			input:   header + "func init() { setup() }\n",
			wantErr: "goose register function must be one of: AddMigration",
		},
		{
			name:    "no_migration",
			input:   header + "func helper() {}\n",
			wantErr: "no goose migration found: expected an init function that calls goose.AddMigrationContext, or a call to goose.NewGoMigration",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseGoFile(strings.NewReader(tc.input))
			require.Error(t, err)
			require.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func TestNewGoMigrationStats(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(name, content string) string {
		filename := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(filename, []byte(content), 0o644))
		return filename
	}
	header := "package migrations\n\nimport \"github.com/pressly/goose/v3\"\n\n"
	ok := write("00036_external_job_id.go", header+"var m = goose.NewGoMigration(36, &goose.GoFunc{RunTx: up}, &goose.GoFunc{RunTx: down})\n")
	stats, err := GatherStats(NewFileWalker(ok), false)
	require.NoError(t, err)
	require.Len(t, stats, 1)
	checkGoStats(t, stats[0], "00036_external_job_id.go", 36, 1, 1, true)

	// The version in goose.NewGoMigration must match the filename.
	mismatch := write("00037_mismatch.go", header+"var m = goose.NewGoMigration(38, nil, nil)\n")
	_, err = GatherStats(NewFileWalker(mismatch), false)
	require.ErrorContains(t, err, "goose.NewGoMigration has version 38, but the filename has version 37")

	// The same for a constant in the file.
	mismatchConst := write("00039_mismatch_const.go", header+"const version = 40\n\nvar m = goose.NewGoMigration(version, nil, nil)\n")
	_, err = GatherStats(NewFileWalker(mismatchConst), false)
	require.ErrorContains(t, err, "goose.NewGoMigration has version 40, but the filename has version 39")

	// The same for an int64 conversion.
	mismatchInt64 := write("00042_mismatch_int64.go", header+"var m = goose.NewGoMigration(int64(43), nil, nil)\n")
	_, err = GatherStats(NewFileWalker(mismatchInt64), false)
	require.ErrorContains(t, err, "goose.NewGoMigration has version 43, but the filename has version 42")

	// A negative version is never valid.
	negative := write("00041_negative.go", header+"var m = goose.NewGoMigration(-41, nil, nil)\n")
	_, err = GatherStats(NewFileWalker(negative), false)
	require.ErrorContains(t, err, "goose.NewGoMigration has version -41, but the filename has version 41")
}

func TestRegistersByFilename(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"add_migration_context", "package m\n\nimport \"github.com/pressly/goose/v3\"\n\nfunc init() { goose.AddMigrationContext(nil, nil) }\n", true},
		{"add_migration_no_tx", "package m\n\nimport \"github.com/pressly/goose/v3\"\n\nfunc init() { goose.AddMigrationNoTx(nil, nil) }\n", true},
		{"add_migration_no_tx_context", "package m\n\nimport \"github.com/pressly/goose/v3\"\n\nfunc init() { goose.AddMigrationNoTxContext(nil, nil) }\n", true},
		{"aliased_import", "package m\n\nimport g \"github.com/pressly/goose/v3\"\n\nfunc init() { g.AddMigration(nil, nil) }\n", true},
		{"helper", "package m\n\nfunc helper() {}\n", false},
		{"named_registration", "package m\n\nimport \"github.com/pressly/goose/v3\"\n\nfunc init() { goose.AddNamedMigrationContext(\"00001_a.go\", nil, nil) }\n", false},
		{"new_go_migration", "package m\n\nimport \"github.com/pressly/goose/v3\"\n\nvar m = goose.NewGoMigration(1, nil, nil)\n", false},
		{"other_package", "package m\n\nimport \"example.com/other\"\n\nfunc init() { other.AddMigration(nil, nil) }\n", false},
		{"does_not_parse", "package m\n\nfunc init() {", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, RegistersByFilename(strings.NewReader(tc.input)))
		})
	}
}
