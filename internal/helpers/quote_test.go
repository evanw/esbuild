package helpers_test

import (
	"testing"

	"github.com/evanw/esbuild/internal/helpers"
)

func TestQuoteSingleEscapesSingleQuote(t *testing.T) {
	for _, asciiOnly := range []bool{false, true} {
		quoted := string(helpers.QuoteSingle("it's", asciiOnly))
		if expected := `'it\'s'`; quoted != expected {
			t.Errorf("QuoteSingle(\"it's\", %t) = %q, want %q", asciiOnly, quoted, expected)
		}
	}
}

func TestQuoteForJSONEscapesDoubleQuote(t *testing.T) {
	quoted := string(helpers.QuoteForJSON(`it's "fine"`, false))
	if expected := `"it's \"fine\""`; quoted != expected {
		t.Errorf("QuoteForJSON() = %q, want %q", quoted, expected)
	}
}
