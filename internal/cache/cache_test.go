package cache

import (
	"testing"

	"github.com/evanw/esbuild/internal/ast"
	"github.com/evanw/esbuild/internal/config"
	"github.com/evanw/esbuild/internal/js_ast"
	"github.com/evanw/esbuild/internal/js_parser"
	"github.com/evanw/esbuild/internal/js_printer"
	"github.com/evanw/esbuild/internal/logger"
	"github.com/evanw/esbuild/internal/renamer"
)

func parseAndPrintJSCache(t *testing.T, jsCache *JSCache, log logger.Log, source logger.Source, userDefines []config.DefineData) string {
	t.Helper()
	defines := config.ProcessDefines(userDefines)
	options := js_parser.OptionsFromConfig(&config.Options{Defines: &defines})
	tree, ok := jsCache.Parse(log, source, options)
	if !ok {
		t.Fatal("parse failed")
	}

	symbols := ast.NewSymbolMap(1)
	symbols.SymbolsForSource[0] = tree.Symbols
	r := renamer.NewNoOpRenamer(symbols)
	return string(js_printer.Print(tree, symbols, r, js_printer.Options{}).JS)
}

func defineNumber(name string, value float64) config.DefineData {
	return config.DefineData{
		KeyParts:   []string{name},
		DefineExpr: &config.DefineExpr{Constant: &js_ast.ENumber{Value: value}},
	}
}

func TestJSCacheDoesNotReuseASTWithDifferentDefineValues(t *testing.T) {
	cacheSet := MakeCacheSet()
	jsCache := &cacheSet.JSCache
	log := logger.NewDeferLog(logger.DeferLogNoVerboseOrDebug, nil)
	source := logger.Source{KeyPath: logger.Path{Text: "file.js", Namespace: "file"}, Contents: "console.log(FOO)"}

	if got := parseAndPrintJSCache(t, jsCache, log, source, []config.DefineData{defineNumber("FOO", 1)}); got != "console.log(1);\n" {
		t.Fatalf("first parse = %q, want console.log(1)", got)
	}
	if got := parseAndPrintJSCache(t, jsCache, log, source, []config.DefineData{defineNumber("FOO", 2)}); got != "console.log(2);\n" {
		t.Fatalf("second parse = %q, want console.log(2)", got)
	}
}

func TestJSCacheDoesNotPanicWhenDefineCountChanges(t *testing.T) {
	cacheSet := MakeCacheSet()
	jsCache := &cacheSet.JSCache
	log := logger.NewDeferLog(logger.DeferLogNoVerboseOrDebug, nil)
	source := logger.Source{KeyPath: logger.Path{Text: "file.js", Namespace: "file"}, Contents: "console.log(FOO)"}

	parseAndPrintJSCache(t, jsCache, log, source, []config.DefineData{defineNumber("FOO", 1)})
	if got := parseAndPrintJSCache(t, jsCache, log, source, []config.DefineData{
		defineNumber("FOO", 2),
		defineNumber("BAR", 3),
	}); got != "console.log(2);\n" {
		t.Fatalf("parse after changing define count = %q, want console.log(2)", got)
	}
}
