package css_ast

import (
	"testing"

	"github.com/evanw/esbuild/internal/css_lexer"
)

func TestNamespacedNameEquality(t *testing.T) {
	prefixA := NameToken{Text: "svg", Kind: css_lexer.TIdent}
	prefixB := NameToken{Text: "foo", Kind: css_lexer.TIdent}
	name := NameToken{Text: "svg", Kind: css_lexer.TIdent}

	a := NamespacedName{NamespacePrefix: &prefixA, Name: name}
	b := NamespacedName{NamespacePrefix: &prefixB, Name: name}
	if a.Equal(b) || b.Equal(a) {
		t.Fatal("namespaced names with different prefixes must not compare equal")
	}
	if !a.Equal(a) || !b.Equal(b) {
		t.Fatal("a namespaced name must compare equal to itself")
	}
}
