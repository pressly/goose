package goose_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

const (
	// gooseTestBinaryVersion is utilized in conjunction with a linker variable to set the version
	// of a binary created solely for testing purposes. It is used to test the --version flag.
	gooseTestBinaryVersion = "v0.0.0"
)

func TestFullBinary(t *testing.T) {
	t.Parallel()
	cli := buildGooseCLI(t, false)
	out, err := cli.run("--version")
	require.NoError(t, err)
	require.Equal(t, "goose version: "+gooseTestBinaryVersion+"\n", out)
}

func TestLiteBinary(t *testing.T) {
	t.Parallel()
	cli := buildGooseCLI(t, true)

	t.Run("binary_version", func(t *testing.T) {
		t.Parallel()
		out, err := cli.run("--version")
		require.NoError(t, err)
		require.Equal(t, "goose version: "+gooseTestBinaryVersion+"\n", out)
	})
	t.Run("offline_help", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		run := func(args ...string) (string, error) {
			// A missing explicit env file would fail a database command.
			cmd := exec.Command(cli.binaryPath, append([]string{"-env", "missing.env"}, args...)...)
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			return string(out), err
		}
		for _, tc := range []struct {
			args []string
			want string
		}{
			{[]string{"help"}, "skill [install]"},
			{[]string{"docs"}, "reference/annotations"},
			{[]string{"docs", "reference/annotations"}, "-- +goose StatementBegin"},
			{[]string{"docs", "search", "CoNcUrReNtLy"}, "databases/postgres"},
			{[]string{"docs", "-all"}, "# SQL file annotations"},
		} {
			out, err := run(tc.args...)
			require.NoError(t, err, out)
			require.Contains(t, out, tc.want)
		}
		for _, args := range [][]string{
			{"docs", "../goose-migrations/SKILL"},
			{"docs", "search"},
			{"docs", "search", "no-such-match"},
			{"docs", "-all", "index"},
			{"skill", "install", "extra"},
			{"-all", "up"},
		} {
			out, err := run(args...)
			require.Error(t, err, args)
			require.NotContains(t, out, "missing.env")
		}

		skill, err := run("skill")
		require.NoError(t, err)
		require.Contains(t, skill, "name: goose-migrations")
		path := filepath.Join(dir, ".agents", "skills", "goose-migrations", "SKILL.md")
		require.NoFileExists(t, path)
		out, err := run("skill", "install")
		require.NoError(t, err, out)
		body, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, skill, string(body))

		require.NoError(t, os.WriteFile(path, []byte("local changes"), 0644))
		_, err = run("skill", "install")
		require.Error(t, err)
		body, err = os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, "local changes", string(body))
	})
	t.Run("default_binary", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		total := countSQLFiles(t, "testdata/migrations")
		commands := []struct {
			cmd string
			out string
		}{
			{"up", "goose: successfully migrated database to version: " + strconv.Itoa(total)},
			{"version", "goose: version " + strconv.Itoa(total)},
			{"down", "OK"},
			{"version", "goose: version " + strconv.Itoa(total-1)},
			{"status", ""},
			{"reset", "OK"},
			{"version", "goose: version 0"},
		}
		for _, c := range commands {
			out, err := cli.run("-dir=testdata/migrations", "sqlite3", filepath.Join(dir, "sql.db"), c.cmd)
			require.NoError(t, err)
			require.Contains(t, out, c.out)
		}
	})
	t.Run("gh_issue_532", func(t *testing.T) {
		// https://github.com/pressly/goose/issues/532
		t.Parallel()
		dir := t.TempDir()
		total := countSQLFiles(t, "testdata/migrations")
		_, err := cli.run("-dir=testdata/migrations", "sqlite3", filepath.Join(dir, "sql.db"), "up")
		require.NoError(t, err)
		out, err := cli.run("-dir=testdata/migrations", "sqlite3", filepath.Join(dir, "sql.db"), "up")
		require.NoError(t, err)
		require.Contains(t, out, "goose: no migrations to run. current version: "+strconv.Itoa(total))
		out, err = cli.run("-dir=testdata/migrations", "sqlite3", filepath.Join(dir, "sql.db"), "version")
		require.NoError(t, err)
		require.Contains(t, out, "goose: version "+strconv.Itoa(total))
	})
	t.Run("gh_issue_293", func(t *testing.T) {
		// https://github.com/pressly/goose/issues/293
		t.Parallel()
		dir := t.TempDir()
		total := countSQLFiles(t, "testdata/migrations")
		commands := []struct {
			cmd string
			out string
		}{
			{"up", "goose: successfully migrated database to version: " + strconv.Itoa(total)},
			{"version", "goose: version " + strconv.Itoa(total)},
			{"down", "OK"},
			{"down", "OK"},
			{"version", "goose: version " + strconv.Itoa(total-2)},
			{"up", "goose: successfully migrated database to version: " + strconv.Itoa(total)},
			{"status", ""},
		}
		for _, c := range commands {
			out, err := cli.run("-dir=testdata/migrations", "sqlite3", filepath.Join(dir, "sql.db"), c.cmd)
			require.NoError(t, err)
			require.Contains(t, out, c.out)
		}
	})
	t.Run("gh_issue_336", func(t *testing.T) {
		// https://github.com/pressly/goose/issues/336
		t.Parallel()
		dir := t.TempDir()
		_, err := cli.run("-dir="+dir, "sqlite3", filepath.Join(dir, "sql.db"), "up")
		require.Error(t, err)
		require.Contains(t, err.Error(), "goose run: no migration files found")
	})
	t.Run("validate", func(t *testing.T) {
		// https://github.com/pressly/goose/issues/807
		t.Parallel()
		dir := t.TempDir()
		dbFile := filepath.Join(dir, "sql.db")
		// The driver and connection string are ignored: the database file must
		// not be created.
		_, err := cli.run("-dir=testdata/migrations", "sqlite3", dbFile, "validate")
		require.NoError(t, err)
		require.NoFileExists(t, dbFile)
		// Same behavior as running validate without a driver.
		out, err := cli.run("-v", "-dir=testdata/migrations", "sqlite3", dbFile, "validate")
		require.NoError(t, err)
		require.Contains(t, out, "00001_users_table.sql")
	})
	t.Run("gh_issue_1203", func(t *testing.T) {
		// https://github.com/pressly/goose/issues/1203
		t.Parallel()
		dir := t.TempDir()
		for _, name := range []string{"00001_a.sql", "00001_b.sql", "00002_c.sql", "00002_d.sql"} {
			err := os.WriteFile(filepath.Join(dir, name), []byte("-- +goose Up\nSELECT 1;\n"), 0644)
			require.NoError(t, err)
		}
		_, err := cli.run("-dir="+dir, "validate")
		require.ErrorContains(t, err, "exit status 1")
		require.ErrorContains(t, err, "goose validate: found duplicate migration version 1")
		require.ErrorContains(t, err, "found duplicate migration version 2")
		for _, cmd := range []string{"status", "up"} {
			_, err := cli.run("-dir="+dir, "sqlite3", filepath.Join(dir, "sql.db"), cmd)
			require.ErrorContains(t, err, "exit status 1")
			require.ErrorContains(t, err, "found duplicate migration version 1")
			require.ErrorContains(t, err, "found duplicate migration version 2")
			require.NotContains(t, err.Error(), "panic")
		}
	})
	t.Run("validate_skips_go_test_files_in_directory", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		migration := []byte(`package migrations
import "github.com/pressly/goose/v3"
func init() { goose.AddMigrationContext(nil, nil) }
`)
		for _, name := range []string{"00001_users.go", "00001_users_test.go"} {
			require.NoError(t, os.WriteFile(filepath.Join(dir, name), migration, 0644))
		}
		out, err := cli.run("-v", "-dir="+dir, "validate")
		require.NoError(t, err)
		require.Contains(t, out, "00001_users.go")
		require.NotContains(t, out, "00001_users_test.go")

		testFile := filepath.Join(dir, "00001_users_test.go")
		out, err = cli.run("-v", "-dir="+testFile, "validate")
		require.NoError(t, err)
		require.Contains(t, out, "00001_users_test.go")
	})
	t.Run("validate_skips_unversioned_go_files_in_directory", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		migration := []byte(`package migrations
import "github.com/pressly/goose/v3"
func init() { goose.AddMigrationContext(nil, nil) }
`)
		helper := []byte("package migrations\n\nfunc helper() {}\n")
		require.NoError(t, os.WriteFile(filepath.Join(dir, "00001_users.go"), migration, 0644))
		unversioned := []string{"helpers.go", "main.go", "db_helpers.go", "0_init.go"}
		for _, name := range unversioned {
			require.NoError(t, os.WriteFile(filepath.Join(dir, name), helper, 0644))
		}
		out, err := cli.run("-v", "-dir="+dir, "validate")
		require.NoError(t, err)
		require.Contains(t, out, "00001_users.go")
		for _, name := range unversioned {
			require.NotContains(t, out, name)
		}

		// A file given by its path is validated.
		_, err = cli.run("-dir="+filepath.Join(dir, "helpers.go"), "validate")
		require.ErrorContains(t, err, `failed to get version from file`)

		// A file without a valid version that registers a migration is an error, because goose takes
		// the version of the migration from the filename.
		require.NoError(t, os.WriteFile(filepath.Join(dir, "0002-users.go"), migration, 0644))
		_, err = cli.run("-dir="+dir, "validate")
		require.ErrorContains(t, err, `0002-users.go": no filename separator '_' found: the file registers a Go migration, so its name must start with a version and an underscore, such as 00002_users.go`)
		require.NoError(t, os.Remove(filepath.Join(dir, "0002-users.go")))

		// SQL files without a version stay an error.
		require.NoError(t, os.WriteFile(filepath.Join(dir, "seed.sql"), []byte("-- +goose Up\nSELECT 1;\n"), 0644))
		_, err = cli.run("-dir="+dir, "validate")
		require.ErrorContains(t, err, `failed to get version from file`)
		require.ErrorContains(t, err, "seed.sql")
	})
	t.Run("validate_new_go_migration", func(t *testing.T) {
		t.Parallel()
		// The directory has migrations built with goose.NewGoMigration, and helper files without a
		// version, such as helpers.go.
		out, err := cli.run("-v", "-dir=internal/goparser/testdata", "validate")
		require.NoError(t, err)
		require.Regexp(t, `go\s+-\s+-\s+-\s+00001_package_var.go`, out)
		require.NotContains(t, out, "helpers.go")
	})

	t.Run("validate_unreadable_helper", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "00001_a.sql"), []byte("-- +goose Up\nSELECT 1;\n"), 0644))
		// An editor lock file is a symbolic link to a file that does not exist.
		require.NoError(t, os.Symlink(filepath.Join(dir, "missing"), filepath.Join(dir, ".#helpers.go")))
		// validate does not open a file that is not a regular file. A named pipe without a writer
		// blocks when it is opened. The test makes one only if the mkfifo command is available.
		if err := exec.Command("mkfifo", filepath.Join(dir, "pipe.go")).Run(); err != nil {
			t.Logf("no named pipe: %v", err)
		}
		// Stop the command if it blocks, so the test fails fast and leaves no process behind.
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, cli.binaryPath, "-dir="+dir, "validate").CombinedOutput()
		require.NoError(t, err, string(out))
	})

	t.Run("create_and_fix", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		createEmptyFile(t, dir, "00001_alpha.sql")
		createEmptyFile(t, dir, "00003_bravo.sql")
		createEmptyFile(t, dir, "20230826163141_charlie.sql")
		createEmptyFile(t, dir, "20230826163151_delta.go")
		total, err := os.ReadDir(dir)
		require.NoError(t, err)
		require.Len(t, total, 4)
		migrationFiles := []struct {
			name     string
			fileType string
		}{
			{"echo", "sql"},
			{"foxtrot", "go"},
			{"golf", ""},
		}
		for i, f := range migrationFiles {
			args := []string{"-dir=" + dir, "create", f.name}
			if f.fileType != "" {
				args = append(args, f.fileType)
			}
			out, err := cli.run(args...)
			require.NoError(t, err)
			require.Contains(t, out, "Created new file")
			// ensure different timestamps, granularity is 1 second
			if i < len(migrationFiles)-1 {
				time.Sleep(1100 * time.Millisecond)
			}
		}
		total, err = os.ReadDir(dir)
		require.NoError(t, err)
		require.Len(t, total, 7)
		out, err := cli.run("-dir="+dir, "fix")
		require.NoError(t, err)
		require.Contains(t, out, "RENAMED")
		files, err := os.ReadDir(dir)
		require.NoError(t, err)
		require.Len(t, files, 7)
		expected := []string{
			"00001_alpha.sql",
			"00003_bravo.sql",
			"00004_charlie.sql",
			"00005_delta.go",
			"00006_echo.sql",
			"00007_foxtrot.go",
			"00008_golf.go",
		}
		for i, f := range files {
			require.Equal(t, f.Name(), expected[i])
		}
	})
}

type gooseBinary struct {
	binaryPath string
}

func (g gooseBinary) run(params ...string) (string, error) {
	cmd := exec.Command(g.binaryPath, params...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to run goose command: %v\nout: %v", err, string(out))
	}
	return string(out), nil
}

// buildGooseCLI builds goose test binary, which is used for testing goose CLI. It is built with all
// drivers enabled, unless lite is true, in which case all drivers are disabled except sqlite3
func buildGooseCLI(t *testing.T, lite bool) gooseBinary {
	t.Helper()
	binName := "goose-test"
	dir := t.TempDir()
	output := filepath.Join(dir, binName)
	// usage: go build [-o output] [build flags] [packages]
	args := []string{
		"build",
		"-o", output,
		"-ldflags=-s -w -X main.version=" + gooseTestBinaryVersion,
	}
	if lite {
		args = append(args, "-tags=no_clickhouse no_mssql no_mysql no_vertica no_postgres")
	}
	args = append(args, "./cmd/goose")
	build := exec.Command("go", args...)
	out, err := build.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build %s binary: %v: %s", binName, err, string(out))
	}
	return gooseBinary{
		binaryPath: output,
	}
}

func countSQLFiles(t *testing.T, dir string) int {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	require.NoError(t, err)
	return len(files)
}

func createEmptyFile(t *testing.T, dir, name string) {
	t.Helper()
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	require.NoError(t, err)
	defer f.Close()
}
