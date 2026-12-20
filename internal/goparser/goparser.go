// Package goparser reads Go migration files as source text. It does not compile or run them.
//
// The pre-built goose CLI uses it for the validate command, because the CLI does not contain the
// application's Go migrations.
package goparser

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"strconv"
	"strings"
)

const (
	registerGoFuncName            = "AddMigration"
	registerGoFuncNameNoTx        = "AddMigrationNoTx"
	registerGoFuncNameContext     = "AddMigrationContext"
	registerGoFuncNameNoTxContext = "AddMigrationNoTxContext"
)

// gooseImportPath is the import path of the goose package.
const gooseImportPath = "github.com/pressly/goose/v3"

// Migration is what Parse finds in a Go migration file.
type Migration struct {
	// UseTx is false if init registers the migration with AddMigrationNoTx or
	// AddMigrationNoTxContext.
	UseTx bool
	// UpFuncNil and DownFuncNil are true if init registers nil as the up or down function.
	UpFuncNil, DownFuncNil bool
	// Constructed is true for a migration built with goose.NewGoMigration. Parse does not read its
	// arguments: goose.NewProvider checks them when the application starts. Thus UseTx, UpFuncNil
	// and DownFuncNil are not set.
	Constructed bool
}

// Parse reads a Go migration file. The file must register the migration in init with one of the
// goose.AddMigration functions, or call goose.NewGoMigration.
func Parse(r io.Reader) (*Migration, error) {
	astFile, err := parser.ParseFile(
		token.NewFileSet(),
		"", // filename
		r,
		// We don't need to resolve imports, so we can skip it.
		// This speeds up the parsing process.
		// See https://github.com/golang/go/issues/46485
		parser.SkipObjectResolution,
	)
	if err != nil {
		return nil, err
	}
	// Match the Goose import when present. Otherwise keep matching by function name.
	name, imported := gooseImportName(astFile)
	// A file can have more than one init function. initFunc is the first one.
	var initFunc *ast.FuncDecl
	var calls []registerCall
	for _, decl := range astFile.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !isInitFunc(fn) {
			continue
		}
		if initFunc == nil {
			initFunc = fn
		}
		// Registrations in different init functions share the version from the filename.
		for _, rc := range registerCalls(fn) {
			if !imported || rc.pkg == name {
				calls = append(calls, rc)
			}
		}
		if len(calls) > 1 {
			break
		}
	}
	// A migration built with goose.NewGoMigration, which the application passes to the Provider
	// with goose.WithGoMigrations. The call can be anywhere in the file.
	if len(calls) == 0 && callsNewGoMigration(astFile) {
		return &Migration{Constructed: true}, nil
	}
	if initFunc != nil {
		return parseInitFuncs(initFunc, calls)
	}
	return nil, errors.New("no goose migration found: expected an init function that calls goose.AddMigrationContext, or a call to goose.NewGoMigration")
}

// RegistersByFilename reports whether the Go source registers a migration in init with one of the
// goose.AddMigration functions. These functions take the version from the name of the file. It
// returns false if the source does not parse.
func RegistersByFilename(r io.Reader) bool {
	astFile, err := parser.ParseFile(token.NewFileSet(), "", r, parser.SkipObjectResolution)
	if err != nil {
		return false
	}
	name, ok := gooseImportName(astFile)
	if !ok {
		return false
	}
	for _, decl := range astFile.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !isInitFunc(fn) {
			continue
		}
		for _, rc := range registerCalls(fn) {
			if rc.pkg == name {
				return true
			}
		}
	}
	return false
}

// isInitFunc reports whether the declaration is a package init function, not a method named init.
func isInitFunc(fn *ast.FuncDecl) bool {
	return fn != nil && fn.Recv == nil && fn.Name != nil && fn.Name.Name == "init"
}

// registerCall is a call such as goose.AddMigrationContext(up, down) in init.
type registerCall struct {
	pkg  string // the package name before the dot, such as "goose", or "" if it is not a name
	name string // one of the four goose.AddMigration function names
	call *ast.CallExpr
}

// registerCalls returns the calls to the goose.AddMigration functions that are statements of the
// function body, with any package name. Calls in nested blocks, such as an if block, are not read.
func registerCalls(fd *ast.FuncDecl) []registerCall {
	if fd.Body == nil {
		return nil
	}
	var calls []registerCall
	for _, statement := range fd.Body.List {
		expr, ok := statement.(*ast.ExprStmt)
		if !ok {
			continue
		}
		call, ok := expr.X.(*ast.CallExpr)
		if !ok {
			continue
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		switch sel.Sel.Name {
		case registerGoFuncName, registerGoFuncNameNoTx, registerGoFuncNameContext, registerGoFuncNameNoTxContext:
		default:
			continue
		}
		var pkg string
		if ident, ok := sel.X.(*ast.Ident); ok {
			pkg = ident.Name
		}
		calls = append(calls, registerCall{pkg: pkg, name: sel.Sel.Name, call: call})
	}
	return calls
}

// gooseImportName returns the name that the file uses for the goose package, and false if the
// file does not import goose.
func gooseImportName(astFile *ast.File) (string, bool) {
	for _, imp := range astFile.Imports {
		if path, err := strconv.Unquote(imp.Path.Value); err != nil || path != gooseImportPath {
			continue
		}
		if imp.Name == nil {
			return "goose", true
		}
		if imp.Name.Name == "_" || imp.Name.Name == "." {
			continue
		}
		return imp.Name.Name, true
	}
	return "", false
}

// callsNewGoMigration reports whether the file calls goose.NewGoMigration.
func callsNewGoMigration(astFile *ast.File) bool {
	name, ok := gooseImportName(astFile)
	if !ok {
		return false
	}
	var found bool
	ast.Inspect(astFile, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return !found
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return !found
		}
		if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == name && sel.Sel.Name == "NewGoMigration" {
			found = true
		}
		return !found
	})
	return found
}

func parseInitFuncs(first *ast.FuncDecl, calls []registerCall) (*Migration, error) {
	if len(calls) == 0 {
		if first.Body == nil {
			return nil, fmt.Errorf("no function body")
		}
		if len(first.Body.List) == 0 {
			return nil, fmt.Errorf("no registered goose functions")
		}
		return nil, fmt.Errorf("goose register function must be one of: %s",
			strings.Join([]string{
				registerGoFuncName,
				registerGoFuncNameNoTx,
				registerGoFuncNameContext,
				registerGoFuncNameNoTxContext,
			}, ", "),
		)
	}
	// Check the arguments of the first call before duplicates.
	rc := calls[0]
	if len(rc.call.Args) != 2 {
		return nil, fmt.Errorf("registered goose functions have 2 arguments: got %d", len(rc.call.Args))
	}
	if len(calls) > 1 {
		return nil, fmt.Errorf("found duplicate registered functions:\nprevious: %v\ncurrent: %v", rc.name, calls[1].name)
	}
	return &Migration{
		UseTx: rc.name == registerGoFuncName || rc.name == registerGoFuncNameContext,
		// The only thing we need to know about each argument is whether a migration function was
		// supplied or not. Anything that is not the nil identifier counts as a function, which
		// covers named functions, qualified names such as pkg.Up001 and inlined function literals.
		UpFuncNil:   isNilIdent(rc.call.Args[0]),
		DownFuncNil: isNilIdent(rc.call.Args[1]),
	}, nil
}

// isNilIdent reports whether the expression is the nil identifier.
func isNilIdent(expr ast.Expr) bool {
	// (nil) is valid Go, so unwrap before asserting.
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && ident.Name == "nil"
}
