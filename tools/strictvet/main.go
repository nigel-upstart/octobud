// Command strictvet is the project's strict Go vet: every analyzer that
// `go vet` runs by default plus stricter passes from the official
// golang.org/x/tools analysis framework. `make lint` runs it on the non-test
// code of the backend and TUI modules (`strictvet -test=false ./...`).
//
// fieldalignment is deliberately left out: it asks for struct fields to be
// reordered for size, which reorders the JSON keys of API responses and the
// generated OpenAPI contract without finding correctness bugs. The modernize
// and inline passes suggest rewrites rather than report mistakes; they belong
// to `go fix`, not to vetting. findcall and pkgfact are examples and
// usesgenerics only computes facts.
//
// Diagnostics in generated files (those with a "Code generated ... DO NOT
// EDIT." header, such as sqlc's queries) are dropped: they can only be fixed
// in the generator. Plain `go vet` still checks them.
package main

import (
	"go/ast"
	"go/token"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/multichecker"
	"golang.org/x/tools/go/analysis/passes/appends"
	"golang.org/x/tools/go/analysis/passes/asmdecl"
	"golang.org/x/tools/go/analysis/passes/assign"
	"golang.org/x/tools/go/analysis/passes/atomic"
	"golang.org/x/tools/go/analysis/passes/atomicalign"
	"golang.org/x/tools/go/analysis/passes/bools"
	"golang.org/x/tools/go/analysis/passes/buildtag"
	"golang.org/x/tools/go/analysis/passes/cgocall"
	"golang.org/x/tools/go/analysis/passes/composite"
	"golang.org/x/tools/go/analysis/passes/copylock"
	"golang.org/x/tools/go/analysis/passes/deepequalerrors"
	"golang.org/x/tools/go/analysis/passes/defers"
	"golang.org/x/tools/go/analysis/passes/directive"
	"golang.org/x/tools/go/analysis/passes/errorsas"
	"golang.org/x/tools/go/analysis/passes/framepointer"
	"golang.org/x/tools/go/analysis/passes/gofix"
	"golang.org/x/tools/go/analysis/passes/hostport"
	"golang.org/x/tools/go/analysis/passes/httpmux"
	"golang.org/x/tools/go/analysis/passes/httpresponse"
	"golang.org/x/tools/go/analysis/passes/ifaceassert"
	"golang.org/x/tools/go/analysis/passes/loopclosure"
	"golang.org/x/tools/go/analysis/passes/lostcancel"
	"golang.org/x/tools/go/analysis/passes/nilfunc"
	"golang.org/x/tools/go/analysis/passes/nilness"
	"golang.org/x/tools/go/analysis/passes/printf"
	"golang.org/x/tools/go/analysis/passes/reflectvaluecompare"
	"golang.org/x/tools/go/analysis/passes/scannererr"
	"golang.org/x/tools/go/analysis/passes/shadow"
	"golang.org/x/tools/go/analysis/passes/shift"
	"golang.org/x/tools/go/analysis/passes/sigchanyzer"
	"golang.org/x/tools/go/analysis/passes/slog"
	"golang.org/x/tools/go/analysis/passes/sortslice"
	"golang.org/x/tools/go/analysis/passes/sqlrowserr"
	"golang.org/x/tools/go/analysis/passes/stdmethods"
	"golang.org/x/tools/go/analysis/passes/stdversion"
	"golang.org/x/tools/go/analysis/passes/stringintconv"
	"golang.org/x/tools/go/analysis/passes/structtag"
	"golang.org/x/tools/go/analysis/passes/testinggoroutine"
	"golang.org/x/tools/go/analysis/passes/tests"
	"golang.org/x/tools/go/analysis/passes/timeformat"
	"golang.org/x/tools/go/analysis/passes/unmarshal"
	"golang.org/x/tools/go/analysis/passes/unreachable"
	"golang.org/x/tools/go/analysis/passes/unsafeptr"
	"golang.org/x/tools/go/analysis/passes/unusedresult"
	"golang.org/x/tools/go/analysis/passes/unusedwrite"
	"golang.org/x/tools/go/analysis/passes/waitgroup"
)

// vetDefaults are the analyzers `go vet` runs by default (Go 1.26).
var vetDefaults = []*analysis.Analyzer{
	appends.Analyzer,
	asmdecl.Analyzer,
	assign.Analyzer,
	atomic.Analyzer,
	bools.Analyzer,
	buildtag.Analyzer,
	cgocall.Analyzer,
	composite.Analyzer,
	copylock.Analyzer,
	defers.Analyzer,
	directive.Analyzer,
	errorsas.Analyzer,
	framepointer.Analyzer,
	hostport.Analyzer,
	httpresponse.Analyzer,
	ifaceassert.Analyzer,
	loopclosure.Analyzer,
	lostcancel.Analyzer,
	nilfunc.Analyzer,
	printf.Analyzer,
	shift.Analyzer,
	sigchanyzer.Analyzer,
	slog.Analyzer,
	stdmethods.Analyzer,
	stdversion.Analyzer,
	stringintconv.Analyzer,
	structtag.Analyzer,
	testinggoroutine.Analyzer,
	tests.Analyzer,
	timeformat.Analyzer,
	unmarshal.Analyzer,
	unreachable.Analyzer,
	unsafeptr.Analyzer,
	unusedresult.Analyzer,
	waitgroup.Analyzer,
}

// strict are the official passes `go vet` doesn't run by default.
var strict = []*analysis.Analyzer{
	atomicalign.Analyzer,
	deepequalerrors.Analyzer,
	gofix.Analyzer,
	httpmux.Analyzer,
	nilness.Analyzer,
	reflectvaluecompare.Analyzer,
	scannererr.Analyzer,
	shadow.Analyzer,
	sortslice.Analyzer,
	sqlrowserr.Analyzer,
	unusedwrite.Analyzer,
}

func main() {
	// Also report a shadowed variable that isn't used after the inner
	// declaration, such as `if err := f(); err != nil` inside a function
	// with its own err.
	if err := shadow.Analyzer.Flags.Set("strict", "true"); err != nil {
		panic(err)
	}
	analyzers := slices.Concat(vetDefaults, strict)
	for _, a := range analyzers {
		skipGenerated(a)
	}
	multichecker.Main(analyzers...)
}

// skipGenerated makes a drop its diagnostics in generated files.
func skipGenerated(a *analysis.Analyzer) {
	run := a.Run
	a.Run = func(pass *analysis.Pass) (any, error) {
		generated := make(map[*token.File]bool)
		for _, f := range pass.Files {
			if ast.IsGenerated(f) {
				generated[pass.Fset.File(f.FileStart)] = true
			}
		}
		if len(generated) > 0 {
			report := pass.Report
			pass.Report = func(d analysis.Diagnostic) {
				if !generated[pass.Fset.File(d.Pos)] {
					report(d)
				}
			}
		}
		return run(pass)
	}
}
