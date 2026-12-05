package js_ast

import (
	"testing"

	"github.com/evanw/esbuild/internal/ast"
)

func assertEqual(t *testing.T, a interface{}, b interface{}) {
	if a != b {
		t.Fatalf("%s != %s", a, b)
	}
}

func TestGenerateNonUniqueNameFromPath(t *testing.T) {
	assertEqual(t, GenerateNonUniqueNameFromPath("<stdin>"), "stdin")
	assertEqual(t, GenerateNonUniqueNameFromPath("foo/bar"), "bar")
	assertEqual(t, GenerateNonUniqueNameFromPath("foo/bar.js"), "bar")
	assertEqual(t, GenerateNonUniqueNameFromPath("foo/bar.min.js"), "bar_min")
	assertEqual(t, GenerateNonUniqueNameFromPath("trailing//slashes//"), "slashes")
	assertEqual(t, GenerateNonUniqueNameFromPath("path/with/spaces in name.js"), "spaces_in_name")
	assertEqual(t, GenerateNonUniqueNameFromPath("path\\on\\windows.js"), "windows")
	assertEqual(t, GenerateNonUniqueNameFromPath("node_modules/demo-pkg/index.js"), "demo_pkg")
	assertEqual(t, GenerateNonUniqueNameFromPath("node_modules\\demo-pkg\\index.js"), "demo_pkg")
	assertEqual(t, GenerateNonUniqueNameFromPath("123_invalid_identifier.js"), "invalid_identifier")
	assertEqual(t, GenerateNonUniqueNameFromPath("emoji 🍕 name.js"), "emoji_name")
}

func TestSimplifyUnusedExprKeepsObjectMethodFunctionValues(t *testing.T) {
	ctx := MakeHelperContext(func(ast.Ref) bool { return false })
	for _, kind := range []PropertyKind{PropertyMethod, PropertyGetter, PropertySetter} {
		t.Run(map[PropertyKind]string{
			PropertyMethod: "method",
			PropertyGetter: "getter",
			PropertySetter: "setter",
		}[kind], func(t *testing.T) {
			function := Expr{Data: &EFunction{}}
			expr := Expr{Data: &EObject{Properties: []Property{
				{Kind: PropertySpread, ValueOrNil: Expr{Data: &EIdentifier{}}},
				{Kind: kind, Flags: PropertyIsComputed, Key: Expr{Data: &EString{}}, ValueOrNil: function},
			}}}
			result := ctx.SimplifyUnusedExpr(expr, 0)
			object, ok := result.Data.(*EObject)
			if !ok || len(object.Properties) != 2 {
				t.Fatalf("expected object with spread and method, got %#v", result.Data)
			}
			if _, ok := object.Properties[1].ValueOrNil.Data.(*EFunction); !ok {
				t.Fatalf("method function value became %T", object.Properties[1].ValueOrNil.Data)
			}
		})
	}
}
