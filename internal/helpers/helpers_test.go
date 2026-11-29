package helpers_test

import (
	"encoding/json"
	"testing"
	"unicode/utf8"

	"github.com/evanw/esbuild/internal/helpers"
)

func TestQuoteMalformedUTF8(t *testing.T) {
	input := string([]byte{0xFF})
	quoted := helpers.QuoteForJSON(input, false)
	if !utf8.Valid(quoted) {
		t.Fatalf("QuoteForJSON returned invalid UTF-8: % x", quoted)
	}

	var roundTrip string
	if err := json.Unmarshal(quoted, &roundTrip); err != nil {
		t.Fatalf("Could not parse quoted JSON: %v", err)
	}
	if roundTrip != "\uFFFD" {
		t.Fatalf("JSON round trip returned %q, want replacement character", roundTrip)
	}

	quotedSingle := helpers.QuoteSingle(input, false)
	if !utf8.Valid(quotedSingle) {
		t.Fatalf("QuoteSingle returned invalid UTF-8: % x", quotedSingle)
	}
}

func TestDecodeWTF8TruncatedSequence(t *testing.T) {
	for _, input := range []string{"\xC2", "\xE2\x82", "\xF0\x9F\x92"} {
		r, width := helpers.DecodeWTF8Rune(input)
		if r != utf8.RuneError || width != 1 {
			t.Errorf("DecodeWTF8Rune(% x) = (%U, %d), want (RuneError, 1)", input, r, width)
		}
	}
}
