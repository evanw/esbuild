package config

import (
	"testing"

	"github.com/evanw/esbuild/internal/helpers"
)

func TestAuditMinifiedMetafilePreservesSpacesInJSONStrings(t *testing.T) {
	path := string(helpers.QuoteForJSON("out file.js", false))
	got := MetafileFormat(MinifiedMetafile).MaybeRemoveWhitespace(path)
	if want := `"out file.js"`; got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}
