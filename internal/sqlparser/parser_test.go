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
		// "--" inside quoted strings or identifiers is not a comment (#699).
		{line: "COMMENT='Look at this cool arrow -->';", result: true},
		{line: "COMMENT='Look at this cool arrow -->'; -- trailing", result: true},
		{line: "SELECT '-- not a comment';", result: true},
		{line: "SELECT '-- not a comment' -- real comment;", result: false},
		{line: `COMMENT="Look at this cool arrow -->";`, result: true},
		{line: `COMMENT="arrow -->"; -- trailing`, result: true},
		{line: "SELECT `col -- name` FROM t;", result: true},
		// Doubled-quote SQL escapes.
		{line: "INSERT INTO t VALUES ('It''s -- ok');", result: true},
		{line: "INSERT INTO t VALUES ('It''s -- ok'); -- comment", result: true},
		{line: `SELECT "a "" -- b";`, result: true},
		{line: "SELECT `a `` -- b`;", result: true},
		// Backslash escapes (MySQL / Postgres E'...').
		{line: `INSERT INTO t VALUES ('It\'s -- ok');`, result: true},
		{line: `INSERT INTO t VALUES ('It\'s -- ok'); -- comment`, result: true},
		{line: `INSERT INTO t VALUES ('trailing \\'); -- comment`, result: true},
		{line: `INSERT INTO t VALUES ('a''\'b -- c');`, result: true},
		{line: `INSERT INTO t VALUES ('a\'');`, result: true},
		{line: `INSERT INTO t VALUES ('a\\\'b -- c');`, result: true},
		{line: `INSERT INTO t VALUES ("It\"s -- ok");`, result: true},
		{line: `INSERT INTO t VALUES ('It\'s a -- comment ;')`, result: false},
		{line: `INSERT INTO t VALUES (E'It\'s -- ok');`, result: true},
		// Empty quotes and identifiers with '$' / 'E' prefix.
		{line: "SELECT '';", result: true},
		{line: "SELECT $$$$;", result: true},
		{line: "SELECT v$session$1;", result: true},
		{line: "SELECT 1 /**/;", result: true},
		// Standard SQL literal trailing backslash (Postgres / SQLite).
		{line: `INSERT INTO t VALUES ('C:\');`, result: true},
		{line: `SELECT REPLACE(path, '\', '/');`, result: true},
		{line: `SELECT REPLACE(path, '\', '/'); -- normalize`, result: true},
		// Line comments without preceding whitespace.
		{line: "SELECT 'a';--comment", result: true},
		{line: "SELECT 1;--comment", result: true},
		{line: "SELECT 1--2;", result: false},
		{line: "SELECT 1 - -2;", result: true},
		// PostgreSQL dollar-quoted strings and positional parameters.
		{line: "SELECT $$a -- b$$;", result: true},
		{line: "SELECT $tag$a -- b$tag$;", result: true},
		{line: "SELECT $$a -- b$$; -- trailing", result: true},
		{line: "SELECT $1 + $2;", result: true},
		// Block comments.
		{line: "SELECT 1 /* -- */;", result: true},
		{line: "SELECT 1; /* trailing comment */", result: true},
		{line: "SELECT 1 /* comment ; */", result: false},
		{line: "SELECT 1 /*/ -- */;", result: true},
	}

	for _, test := range tests {
		r := endsWithSemicolon(test.line)
		if r != test.result {
			t.Errorf("endsWithSemicolon(%q): got %v, want %v", test.line, r, test.result)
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

func Test_extractAnnotation(t *testing.T) {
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extractAnnotation(tt.input)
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

func TestParseSQLMigrationQuotedDashesAndMultiline(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		sql      string
		wantUp   []string
		wantDown []string
	}{
		{
			name: "issue_699_mysql_comment_arrow",
			sql: `-- +goose Up
CREATE TABLE t1 (
    c1 INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    c2 VARCHAR(100))
ENGINE=InnoDB
COMMENT='Look at this cool arrow -->';

CREATE TABLE t2 (
    c1 INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    c2 VARCHAR(100))
ENGINE=InnoDB;

-- +goose Down
DROP TABLE t1;
DROP TABLE t2;
`,
			wantUp: []string{
				"CREATE TABLE t1 (\n    c1 INT NOT NULL AUTO_INCREMENT PRIMARY KEY,\n    c2 VARCHAR(100))\nENGINE=InnoDB\nCOMMENT='Look at this cool arrow -->';",
				"CREATE TABLE t2 (\n    c1 INT NOT NULL AUTO_INCREMENT PRIMARY KEY,\n    c2 VARCHAR(100))\nENGINE=InnoDB;",
			},
			wantDown: []string{
				"DROP TABLE t1;",
				"DROP TABLE t2;",
			},
		},
		{
			name: "multiline_single_quote_with_trailing_comment",
			sql: `-- +goose Up
INSERT INTO notes (body) VALUES ('line 1
line 2'); -- trailing comment

SELECT 1;

-- +goose Down
DELETE FROM notes;
`,
			wantUp: []string{
				"INSERT INTO notes (body) VALUES ('line 1\nline 2'); -- trailing comment",
				"SELECT 1;",
			},
			wantDown: []string{
				"DELETE FROM notes;",
			},
		},
		{
			name: "multiline_single_quote_with_semicolon_and_dashes",
			sql: `-- +goose Up
INSERT INTO notes (body) VALUES ('line 1;
line 2 -- not a comment
line 3');

SELECT 1;

-- +goose Down
DELETE FROM notes;
`,
			wantUp: []string{
				"INSERT INTO notes (body) VALUES ('line 1;\nline 2 -- not a comment\nline 3');",
				"SELECT 1;",
			},
			wantDown: []string{
				"DELETE FROM notes;",
			},
		},
		{
			name: "multiline_mysql_backslash_escape",
			sql: `-- +goose Up
INSERT INTO notes (body) VALUES ('It\'s a
multiline -- string');

SELECT 1;

-- +goose Down
DELETE FROM notes;
`,
			wantUp: []string{
				`INSERT INTO notes (body) VALUES ('It\'s a` + "\n" + `multiline -- string');`,
				"SELECT 1;",
			},
			wantDown: []string{
				"DELETE FROM notes;",
			},
		},
		{
			name: "multiline_mysql_backslash_escape_on_second_line",
			sql: `-- +goose Up
INSERT INTO notes (body) VALUES ('line 1
It\'s -- ok'); -- trailing

SELECT 1;

-- +goose Down
DELETE FROM notes;
`,
			wantUp: []string{
				"INSERT INTO notes (body) VALUES ('line 1\n" + `It\'s -- ok'); -- trailing`,
				"SELECT 1;",
			},
			wantDown: []string{
				"DELETE FROM notes;",
			},
		},
		{
			name: "multiline_postgres_literal_backslash",
			sql: `-- +goose Up
SELECT REPLACE(
    path, '\', '/'
);

SELECT 1;

-- +goose Down
SELECT 2;
`,
			wantUp: []string{
				"SELECT REPLACE(\n    path, '\\', '/'\n);",
				"SELECT 1;",
			},
			wantDown: []string{
				"SELECT 2;",
			},
		},
		{
			name: "multiline_dollar_quoted_with_semicolon_and_dashes",
			sql: `-- +goose Up
INSERT INTO notes (body) VALUES ($tag$line 1;
line 2 -- not a comment$tag$);

SELECT 1;

-- +goose Down
DELETE FROM notes;
`,
			wantUp: []string{
				"INSERT INTO notes (body) VALUES ($tag$line 1;\nline 2 -- not a comment$tag$);",
				"SELECT 1;",
			},
			wantDown: []string{
				"DELETE FROM notes;",
			},
		},
		{
			name: "multiline_block_comment_with_semicolon_and_dashes",
			sql: `-- +goose Up
/*
 * leading comment;
 * with -- dashes
 */
SELECT 1; /* trailing
block comment */

SELECT 2;

-- +goose Down
SELECT 3;
`,
			wantUp: []string{
				"/*\n * leading comment;\n * with -- dashes\n */\nSELECT 1; /* trailing\nblock comment */",
				"SELECT 2;",
			},
			wantDown: []string{
				"SELECT 3;",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			up, _, err := ParseSQLMigration(strings.NewReader(tc.sql), DirectionUp, debug)
			require.NoError(t, err)
			require.Equal(t, tc.wantUp, up)

			down, _, err := ParseSQLMigration(strings.NewReader(tc.sql), DirectionDown, debug)
			require.NoError(t, err)
			require.Equal(t, tc.wantDown, down)
		})
	}
}
