package migrationstats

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

type goMigration struct {
	name                   string
	useTx                  *bool
	upFuncNil, downFuncNil bool
	// constructed is true for a migration built with goose.NewGoMigration. The parser does not
	// read its arguments: goose.NewProvider checks them when the application starts. Thus useTx,
	// upFuncNil and downFuncNil are not set.
	constructed bool
}

func parseGoFile(r io.Reader) (*goMigration, error) {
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
	// A file can have more than one init function. initFunc is the first one.
	var initFunc *ast.FuncDecl
	for _, decl := range astFile.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !isInitFunc(fn) {
			continue
		}
		if initFunc == nil {
			initFunc = fn
		}
		// A migration registered in init, with one of the goose.AddMigration functions.
		if initRegisters(fn) {
			return parseInitFunc(fn)
		}
	}
	// A migration built with goose.NewGoMigration, which the application passes to the Provider
	// with goose.WithGoMigrations. The call can be anywhere in the file.
	if callsNewGoMigration(astFile) {
		return &goMigration{constructed: true}, nil
	}
	if initFunc != nil {
		// Report the problem with init, as before.
		return parseInitFunc(initFunc)
	}
	return nil, errors.New("no goose migration found: expected an init function that calls goose.AddMigrationContext, or a call to goose.NewGoMigration")
}

// isInitFunc reports whether the declaration is a package init function, not a method named init.
func isInitFunc(fn *ast.FuncDecl) bool {
	return fn != nil && fn.Recv == nil && fn.Name != nil && fn.Name.Name == "init"
}

// initRegisters reports whether init calls one of the goose.AddMigration functions, with any
// package name, the same as parseInitFunc.
func initRegisters(fd *ast.FuncDecl) bool {
	if fd.Body == nil {
		return false
	}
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
			return true
		}
	}
	return false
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
		if !ok || !isInitFunc(fn) || fn.Body == nil {
			continue
		}
		for _, statement := range fn.Body.List {
			expr, ok := statement.(*ast.ExprStmt)
			if !ok {
				continue
			}
			call, ok := expr.X.(*ast.CallExpr)
			if !ok {
				continue
			}
			switch gooseFuncName(call, name) {
			case registerGoFuncName, registerGoFuncNameNoTx, registerGoFuncNameContext, registerGoFuncNameNoTxContext:
				return true
			}
		}
	}
	return false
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

// gooseFuncName returns the function name of a call such as goose.NewGoMigration(...), where
// "goose" is the given import name. It returns "" for any other call.
func gooseFuncName(call *ast.CallExpr, importName string) string {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != importName {
		return ""
	}
	return sel.Sel.Name
}

// callsNewGoMigration reports whether the file calls goose.NewGoMigration.
func callsNewGoMigration(astFile *ast.File) bool {
	name, ok := gooseImportName(astFile)
	if !ok {
		return false
	}
	var found bool
	ast.Inspect(astFile, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && gooseFuncName(call, name) == "NewGoMigration" {
			found = true
		}
		return !found
	})
	return found
}

func parseInitFunc(fd *ast.FuncDecl) (*goMigration, error) {
	if fd == nil {
		return nil, fmt.Errorf("function declaration must not be nil")
	}
	if fd.Body == nil {
		return nil, fmt.Errorf("no function body")
	}
	if len(fd.Body.List) == 0 {
		return nil, fmt.Errorf("no registered goose functions")
	}
	gf := new(goMigration)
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
		if !ok || sel == nil {
			continue
		}
		funcName := sel.Sel.Name
		b := false
		switch funcName {
		case registerGoFuncName, registerGoFuncNameContext:
			b = true
			gf.useTx = &b
		case registerGoFuncNameNoTx, registerGoFuncNameNoTxContext:
			gf.useTx = &b
		default:
			continue
		}
		if gf.name != "" {
			return nil, fmt.Errorf("found duplicate registered functions:\nprevious: %v\ncurrent: %v", gf.name, funcName)
		}
		gf.name = funcName

		if len(call.Args) != 2 {
			return nil, fmt.Errorf("registered goose functions have 2 arguments: got %d", len(call.Args))
		}
		// The only thing we need to know about each argument is whether a
		// migration function was supplied or not. Anything that is not the nil
		// identifier counts as a function, which covers named functions,
		// qualified names such as pkg.Up001 and inlined function literals.
		gf.upFuncNil = isNilIdent(call.Args[0])
		gf.downFuncNil = isNilIdent(call.Args[1])
	}
	// validation
	switch gf.name {
	case registerGoFuncName, registerGoFuncNameNoTx, registerGoFuncNameContext, registerGoFuncNameNoTxContext:
	default:
		return nil, fmt.Errorf("goose register function must be one of: %s",
			strings.Join([]string{
				registerGoFuncName,
				registerGoFuncNameNoTx,
				registerGoFuncNameContext,
				registerGoFuncNameNoTxContext,
			}, ", "),
		)
	}
	if gf.useTx == nil {
		return nil, errors.New("validation error: failed to identify transaction: got nil bool")
	}
	return gf, nil
}

// isNilIdent reports whether the expression is the nil identifier.
func isNilIdent(expr ast.Expr) bool {
	// (nil) is valid Go, so unwrap before asserting.
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	return ok && ident.Name == "nil"
}
