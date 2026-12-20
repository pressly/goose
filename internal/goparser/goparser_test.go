package goparser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	// Import the Go migration files in testdata, so that each one must compile.
	_ "github.com/pressly/goose/v3/internal/goparser/testdata"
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
		{"upParenNilDownInline", upParenNilDownInline, true, false, true},
		{"upAndDownInlineNoTx", upAndDownInlineNoTx, false, false, false},
		{"upAndDownInlineContext", upAndDownInlineContext, false, false, true},
		{"upAndDownInlineNoTxContext", upAndDownInlineNoTxContext, false, false, false},
		{"upInlineDownNamed", upInlineDownNamed, false, false, true},
		// Functions referenced through another package
		{"upAndDownQualified", upAndDownQualified, false, false, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, err := Parse(strings.NewReader(tc.input))
			require.NoError(t, err)
			require.Equal(t, tc.wantTx, g.UseTx)
			require.Equal(t, tc.wantDownNil, g.DownFuncNil)
			require.Equal(t, tc.wantUpNil, g.UpFuncNil)
		})
	}
}

func TestParsingGoMigrationsError(t *testing.T) {
	t.Parallel()
	_, err := Parse(strings.NewReader(emptyInit))
	require.Error(t, err)
	require.Contains(t, err.Error(), "no registered goose functions")

	_, err = Parse(strings.NewReader(wrongName))
	require.Error(t, err)
	require.Contains(t, err.Error(), "AddMigration, AddMigrationNoTx, AddMigrationContext, AddMigrationNoTxContext")

	_, err = Parse(strings.NewReader(wrongArgCount))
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
	files, err := filepath.Glob(filepath.Join("testdata", "0*.go"))
	require.NoError(t, err)
	require.Len(t, files, 6)
	for _, filename := range files {
		t.Run(filepath.Base(filename), func(t *testing.T) {
			f, err := os.Open(filename)
			require.NoError(t, err)
			t.Cleanup(func() { f.Close() })
			g, err := Parse(f)
			require.NoError(t, err)
			require.True(t, g.Constructed)
		})
	}
}

func TestParsingNewGoMigrationArguments(t *testing.T) {
	t.Parallel()
	// validate does not read the arguments of goose.NewGoMigration. goose.NewProvider checks them
	// when the application starts.
	input := "package migrations\n\nimport \"github.com/pressly/goose/v3\"\n\n" +
		"var m = goose.NewGoMigration(-7, &goose.GoFunc{RunTx: up, RunDB: up}, nil, 4)\n"
	g, err := Parse(strings.NewReader(input))
	require.NoError(t, err)
	require.True(t, g.Constructed)
}

func TestParsingSecondInit(t *testing.T) {
	t.Parallel()
	// The registration can be in any init function, not only the first one.
	input := "package migrations\n\nimport \"github.com/pressly/goose/v3\"\n\n" +
		"func init() { setup() }\n\n" +
		"func init() { goose.AddMigrationNoTxContext(up, nil) }\n"
	g, err := Parse(strings.NewReader(input))
	require.NoError(t, err)
	require.False(t, g.Constructed)
	require.False(t, g.UseTx)
	require.False(t, g.UpFuncNil)
	require.True(t, g.DownFuncNil)
}

func TestParsingUnrelatedRegistration(t *testing.T) {
	t.Parallel()
	input := "package migrations\n\nimport g \"github.com/pressly/goose/v3\"\n\n" +
		"func init() { g.AddMigrationContext(up, nil) }\n\n" +
		"func init() { other.AddMigration(\"users\") }\n"
	_, err := Parse(strings.NewReader(input))
	require.NoError(t, err)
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
			// An init function that registers a migration is checked first, also if the file
			// calls goose.NewGoMigration.
			name:    "init_error_and_new_go_migration",
			input:   header + "func init() {\n\tgoose.AddMigrationContext(up, nil)\n\tgoose.AddMigration(up, nil)\n}\n\nvar m = goose.NewGoMigration(1, nil, nil)\n",
			wantErr: "found duplicate registered functions:\nprevious: AddMigrationContext\ncurrent: AddMigration",
		},
		{
			name:    "init_wrong_arg_count_and_new_go_migration",
			input:   header + "func init() { goose.AddMigrationContext(up) }\n\nvar m = goose.NewGoMigration(1, nil, nil)\n",
			wantErr: "registered goose functions have 2 arguments: got 1",
		},
		{
			// Each init function is checked, not only the first one.
			name:    "second_init_error_and_new_go_migration",
			input:   header + "func init() { setup() }\n\nfunc init() {\n\tgoose.AddMigrationContext(up, nil)\n\tgoose.AddMigration(up, nil)\n}\n\nvar m = goose.NewGoMigration(1, nil, nil)\n",
			wantErr: "found duplicate registered functions",
		},
		{
			name:    "duplicate_across_init_functions",
			input:   header + "func init() { goose.AddMigrationContext(up, nil) }\n\nfunc init() { goose.AddMigrationNoTxContext(upNoTx, nil) }\n",
			wantErr: "found duplicate registered functions:\nprevious: AddMigrationContext\ncurrent: AddMigrationNoTxContext",
		},
		{
			// The arguments of the first call are checked before duplicates.
			name:    "wrong_arg_count_and_duplicate",
			input:   header + "func init() {\n\tgoose.AddMigrationContext(up)\n\tgoose.AddMigration(up, nil)\n}\n",
			wantErr: "registered goose functions have 2 arguments: got 1",
		},
		{
			// A method named init is not a package init function.
			name:    "method_named_init",
			input:   header + "type registry struct{}\n\nfunc (registry) init() { goose.AddMigrationContext(up, nil) }\n",
			wantErr: "no goose migration found",
		},
		{
			name:    "init_without_registration_and_no_call",
			input:   header + "func init() { setup() }\n",
			wantErr: "goose register function must be one of: AddMigration",
		},
		{
			name:    "other_package",
			input:   "package migrations\n\nimport \"example.com/other\"\n\nvar m = other.NewGoMigration(1, nil, nil)\n",
			wantErr: "no goose migration found",
		},
		{
			name:    "other_package_with_goose_import",
			input:   header + "var _ = goose.AddMigrationContext\n\nvar m = other.NewGoMigration(1, nil, nil)\n",
			wantErr: "no goose migration found",
		},
		{
			name:    "init_without_body",
			input:   header + "func init()\n",
			wantErr: "no function body",
		},
		{
			name:    "no_migration",
			input:   header + "func helper() {}\n",
			wantErr: "no goose migration found: expected an init function that calls goose.AddMigrationContext, or a call to goose.NewGoMigration",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse(strings.NewReader(tc.input))
			require.Error(t, err)
			require.Contains(t, err.Error(), tc.wantErr)
		})
	}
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
		{"other_package_with_goose_import", "package m\n\nimport (\n\t\"example.com/other\"\n\t\"github.com/pressly/goose/v3\"\n)\n\nvar _ = goose.NewGoMigration\n\nfunc init() { other.AddMigration(nil, nil) }\n", false},
		{"nested_selector", "package m\n\nimport \"github.com/pressly/goose/v3\"\n\nvar _ = goose.NewGoMigration\n\nfunc init() { x.y.AddMigration(nil, nil) }\n", false},
		{"does_not_parse", "package m\n\nfunc init() {", false},
		{"second_init", "package m\n\nimport \"github.com/pressly/goose/v3\"\n\nfunc init() { setup() }\n\nfunc init() { goose.AddMigrationContext(nil, nil) }\n", true},
		{"method_named_init", "package m\n\nimport \"github.com/pressly/goose/v3\"\n\ntype registry struct{}\n\nfunc (registry) init() { goose.AddMigrationContext(nil, nil) }\n", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, RegistersByFilename(strings.NewReader(tc.input)))
		})
	}
}
