package renamer_test

import (
	"testing"

	"github.com/evanw/esbuild/internal/ast"
	"github.com/evanw/esbuild/internal/js_lexer"
	"github.com/evanw/esbuild/internal/renamer"
	"github.com/evanw/esbuild/pkg/api"
)

func TestMinifyRenamerDoesNotUseStrictReservedWordsForLabels(t *testing.T) {
	const reservedWord = "let"
	minifier := ast.DefaultNameMinifierJS

	// Find the slot that receives the strict-mode reserved word when only
	// keywords are skipped.
	var labelSlot uint32
	nextName := 0
	for ; labelSlot < 100_000; labelSlot++ {
		name := minifier.NumberToMinifiedName(nextName)
		nextName++
		for js_lexer.Keywords[name] != 0 {
			name = minifier.NumberToMinifiedName(nextName)
			nextName++
		}
		if name == reservedWord {
			break
		}
	}
	if labelSlot == 100_000 {
		t.Fatal("could not find the expected minified name")
	}

	ref := ast.Ref{SourceIndex: 0, InnerIndex: 0}
	symbols := ast.SymbolMap{SymbolsForSource: [][]ast.Symbol{{{
		OriginalName:    "label",
		Link:            ast.InvalidRef,
		NestedScopeSlot: ast.MakeIndex32(labelSlot),
		Kind:            ast.SymbolLabel,
	}}}}
	reservedNames := renamer.ComputeReservedNames(nil, symbols)
	if reservedNames[reservedWord] == 0 {
		t.Fatalf("expected %q to be a reserved name", reservedWord)
	}

	slotCounts := ast.SlotCounts{}
	slotCounts[ast.SlotLabel] = labelSlot + 1
	r := renamer.NewMinifyRenamer(symbols, slotCounts, reservedNames)
	r.AssignNamesByFrequency(&minifier)
	name := r.NameForSymbol(ref)
	if reservedNames[name] != 0 {
		t.Fatalf("minifier assigned reserved label name %q", name)
	}

	output := `"use strict";` + name + `:;`
	result := api.Transform(output, api.TransformOptions{Loader: api.LoaderJS})
	if len(result.Errors) > 0 {
		t.Fatalf("minified output does not parse: %s", result.Errors[0].Text)
	}
}
