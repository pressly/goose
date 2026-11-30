package sqlparser

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mfridman/interpolate"
)

type Direction string

const (
	DirectionUp   Direction = "up"
	DirectionDown Direction = "down"
)

func FromBool(b bool) Direction {
	if b {
		return DirectionUp
	}
	return DirectionDown
}

func (d Direction) String() string {
	return string(d)
}

func (d Direction) ToBool() bool {
	return d == DirectionUp
}

type parserState int

const (
	start                   parserState = iota // 0
	gooseUp                                    // 1
	gooseStatementBeginUp                      // 2
	gooseStatementEndUp                        // 3
	gooseDown                                  // 4
	gooseStatementBeginDown                    // 5
	gooseStatementEndDown                      // 6
)

type stateMachine struct {
	state   parserState
	verbose bool
}

func newStateMachine(begin parserState, verbose bool) *stateMachine {
	return &stateMachine{
		state:   begin,
		verbose: verbose,
	}
}

func (s *stateMachine) get() parserState {
	return s.state
}

func (s *stateMachine) set(new parserState) {
	s.print("set %d => %d", s.state, new)
	s.state = new
}

const (
	grayColor  = "\033[90m"
	resetColor = "\033[00m"
)

func (s *stateMachine) print(msg string, args ...any) {
	msg = "StateMachine: " + msg
	if s.verbose {
		log.Printf(grayColor+msg+resetColor, args...)
	}
}

// scanBufSize is the maximum length of a single line in a migration file.
const scanBufSize = 4 * 1024 * 1024 // 4 MiB

// Split given SQL script into individual statements and return
// SQL statements for given direction (up=true, down=false).
//
// The base case is to simply split on semicolons, as these
// naturally terminate a statement.
//
// However, more complex cases like pl/pgsql can have semicolons
// within a statement. For these cases, we provide the explicit annotations
// 'StatementBegin' and 'StatementEnd' to allow the script to
// tell us to ignore semicolons.
func ParseSQLMigration(r io.Reader, direction Direction, debug bool) (stmts []string, useTx bool, err error) {
	scanner := bufio.NewScanner(r)
	// A nil buffer makes the scanner allocate its default 4 KiB buffer and grow
	// it, up to scanBufSize, only when a line needs it. Most migration files are
	// a few KiB, so a large fixed buffer per call would be mostly wasted.
	scanner.Buffer(nil, scanBufSize)

	stateMachine := newStateMachine(start, debug)
	useTx = true
	useEnvsub := false

	var buf bytes.Buffer
	var stmtScan stmtScanner
	for scanner.Scan() {
		line := scanner.Text()
		if debug {
			log.Println(line)
		}
		if stateMachine.get() == start && strings.TrimSpace(line) == "" {
			continue
		}

		// Check for annotations.
		// All annotations must be in format: "-- +goose [annotation]"
		if strings.HasPrefix(strings.TrimSpace(line), "--") && strings.Contains(line, "+goose") {
			var cmd annotation

			cmd, err = extractAnnotation(line)
			if err != nil {
				return nil, false, fmt.Errorf("failed to parse annotation line %q: %w", line, err)
			}

			switch cmd {
			case annotationUp:
				switch stateMachine.get() {
				case start:
					stateMachine.set(gooseUp)
				default:
					return nil, false, fmt.Errorf("duplicate '-- +goose Up' annotations; stateMachine=%d, see https://github.com/pressly/goose#sql-migrations", stateMachine.state)
				}
				continue

			case annotationDown:
				switch stateMachine.get() {
				case gooseUp, gooseStatementEndUp:
					// If we hit a down annotation, but the buffer is not empty, we have an unfinished SQL query from a
					// previous up annotation. This is an error, because we expect the SQL query to be terminated by a semicolon
					// and the buffer to have been reset.
					if bufferRemaining := strings.TrimSpace(buf.String()); len(bufferRemaining) > 0 {
						return nil, false, missingSemicolonError(stateMachine.state, direction, bufferRemaining)
					}
					stateMachine.set(gooseDown)
				default:
					return nil, false, fmt.Errorf("must start with '-- +goose Up' annotation, stateMachine=%d, see https://github.com/pressly/goose#sql-migrations", stateMachine.state)
				}
				continue

			case annotationStatementBegin:
				switch stateMachine.get() {
				case gooseUp, gooseStatementEndUp:
					stateMachine.set(gooseStatementBeginUp)
				case gooseDown, gooseStatementEndDown:
					stateMachine.set(gooseStatementBeginDown)
				default:
					return nil, false, fmt.Errorf("'-- +goose StatementBegin' must be defined after '-- +goose Up' or '-- +goose Down' annotation, stateMachine=%d, see https://github.com/pressly/goose#sql-migrations", stateMachine.state)
				}
				continue

			case annotationStatementEnd:
				switch stateMachine.get() {
				case gooseStatementBeginUp:
					stateMachine.set(gooseStatementEndUp)
				case gooseStatementBeginDown:
					stateMachine.set(gooseStatementEndDown)
				default:
					return nil, false, errors.New("'-- +goose StatementEnd' must be defined after '-- +goose StatementBegin', see https://github.com/pressly/goose#sql-migrations")
				}

			case annotationNoTransaction:
				useTx = false
				continue

			case annotationEnvsubOn:
				useEnvsub = true
				continue

			case annotationEnvsubOff:
				useEnvsub = false
				continue

			default:
				return nil, false, fmt.Errorf("unknown annotation: %q", cmd)
			}
		}
		// Once we've started parsing a statement the buffer is no longer empty,
		// we keep all comments up until the end of the statement (the buffer will be reset).
		// All other comments in the file are ignored.
		if buf.Len() == 0 {
			// This check ensures leading comments and empty lines prior to a statement are ignored.
			if strings.HasPrefix(strings.TrimSpace(line), "--") || line == "" {
				stateMachine.print("ignore comment")
				continue
			}
		}
		switch stateMachine.get() {
		case gooseStatementEndDown, gooseStatementEndUp:
			// Do not include the "+goose StatementEnd" annotation in the final statement.
		default:
			if useEnvsub {
				expanded, err := interpolate.Expand(line, interpolate.LookupFunc(os.LookupEnv))
				if err != nil {
					return nil, false, fmt.Errorf("variable substitution failed: %w:\n%s", err, line)
				}
				line = expanded
			}
			// Write SQL line to a buffer.
			buf.WriteString(line)
			buf.WriteByte('\n')
		}
		// Read SQL body one by line, if we're in the right direction.
		//
		// 1) basic query with semicolon; 2) psql statement
		//
		// Export statement once we hit end of statement.
		switch stateMachine.get() {
		case gooseUp, gooseStatementBeginUp, gooseStatementEndUp:
			if direction == DirectionDown {
				buf.Reset()
				stmtScan.reset()
				stateMachine.print("ignore down")
				continue
			}
		case gooseDown, gooseStatementBeginDown, gooseStatementEndDown:
			if direction == DirectionUp {
				buf.Reset()
				stmtScan.reset()
				stateMachine.print("ignore up")
				continue
			}
		default:
			return nil, false, fmt.Errorf("failed to parse migration: unexpected state %d on line %q, see https://github.com/pressly/goose#sql-migrations", stateMachine.state, line)
		}

		switch stateMachine.get() {
		case gooseUp:
			if stmtScan.scanLine(line) {
				stmts = append(stmts, cleanupStatement(buf.String()))
				buf.Reset()
				stmtScan.reset()
				stateMachine.print("store simple Up query")
			}
		case gooseDown:
			if stmtScan.scanLine(line) {
				stmts = append(stmts, cleanupStatement(buf.String()))
				buf.Reset()
				stmtScan.reset()
				stateMachine.print("store simple Down query")
			}
		case gooseStatementEndUp:
			stmts = append(stmts, cleanupStatement(buf.String()))
			buf.Reset()
			stmtScan.reset()
			stateMachine.print("store Up statement")
			stateMachine.set(gooseUp)
		case gooseStatementEndDown:
			stmts = append(stmts, cleanupStatement(buf.String()))
			buf.Reset()
			stmtScan.reset()
			stateMachine.print("store Down statement")
			stateMachine.set(gooseDown)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, false, fmt.Errorf("failed to scan migration: %w", err)
	}
	// EOF

	switch stateMachine.get() {
	case start:
		return nil, false, errors.New("failed to parse migration: must start with '-- +goose Up' annotation, see https://github.com/pressly/goose#sql-migrations")
	case gooseStatementBeginUp, gooseStatementBeginDown:
		return nil, false, errors.New("failed to parse migration: missing '-- +goose StatementEnd' annotation")
	}

	if bufferRemaining := strings.TrimSpace(buf.String()); len(bufferRemaining) > 0 {
		return nil, false, missingSemicolonError(stateMachine.state, direction, bufferRemaining)
	}

	return stmts, useTx, nil
}

type annotation string

const (
	annotationUp             annotation = "Up"
	annotationDown           annotation = "Down"
	annotationStatementBegin annotation = "StatementBegin"
	annotationStatementEnd   annotation = "StatementEnd"
	annotationNoTransaction  annotation = "NO TRANSACTION"
	annotationEnvsubOn       annotation = "ENVSUB ON"
	annotationEnvsubOff      annotation = "ENVSUB OFF"
)

var supportedAnnotations = map[annotation]struct{}{
	annotationUp:             {},
	annotationDown:           {},
	annotationStatementBegin: {},
	annotationStatementEnd:   {},
	annotationNoTransaction:  {},
	annotationEnvsubOn:       {},
	annotationEnvsubOff:      {},
}

var (
	errEmptyAnnotation   = errors.New("empty annotation")
	errInvalidAnnotation = errors.New("invalid annotation")
)

// extractAnnotation extracts the annotation from the line.
// All annotations must be in format: "-- +goose [annotation]"
// Allowed annotations: Up, Down, StatementBegin, StatementEnd, NO TRANSACTION, ENVSUB ON, ENVSUB OFF
func extractAnnotation(line string) (annotation, error) {
	// If line contains leading whitespace - return error.
	if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
		return "", fmt.Errorf("%q contains leading whitespace: %w", line, errInvalidAnnotation)
	}

	// Extract the annotation from the line, by removing the leading "--"
	cmd := strings.ReplaceAll(line, "--", "")

	// Extract the annotation from the line, by removing the leading "+goose"
	cmd = strings.Replace(cmd, "+goose", "", 1)

	if strings.Contains(cmd, "+goose") {
		return "", fmt.Errorf("%q contains multiple '+goose' annotations: %w", cmd, errInvalidAnnotation)
	}

	// Remove leading and trailing whitespace from the annotation command.
	cmd = strings.TrimSpace(cmd)

	if cmd == "" {
		return "", errEmptyAnnotation
	}

	a := annotation(cmd)

	for s := range supportedAnnotations {
		if strings.EqualFold(string(s), string(a)) {
			return s, nil
		}
	}

	return "", fmt.Errorf("%q not supported: %w", cmd, errInvalidAnnotation)
}

func missingSemicolonError(state parserState, direction Direction, s string) error {
	return fmt.Errorf("failed to parse migration: state %d, direction: %v: unexpected unfinished SQL query: %q: missing semicolon?",
		state,
		direction,
		s,
	)
}

func cleanupStatement(input string) string {
	return strings.TrimSpace(input)
}

// endsWithSemicolon reports whether a standalone SQL line ends with a semicolon
// outside of quoted strings, quoted identifiers, dollar-quoted strings, and
// SQL comments ("--" line comments and "/* ... */" block comments).
func endsWithSemicolon(line string) bool {
	var s stmtScanner
	return s.scanLine(line)
}

type scanState uint8

const (
	scanNormal scanState = iota
	scanSingleQuote
	scanDoubleQuote
	scanBacktick
	scanDollarQuote
	scanBlockComment
)

// stmtScanner tracks quote and comment state across lines of a single SQL
// statement so that "--" or ";" inside string literals, quoted identifiers,
// PostgreSQL dollar-quoted strings, or block comments do not trigger premature
// comment stripping or statement splitting.
//
// Because goose parses SQL without knowing the target dialect, a backslash
// before a quote inside plain single or double quotes is ambiguous (MySQL
// treats \' as an escape, whereas ANSI SQL, PostgreSQL, and SQLite treat \ as
// a literal character). By default we scan with standard SQL rules (doubled
// quotes plus PostgreSQL E'...' escapes) and fork a parallel backslash-escape
// state for the current statement only when an ambiguous backslash is seen.
type stmtScanner struct {
	ansi     lexerState
	mysql    lexerState
	diverged bool
}

func (s *stmtScanner) reset() {
	*s = stmtScanner{}
}

func (s *stmtScanner) scanLine(line string) bool {
	if s.diverged {
		ansiEnded, _ := s.ansi.scanLine(line)
		mysqlEnded, _ := s.mysql.scanLine(line)
		return ansiEnded || mysqlEnded
	}

	prev := s.ansi
	ansiEnded, sawBackslash := s.ansi.scanLine(line)
	if !sawBackslash {
		return ansiEnded
	}

	s.mysql = prev
	s.mysql.backslashEscape = true
	if s.mysql.state == scanSingleQuote {
		s.mysql.singleBackslash = true
	}
	s.diverged = true
	mysqlEnded, _ := s.mysql.scanLine(line)
	return ansiEnded || mysqlEnded
}

type lexerState struct {
	state           scanState
	singleBackslash bool   // current single-quoted literal uses \ escapes (E'...' or MySQL mode)
	backslashEscape bool   // dialect mode: treat \' / \" / \\ as escapes in plain quotes
	lastNonSpace    byte   // last non-whitespace, non-comment byte seen in scanNormal
	dollarTag       string // active PostgreSQL dollar-quote delimiter (e.g. "$$" or "$tag$")
}

func (l *lexerState) scanLine(line string) (endsSemi, sawBackslashEscape bool) {
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch l.state {
		case scanSingleQuote:
			idx := strings.IndexByte(line[i:], '\'')
			if idx < 0 {
				return false, sawBackslashEscape
			}
			q := i + idx
			if countPrecedingBackslashes(line, i, q)%2 == 1 {
				if l.singleBackslash {
					i = q
					continue
				}
				sawBackslashEscape = true
			}
			if q+1 < len(line) && line[q+1] == '\'' {
				i = q + 1
				continue
			}
			l.state = scanNormal
			l.singleBackslash = false
			l.lastNonSpace = '\''
			i = q

		case scanDoubleQuote:
			idx := strings.IndexByte(line[i:], '"')
			if idx < 0 {
				return false, sawBackslashEscape
			}
			q := i + idx
			if countPrecedingBackslashes(line, i, q)%2 == 1 {
				if l.backslashEscape {
					i = q
					continue
				}
				sawBackslashEscape = true
			}
			if q+1 < len(line) && line[q+1] == '"' {
				i = q + 1
				continue
			}
			l.state = scanNormal
			l.lastNonSpace = '"'
			i = q

		case scanBacktick:
			idx := strings.IndexByte(line[i:], '`')
			if idx < 0 {
				return false, sawBackslashEscape
			}
			q := i + idx
			if q+1 < len(line) && line[q+1] == '`' {
				i = q + 1
				continue
			}
			l.state = scanNormal
			l.lastNonSpace = '`'
			i = q

		case scanDollarQuote:
			idx := strings.Index(line[i:], l.dollarTag)
			if idx < 0 {
				return false, sawBackslashEscape
			}
			i += idx + len(l.dollarTag) - 1
			l.state = scanNormal
			l.dollarTag = ""
			l.lastNonSpace = '$'

		case scanBlockComment:
			idx := strings.Index(line[i:], "*/")
			if idx < 0 {
				return false, sawBackslashEscape
			}
			i += idx + 1
			l.state = scanNormal

		case scanNormal:
			switch c {
			case ' ', '\t', '\n', '\r', '\f', '\v':
				// ASCII whitespace; does not change lastNonSpace.
			case '\'':
				l.state = scanSingleQuote
				l.singleBackslash = l.backslashEscape || isEscapeStringPrefix(line, i)
				l.lastNonSpace = '\''
			case '"':
				l.state = scanDoubleQuote
				l.lastNonSpace = '"'
			case '`':
				l.state = scanBacktick
				l.lastNonSpace = '`'
			case '$':
				if i == 0 || !isIdentChar(line[i-1]) {
					if tag, ok := parseDollarTag(line[i:]); ok {
						l.state = scanDollarQuote
						l.dollarTag = tag
						l.lastNonSpace = '$'
						i += len(tag) - 1
						continue
					}
				}
				l.lastNonSpace = '$'
			case '-':
				if i+1 < len(line) && line[i+1] == '-' {
					// Line comment extends to end of line.
					return l.lastNonSpace == ';', sawBackslashEscape
				}
				l.lastNonSpace = '-'
			case '/':
				if i+1 < len(line) && line[i+1] == '*' {
					l.state = scanBlockComment
					i++ // skip '*' so "/*/" does not immediately close the comment
					continue
				}
				l.lastNonSpace = '/'
			default:
				if c >= utf8.RuneSelf {
					r, size := utf8.DecodeRuneInString(line[i:])
					if !unicode.IsSpace(r) {
						l.lastNonSpace = c
					}
					i += size - 1
					continue
				}
				l.lastNonSpace = c
			}
		}
	}
	return l.state == scanNormal && l.lastNonSpace == ';', sawBackslashEscape
}

func countPrecedingBackslashes(s string, minIdx, idx int) int {
	n := 0
	for j := idx - 1; j >= minIdx && s[j] == '\\'; j-- {
		n++
	}
	return n
}

func isEscapeStringPrefix(line string, quoteIdx int) bool {
	if quoteIdx == 0 {
		return false
	}
	c := line[quoteIdx-1]
	if c != 'E' && c != 'e' {
		return false
	}
	return quoteIdx == 1 || !isIdentChar(line[quoteIdx-2])
}

func parseDollarTag(s string) (string, bool) {
	if len(s) < 2 || s[0] != '$' {
		return "", false
	}
	if s[1] == '$' {
		return "$$", true
	}
	if !isDollarTagStart(s[1]) {
		return "", false
	}
	for i := 2; i < len(s); i++ {
		if s[i] == '$' {
			return s[:i+1], true
		}
		if !isDollarTagCont(s[i]) {
			return "", false
		}
	}
	return "", false
}

func isDollarTagStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_' || b >= utf8.RuneSelf
}

func isDollarTagCont(b byte) bool {
	return isDollarTagStart(b) || (b >= '0' && b <= '9')
}

func isIdentChar(b byte) bool {
	return isDollarTagCont(b) || b == '$'
}
