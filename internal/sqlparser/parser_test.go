package sqlparser

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	debug = false
)

func TestMain(m *testing.M) {
	debug, _ = strconv.ParseBool(os.Getenv("DEBUG_TEST"))
	os.Exit(m.Run())
}

func TestSemicolons(t *testing.T) {
	t.Parallel()

	type testData struct {
		line   string
		result bool
	}

	tests := []testData{
		{line: "END;", result: true},
		{line: "END; -- comment", result: true},
		{line: "END   ; -- comment", result: true},
		{line: "END -- comment", result: false},
		{line: "END -- comment ;", result: false},
		{line: "END \" ; \" -- comment", result: false},
		// Unicode whitespace separates words, the same as bufio.ScanWords.
		{line: "END;\u00a0-- comment", result: true},
		{line: "END\u3000; -- comment", result: true},
		{line: "END\u2028--;", result: false},
		{line: "END;\u0085", result: true},
	}

	for _, test := range tests {
		r := endsWithSemicolon(test.line)
		if r != test.result {
			t.Errorf("incorrect semicolon. got %v, want %v", r, test.result)
		}
	}
}

func TestSplitStatements(t *testing.T) {
	t.Parallel()

	type testData struct {
		sql  string
		up   int
		down int
	}

	tt := []testData{
		{sql: multilineSQL, up: 4, down: 1},
		{sql: emptySQL, up: 0, down: 0},
		{sql: emptySQL2, up: 0, down: 0},
		{sql: functxt, up: 2, down: 2},
		{sql: mysqlChangeDelimiter, up: 4, down: 0},
		{sql: copyFromStdin, up: 1, down: 0},
		{sql: plpgsqlSyntax, up: 2, down: 2},
		{sql: plpgsqlSyntaxMixedStatements, up: 2, down: 2},
	}

	for i, test := range tt {
		// up
		stmts, _, err := ParseSQLMigration(strings.NewReader(test.sql), DirectionUp, debug)
		if err != nil {
			t.Error(fmt.Errorf("tt[%v] unexpected error: %w", i, err))
		}
		if len(stmts) != test.up {
			t.Errorf("tt[%v] incorrect number of up stmts. got %v (%+v), want %v", i, len(stmts), stmts, test.up)
		}

		// down
		stmts, _, err = ParseSQLMigration(strings.NewReader(test.sql), DirectionDown, debug)
		if err != nil {
			t.Error(fmt.Errorf("tt[%v] unexpected error: %w", i, err))
		}
		if len(stmts) != test.down {
			t.Errorf("tt[%v] incorrect number of down stmts. got %v (%+v), want %v", i, len(stmts), stmts, test.down)
		}
	}
}

func TestCommentsMentioningAnnotations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		sql  string
		up   string
		down string
	}{
		{
			name: "before Up",
			sql:  "-- See \"+goose Up\" below.\n-- +goose Up\nSELECT 1;\n-- +goose Down\nSELECT 2;",
			up:   "SELECT 1;",
			down: "SELECT 2;",
		},
		{
			name: "before statements",
			sql:  "-- +goose Up\n-- This uses \"+goose\" annotations.\nSELECT 1;\n-- +goose Down\n\t-- The \"+goose Down\" statement follows.\nSELECT 2;",
			up:   "SELECT 1;",
			down: "SELECT 2;",
		},
		{
			name: "inside statements",
			sql:  "-- +goose Up\nSELECT\n-- The \"+goose Up\" statement.\n1;\n-- +goose Down\nSELECT\n-- The \"+goose Down\" statement.\n2;",
			up:   "SELECT\n-- The \"+goose Up\" statement.\n1;",
			down: "SELECT\n-- The \"+goose Down\" statement.\n2;",
		},
		{
			name: "inside StatementBegin",
			sql:  "-- +goose Up\n-- +goose StatementBegin\nSELECT 1;\n-- This mentions \"+goose StatementEnd\".\nSELECT 2;\n-- +goose StatementEnd\n-- +goose Down\nSELECT 3;",
			up:   "SELECT 1;\n-- This mentions \"+goose StatementEnd\".\nSELECT 2;",
			down: "SELECT 3;",
		},
		{
			name: "multiple quoted examples",
			sql:  "-- Compare \"-- +goose Up\" and \"+goose Down\".\n-- +goose Up\nSELECT 1;\n-- +goose Down\nSELECT 2;",
			up:   "SELECT 1;",
			down: "SELECT 2;",
		},
		{
			name: "trailing dashes",
			sql:  "-- +goose Up --\nSELECT 1;\n-- +goose Down --\nSELECT 2;",
			up:   "SELECT 1;",
			down: "SELECT 2;",
		},
		{
			name: "mixed case markers",
			sql:  "-- +GOOSE Up\nSELECT 1;\n-- +Goose down\nSELECT 2;",
			up:   "SELECT 1;",
			down: "SELECT 2;",
		},
		{
			name: "annotation whitespace",
			sql:  "--+goose Up\nSELECT 1;\n--\t+goose Down\nSELECT 2;",
			up:   "SELECT 1;",
			down: "SELECT 2;",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			for _, direction := range []Direction{DirectionUp, DirectionDown} {
				t.Run(direction.String(), func(t *testing.T) {
					statements, useTx, err := ParseSQLMigration(strings.NewReader(tt.sql), direction, false)
					require.NoError(t, err)
					require.True(t, useTx)
					want := tt.up
					if direction == DirectionDown {
						want = tt.down
					}
					require.Equal(t, []string{want}, statements)
				})
			}
		})
	}
}

func TestMixedCaseMigrationOptions(t *testing.T) {
	t.Setenv("GOOSE_TEST_VALUE", "expanded")
	sql := `-- +Goose NO TRANSACTION
-- +goose Up
-- +GOOSE ENVSUB ON
SELECT '${GOOSE_TEST_VALUE}';
-- +gOoSe ENVSUB OFF
-- +goose Down
SELECT '${GOOSE_TEST_VALUE}';`

	for direction, want := range map[Direction]string{
		DirectionUp:   "SELECT 'expanded';",
		DirectionDown: "SELECT '${GOOSE_TEST_VALUE}';",
	} {
		stmts, useTx, err := ParseSQLMigration(strings.NewReader(sql), direction, false)
		require.NoError(t, err, direction.String())
		require.False(t, useTx, direction.String())
		require.Equal(t, []string{want}, stmts, direction.String())
	}
}

func TestPairedDashesBeforeDown(t *testing.T) {
	t.Parallel()

	for _, line := range []string{"---- +goose Down", "-- -- +goose Down"} {
		t.Run(line, func(t *testing.T) {
			sql := "-- +goose Up\nCREATE TABLE t (id int);\n" + line + "\nDROP TABLE t;"
			for direction, want := range map[Direction]string{
				DirectionUp:   "CREATE TABLE t (id int);",
				DirectionDown: "DROP TABLE t;",
			} {
				stmts, _, err := ParseSQLMigration(strings.NewReader(sql), direction, false)
				require.NoError(t, err, direction.String())
				require.Equal(t, []string{want}, stmts, direction.String())
			}
		})
	}
}

// The statement annotations stay active, but the commented SQL must never run.
func TestCommentedOutDownBlock(t *testing.T) {
	t.Setenv("CLICKHOUSE_DATABASE", "example")
	sql := `-- +goose ENVSUB ON
-- +goose Up
CREATE TABLE ${CLICKHOUSE_DATABASE}.events (id int);
-- +goose Down
-- -- +goose StatementBegin
-- -- DROP TABLE IF EXISTS ${CLICKHOUSE_DATABASE}.events;
-- -- +goose StatementEnd`

	up, _, err := ParseSQLMigration(strings.NewReader(sql), DirectionUp, false)
	require.NoError(t, err)
	require.Equal(t, []string{"CREATE TABLE example.events (id int);"}, up)
	down, _, err := ParseSQLMigration(strings.NewReader(sql), DirectionDown, false)
	require.NoError(t, err)
	require.Empty(t, down)
}

// A malformed Down annotation must not move statements into the Up migration.
func TestMalformedAnnotations(t *testing.T) {
	t.Parallel()

	tests := []struct {
		line string
		hint string
	}{
		{line: "-- 1+1 +GOOSE Down", hint: "double quotes"},
		{line: "-- Down +GOOSE", hint: `use "-- +goose Down"`},
		{line: "\t-- +GOOSE Down", hint: "leading whitespace"},
		{line: "-- TODO +goose Down", hint: "double quotes"},
		{line: "-- See +goose Up below.", hint: "double quotes"},
		{line: "-- Some text +goose", hint: "double quotes"},
		{line: `-- See "+goose Down`, hint: "double quotes"},
		{line: `-- See "+goose Up" and +goose Down`, hint: "double quotes"},
		{line: `-- See +goose Up and "+goose Down"`, hint: "double quotes"},
		{line: "-- All goose .sql files are expected to have a -- +goose Up annotation.", hint: "double quotes"},
		{line: "--- +goose Down", hint: `use "-- +goose Down"`},
		{line: "----- +goose Down", hint: `use "-- +goose Down"`},
		{line: "-- - +goose Down", hint: `use "-- +goose Down"`},
		{line: "-- - - +goose Down", hint: `use "-- +goose Down"`},
		{line: "--- +goose statementbegin", hint: `use "-- +goose StatementBegin"`},
		{line: "--- +GOOSE down", hint: `use "-- +goose Down"`},
		{line: "-- Down +goose", hint: `use "-- +goose Down"`},
		{line: "-- ENVSUB ON +goose", hint: `use "-- +goose ENVSUB ON"`},
		{line: "-- -- ENVSUB OFF +goose", hint: `use "-- +goose ENVSUB OFF"`},
		{line: "-- Do+goosewn", hint: `use "-- +goose Down"`},
		{line: "-- no transaction +goose", hint: `use "-- +goose NO TRANSACTION"`},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			t.Parallel()
			sql := "-- +goose Up\nSELECT 1;\n" + tt.line + "\nSELECT 2;\n"
			for _, direction := range []Direction{DirectionUp, DirectionDown} {
				_, _, err := ParseSQLMigration(strings.NewReader(sql), direction, debug)
				require.ErrorIs(t, err, errInvalidAnnotation, direction.String())
				require.ErrorContains(t, err, tt.hint, direction.String())
			}
		})
	}
}

func TestInvalidUp(t *testing.T) {
	t.Parallel()

	testdataDir := filepath.Join("testdata", "invalid", "up")
	entries, err := os.ReadDir(testdataDir)
	require.NoError(t, err)
	require.NotEmpty(t, entries)

	for _, entry := range entries {
		by, err := os.ReadFile(filepath.Join(testdataDir, entry.Name()))
		require.NoError(t, err)
		_, _, err = ParseSQLMigration(strings.NewReader(string(by)), DirectionUp, false)
		require.Error(t, err)
	}
}

func TestUseTransactions(t *testing.T) {
	t.Parallel()

	type testData struct {
		fileName        string
		useTransactions bool
	}

	tests := []testData{
		{fileName: "testdata/valid-txn/00001_create_users_table.sql", useTransactions: true},
		{fileName: "testdata/valid-txn/00002_rename_root.sql", useTransactions: true},
		{fileName: "testdata/valid-txn/00003_no_transaction.sql", useTransactions: false},
	}

	for _, test := range tests {
		f, err := os.Open(test.fileName)
		if err != nil {
			t.Error(err)
		}
		_, useTx, err := ParseSQLMigration(f, DirectionUp, debug)
		if err != nil {
			t.Error(err)
		}
		if useTx != test.useTransactions {
			t.Errorf("Failed transaction check. got %v, want %v", useTx, test.useTransactions)
		}
		f.Close()
	}
}

func TestParsingErrors(t *testing.T) {
	tt := []string{
		statementBeginNoStatementEnd,
		unfinishedSQL,
		noUpDownAnnotations,
		multiUpDown,
		downFirst,
	}
	for i, sql := range tt {
		_, _, err := ParseSQLMigration(strings.NewReader(sql), DirectionUp, debug)
		if err == nil {
			t.Errorf("expected error on tt[%v] %q", i, sql)
		}
	}
}

var multilineSQL = `-- +goose Up
CREATE TABLE post (
		id int NOT NULL,
		title text,
		body text,
		PRIMARY KEY(id)
);                  -- 1st stmt

-- comment
SELECT 2;           -- 2nd stmt
SELECT 3; SELECT 3; -- 3rd stmt
SELECT 4;           -- 4th stmt

-- +goose Down
-- comment
DROP TABLE post;    -- 1st stmt
`

var functxt = `-- +goose Up
CREATE TABLE IF NOT EXISTS histories (
	id                BIGSERIAL  PRIMARY KEY,
	current_value     varchar(2000) NOT NULL,
	created_at      timestamp with time zone  NOT NULL
);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION histories_partition_creation( DATE, DATE )
returns void AS $$
DECLARE
	create_query text;
BEGIN
	FOR create_query IN SELECT
			'CREATE TABLE IF NOT EXISTS histories_'
			|| TO_CHAR( d, 'YYYY_MM' )
			|| ' ( CHECK( created_at >= timestamp '''
			|| TO_CHAR( d, 'YYYY-MM-DD 00:00:00' )
			|| ''' AND created_at < timestamp '''
			|| TO_CHAR( d + INTERVAL '1 month', 'YYYY-MM-DD 00:00:00' )
			|| ''' ) ) inherits ( histories );'
		FROM generate_series( $1, $2, '1 month' ) AS d
	LOOP
		EXECUTE create_query;
	END LOOP;  -- LOOP END
END;         -- FUNCTION END
$$
language plpgsql;
-- +goose StatementEnd

-- +goose Down
drop function histories_partition_creation(DATE, DATE);
drop TABLE histories;
`

var multiUpDown = `-- +goose Up
CREATE TABLE post (
		id int NOT NULL,
		title text,
		body text,
		PRIMARY KEY(id)
);

-- +goose Down
DROP TABLE post;

-- +goose Up
CREATE TABLE fancier_post (
		id int NOT NULL,
		title text,
		body text,
		created_on timestamp without time zone,
		PRIMARY KEY(id)
);
`

var downFirst = `-- +goose Down
DROP TABLE fancier_post;
`

var statementBeginNoStatementEnd = `-- +goose Up
CREATE TABLE IF NOT EXISTS histories (
  id                BIGSERIAL  PRIMARY KEY,
  current_value     varchar(2000) NOT NULL,
  created_at      timestamp with time zone  NOT NULL
);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION histories_partition_creation( DATE, DATE )
returns void AS $$
DECLARE
  create_query text;
BEGIN
  FOR create_query IN SELECT
      'CREATE TABLE IF NOT EXISTS histories_'
      || TO_CHAR( d, 'YYYY_MM' )
      || ' ( CHECK( created_at >= timestamp '''
      || TO_CHAR( d, 'YYYY-MM-DD 00:00:00' )
      || ''' AND created_at < timestamp '''
      || TO_CHAR( d + INTERVAL '1 month', 'YYYY-MM-DD 00:00:00' )
      || ''' ) ) inherits ( histories );'
    FROM generate_series( $1, $2, '1 month' ) AS d
  LOOP
    EXECUTE create_query;
  END LOOP;  -- LOOP END
END;         -- FUNCTION END
$$
language plpgsql;

-- +goose Down
drop function histories_partition_creation(DATE, DATE);
drop TABLE histories;
`

var unfinishedSQL = `
-- +goose Up
ALTER TABLE post

-- +goose Down
`

var emptySQL = `-- +goose Up
-- This is just a comment`

var emptySQL2 = `

-- comment
-- +goose Up

-- comment
-- +goose Down

`

var noUpDownAnnotations = `
CREATE TABLE post (
    id int NOT NULL,
    title text,
    body text,
    PRIMARY KEY(id)
);
`

var mysqlChangeDelimiter = `
-- +goose Up
-- +goose StatementBegin
DELIMITER | 
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION my_func( str CHAR(255) ) RETURNS CHAR(255) DETERMINISTIC
BEGIN 
  RETURN "Dummy Body"; 
END | 
-- +goose StatementEnd

-- +goose StatementBegin
DELIMITER ; 
-- +goose StatementEnd

select my_func("123") from dual;
-- +goose Down
`

var copyFromStdin = `
-- +goose Up
-- +goose StatementBegin
COPY public.django_content_type (id, app_label, model) FROM stdin;
1	admin	logentry
2	auth	permission
3	auth	group
4	auth	user
5	contenttypes	contenttype
6	sessions	session
\.
-- +goose StatementEnd
`

var plpgsqlSyntax = `
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ language 'plpgsql';
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TRIGGER update_properties_updated_at BEFORE UPDATE ON properties FOR EACH ROW EXECUTE PROCEDURE  update_updated_at_column();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER update_properties_updated_at
-- +goose StatementEnd
-- +goose StatementBegin
DROP FUNCTION update_updated_at_column()
-- +goose StatementEnd
`

var plpgsqlSyntaxMixedStatements = `
-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ language 'plpgsql';
-- +goose StatementEnd

CREATE TRIGGER update_properties_updated_at
BEFORE UPDATE
ON properties 
FOR EACH ROW EXECUTE PROCEDURE  update_updated_at_column();

-- +goose Down
DROP TRIGGER update_properties_updated_at;
DROP FUNCTION update_updated_at_column();
`

func TestValidUp(t *testing.T) {
	t.Parallel()
	// Test valid "up" parser logic.
	//
	// This test expects each directory, such as: internal/sqlparser/testdata/valid-up/test01
	//
	// to contain exactly one migration file called "input.sql". We read this file and pass it
	// to the parser. Then we compare the statements against the golden files.
	// Each golden file is equivalent to one statement.
	//
	// ├── 01.up.golden.sql
	// ├── 02.up.golden.sql
	// ├── 03.up.golden.sql
	// └── input.sql
	tests := []struct {
		Name            string
		StatementsCount int
	}{
		{Name: "test01", StatementsCount: 3},
		{Name: "test02", StatementsCount: 1},
		{Name: "test03", StatementsCount: 1},
		{Name: "test04", StatementsCount: 3},
		{Name: "test05", StatementsCount: 2},
		{Name: "test06", StatementsCount: 5},
		{Name: "test07", StatementsCount: 1},
		{Name: "test08", StatementsCount: 6},
		{Name: "test09", StatementsCount: 1},
	}
	for _, tc := range tests {
		path := filepath.Join("testdata", "valid-up", tc.Name)
		t.Run(tc.Name, func(t *testing.T) {
			testValid(t, path, tc.StatementsCount, DirectionUp)
		})
	}
}

func testValid(t *testing.T, dir string, count int, direction Direction) {
	t.Helper()

	f, err := os.Open(filepath.Join(dir, "input.sql"))
	require.NoError(t, err)
	t.Cleanup(func() { f.Close() })
	statements, _, err := ParseSQLMigration(f, direction, debug)
	require.NoError(t, err)
	require.Equal(t, len(statements), count)
	compareStatements(t, dir, statements, direction)
}

func compareStatements(t *testing.T, dir string, statements []string, direction Direction) {
	t.Helper()

	files, err := filepath.Glob(filepath.Join(dir, fmt.Sprintf("*.%s.golden.sql", direction)))
	require.NoError(t, err)
	if len(statements) != len(files) {
		t.Fatalf("mismatch between parsed statements (%d) and golden files (%d), did you check in NN.{up|down}.golden.sql file in %q?", len(statements), len(files), dir)
	}
	for _, goldenFile := range files {
		goldenFile = filepath.Base(goldenFile)
		before, _, ok := strings.Cut(goldenFile, ".")
		if !ok {
			t.Fatal(`failed to cut on file delimiter ".", must be of the format NN.{up|down}.golden.sql`)
		}
		index, err := strconv.Atoi(before)
		require.NoError(t, err)
		index--

		goldenFilePath := filepath.Join(dir, goldenFile)
		by, err := os.ReadFile(goldenFilePath)
		require.NoError(t, err)

		got, want := statements[index], string(by)

		if got != want {
			if isCIEnvironment() {
				t.Errorf("input does not match expected golden file:\n\ngot:\n%s\n\nwant:\n%s\n", got, want)
			} else {
				t.Error("input does not match expected output; diff files with .FAIL to debug")
				t.Logf("\ndiff %v %v",
					filepath.Join("internal", "sqlparser", goldenFilePath+".FAIL"),
					filepath.Join("internal", "sqlparser", goldenFilePath),
				)
				err := os.WriteFile(goldenFilePath+".FAIL", []byte(got), 0644)
				require.NoError(t, err)
			}
		}
	}
}

func isCIEnvironment() bool {
	ok, _ := strconv.ParseBool(os.Getenv("CI"))
	return ok
}

func TestEnvsub(t *testing.T) {
	// Do not run in parallel, as this test sets environment variables.

	// Test valid migrations with ${var} like statements when on are substituted for the whole
	// migration.
	t.Setenv("GOOSE_ENV_REGION", "us_east_")
	t.Setenv("GOOSE_ENV_SET_BUT_EMPTY_VALUE", "")
	t.Setenv("GOOSE_ENV_NAME", "foo")

	tests := []struct {
		Name      string
		DownCount int
		UpCount   int
	}{
		{Name: "test01", UpCount: 4, DownCount: 1},
		{Name: "test02", UpCount: 3, DownCount: 0},
		{Name: "test03", UpCount: 1, DownCount: 0},
	}
	for _, tc := range tests {
		t.Run(tc.Name, func(t *testing.T) {
			dir := filepath.Join("testdata", "envsub", tc.Name)
			testValid(t, dir, tc.UpCount, DirectionUp)
			testValid(t, dir, tc.DownCount, DirectionDown)
		})
	}
}

func TestEnvsubError(t *testing.T) {
	t.Parallel()

	s := `
-- +goose ENVSUB ON
-- +goose Up
CREATE TABLE post (
	id int NOT NULL,
	title text,
	${SOME_UNSET_VAR?required env var not set} text,
	PRIMARY KEY(id)
);
`
	_, _, err := ParseSQLMigration(strings.NewReader(s), DirectionUp, debug)
	require.Error(t, err)
	require.Contains(t, err.Error(), "variable substitution failed: $SOME_UNSET_VAR: required env var not set:")
}

func TestEnvsubPositionalParameter(t *testing.T) {
	t.Setenv("GOOSE_ENV_NAME", "foo")

	s := `
-- +goose ENVSUB ON
-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION add_one(integer) RETURNS integer AS $$
	SELECT $1 + 1 AS ${GOOSE_ENV_NAME};
$$ LANGUAGE sql;
-- +goose StatementEnd
`
	stmts, _, err := ParseSQLMigration(strings.NewReader(s), DirectionUp, debug)
	require.NoError(t, err)
	require.Len(t, stmts, 1)
	require.Contains(t, stmts[0], "SELECT $1 + 1 AS foo;")
}

func TestParseAnnotation(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    annotation
		wantErr bool
	}{
		{
			name:    "Up",
			input:   "-- +goose Up",
			want:    annotationUp,
			wantErr: false,
		},
		{
			name:    "Down",
			input:   "-- +goose Down",
			want:    annotationDown,
			wantErr: false,
		},
		{
			name:    "StmtBegin",
			input:   "-- +goose StatementBegin",
			want:    annotationStatementBegin,
			wantErr: false,
		},
		{
			name:    "NoTransact",
			input:   "-- +goose NO TRANSACTION",
			want:    annotationNoTransaction,
			wantErr: false,
		},
		{
			name:    "Unsupported",
			input:   "-- +goose unsupported",
			want:    "",
			wantErr: true,
		},
		{
			name:    "Empty",
			input:   "-- +goose",
			want:    "",
			wantErr: true,
		},
		{
			name:    "statement with spaces and Uppercase",
			input:   "-- +goose   UP 	",
			want:    annotationUp,
			wantErr: false,
		},
		{
			name:    "statement with leading whitespace - error",
			input:   " -- +goose   UP 	",
			want:    "",
			wantErr: true,
		},
		{
			name:    "statement with leading \t - error",
			input:   "\t-- +goose   UP 	",
			want:    "",
			wantErr: true,
		},
		{
			name:    "multiple +goose annotations - error",
			input:   "-- +goose +goose Up",
			want:    "",
			wantErr: true,
		},
		{
			name:    "extra dashes - error",
			input:   "--- +goose Down",
			wantErr: true,
		},
		{
			name:  "trailing dashes",
			input: "-- +goose Down --",
			want:  annotationDown,
		},
		{
			name:    "trailing comment - error",
			input:   "-- +goose Down -- drop the table",
			wantErr: true,
		},
		{
			name:  "quoted mixed case marker",
			input: `-- See "+Goose Down" below.`,
		},
		{
			name:    "unknown annotation with mixed case marker",
			input:   "-- +Goose notes",
			wantErr: true,
		},
		{
			name:    "duplicate mixed case markers",
			input:   "-- +Goose +GOOSE Up",
			wantErr: true,
		},
		{
			name:  "ordinary comment",
			input: "-- See \"+goose Up\" below.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok, err := parseAnnotation(tt.input)
			require.Equal(t, tt.want != "", ok)
			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tt.want, got)
		})
	}
}

func TestLongLine(t *testing.T) {
	t.Parallel()
	// A line longer than the initial scanner buffer still parses; one longer than
	// scanBufSize still fails.
	long := "SELECT '" + strings.Repeat("x", 256*1024) + "';\n" // 256 KiB
	stmts, _, err := ParseSQLMigration(strings.NewReader("-- +goose Up\n"+long), DirectionUp, debug)
	require.NoError(t, err)
	require.Len(t, stmts, 1)
	require.Equal(t, strings.TrimSpace(long), strings.TrimSpace(stmts[0]))

	tooLong := "SELECT '" + strings.Repeat("x", scanBufSize) + "';\n"
	_, _, err = ParseSQLMigration(strings.NewReader("-- +goose Up\n"+tooLong), DirectionUp, debug)
	require.Error(t, err)
}
