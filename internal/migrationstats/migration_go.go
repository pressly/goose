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
	// version is the version argument of goose.NewGoMigration, if it is an integer literal or a
	// constant in the same file with an integer literal value. It is nil in all other cases.
	version *int64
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
	var initFunc *ast.FuncDecl
	for _, decl := range astFile.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn == nil || fn.Name == nil {
			continue
		}
		if fn.Name.Name == "init" {
			initFunc = fn
			break
		}
	}
	// A migration registered in init, with one of the goose.AddMigration functions.
	if initFunc != nil && initRegisters(initFunc) {
		return parseInitFunc(initFunc)
	}
	// A migration built with goose.NewGoMigration, which the application passes to the Provider
	// with goose.WithGoMigrations. The call can be anywhere in the file.
	calls := findNewGoMigrationCalls(astFile)
	switch {
	case len(calls) == 1:
		return parseNewGoMigration(calls[0], fileConstants(astFile))
	case len(calls) > 1:
		return nil, fmt.Errorf("found %d calls to goose.NewGoMigration: expected 1 for each file", len(calls))
	case initFunc != nil:
		// Report the problem with init, as before.
		return parseInitFunc(initFunc)
	}
	return nil, errors.New("no goose migration found: expected an init function that calls goose.AddMigrationContext, or a call to goose.NewGoMigration")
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
		if !ok || fn.Name == nil || fn.Name.Name != "init" || fn.Body == nil {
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
			return "", false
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

// findNewGoMigrationCalls returns all calls to goose.NewGoMigration in the file.
func findNewGoMigrationCalls(astFile *ast.File) []*ast.CallExpr {
	name, ok := gooseImportName(astFile)
	if !ok {
		return nil
	}
	var calls []*ast.CallExpr
	ast.Inspect(astFile, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && gooseFuncName(call, name) == "NewGoMigration" {
			calls = append(calls, call)
		}
		return true
	})
	return calls
}

// fileConstants returns the package-level constants of the file that have an integer literal
// value, such as: const version = 26.
func fileConstants(astFile *ast.File) map[string]int64 {
	consts := make(map[string]int64)
	for _, decl := range astFile.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || len(vs.Names) != len(vs.Values) {
				continue
			}
			for i, ident := range vs.Names {
				if v, ok := intLiteral(vs.Values[i]); ok {
					consts[ident.Name] = v
				}
			}
		}
	}
	return consts
}

// versionArg returns the value of the version argument of goose.NewGoMigration, if it is known in
// this file: an integer literal, a constant of this file, a negative value or an int64 conversion of
// one of these.
func versionArg(expr ast.Expr, consts map[string]int64) (int64, bool) {
	switch e := ast.Unparen(expr).(type) {
	case *ast.BasicLit:
		return intLiteral(e)
	case *ast.Ident:
		v, ok := consts[e.Name]
		return v, ok
	case *ast.UnaryExpr:
		if e.Op == token.SUB {
			if v, ok := versionArg(e.X, consts); ok {
				return -v, true
			}
		}
	case *ast.CallExpr:
		if fn, ok := e.Fun.(*ast.Ident); ok && fn.Name == "int64" && len(e.Args) == 1 {
			return versionArg(e.Args[0], consts)
		}
	}
	return 0, false
}

func intLiteral(expr ast.Expr) (int64, bool) {
	lit, ok := ast.Unparen(expr).(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return 0, false
	}
	v, err := strconv.ParseInt(lit.Value, 0, 64)
	return v, err == nil
}

// parseNewGoMigration reads a call goose.NewGoMigration(version, up, down). It uses the same
// rules as goose.NewGoMigration and the checks that goose runs when it registers the migration.
func parseNewGoMigration(call *ast.CallExpr, consts map[string]int64) (*goMigration, error) {
	if len(call.Args) != 3 {
		return nil, fmt.Errorf("goose.NewGoMigration has 3 arguments: got %d", len(call.Args))
	}
	gf := &goMigration{name: "NewGoMigration"}
	if v, ok := versionArg(call.Args[0], consts); ok {
		gf.version = &v
	}
	up, err := parseGoFunc(call.Args[1])
	if err != nil {
		return nil, fmt.Errorf("goose.NewGoMigration up function: %w", err)
	}
	down, err := parseGoFunc(call.Args[2])
	if err != nil {
		return nil, fmt.Errorf("goose.NewGoMigration down function: %w", err)
	}
	gf.upFuncNil, gf.downFuncNil = !up.hasFunc, !down.hasFunc
	// Like a SQL migration, report the transaction mode of the up migration.
	gf.useTx = &up.useTx
	return gf, nil
}

type goFunc struct {
	hasFunc bool
	useTx   bool
}

// parseGoFunc reads an up or down argument of goose.NewGoMigration: nil, or &goose.GoFunc{...}
// with the fields RunTx, RunDB and Mode.
func parseGoFunc(expr ast.Expr) (goFunc, error) {
	expr = ast.Unparen(expr)
	if isNilIdent(expr) {
		// goose.NewGoMigration uses a transaction when the function is nil.
		return goFunc{useTx: true}, nil
	}
	unary, ok := expr.(*ast.UnaryExpr)
	if !ok || unary.Op != token.AND {
		return goFunc{}, errors.New("expected nil or &goose.GoFunc{...}")
	}
	lit, ok := unary.X.(*ast.CompositeLit)
	if !ok {
		return goFunc{}, errors.New("expected nil or &goose.GoFunc{...}")
	}
	var runTx, runDB bool
	var mode string
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return goFunc{}, errors.New("goose.GoFunc fields must use names, such as RunTx: up")
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			return goFunc{}, errors.New("goose.GoFunc fields must use names, such as RunTx: up")
		}
		switch key.Name {
		case "RunTx":
			runTx = !isNilIdent(kv.Value)
		case "RunDB":
			runDB = !isNilIdent(kv.Value)
		case "Mode":
			sel, ok := ast.Unparen(kv.Value).(*ast.SelectorExpr)
			if !ok || (sel.Sel.Name != "TransactionEnabled" && sel.Sel.Name != "TransactionDisabled") {
				return goFunc{}, errors.New("Mode must be goose.TransactionEnabled or goose.TransactionDisabled")
			}
			mode = sel.Sel.Name
		default:
			return goFunc{}, fmt.Errorf("unknown goose.GoFunc field %q", key.Name)
		}
	}
	if runTx && runDB {
		return goFunc{}, errors.New("must specify exactly one of RunTx or RunDB")
	}
	if mode == "" {
		// The same default as goose.NewGoMigration: RunDB runs without a transaction, all other
		// cases use a transaction.
		mode = "TransactionEnabled"
		if runDB {
			mode = "TransactionDisabled"
		}
	}
	if runDB && mode != "TransactionDisabled" {
		return goFunc{}, errors.New("transaction mode must be disabled or unspecified when RunDB is set")
	}
	if runTx && mode != "TransactionEnabled" {
		return goFunc{}, errors.New("transaction mode must be enabled or unspecified when RunTx is set")
	}
	return goFunc{hasFunc: runTx || runDB, useTx: mode == "TransactionEnabled"}, nil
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
