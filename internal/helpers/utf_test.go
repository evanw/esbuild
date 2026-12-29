package helpers_test

import (
	"testing"
	"time"
	"unicode/utf8"

	"github.com/evanw/esbuild/internal/helpers"
)

func TestDecodeWTF8RuneTruncatedSequence(t *testing.T) {
	// Truncated multi-byte sequences must consume one byte like utf8.DecodeRuneInString
	// does, otherwise callers that loop using the returned width never make progress
	for _, s := range []string{
		"\xc2",
		"\xe0",
		"\xe0\xa0",
		"\xf0",
		"\xf0\x9f",
		"\xf0\x9f\x98",
	} {
		r, width := helpers.DecodeWTF8Rune(s)
		if r != utf8.RuneError || width != 1 {
			t.Errorf("DecodeWTF8Rune(%q) = (%U, %d), want (%U, 1)", s, r, width, utf8.RuneError)
		}
	}
}

func TestDecodeWTF8RuneCompleteSequences(t *testing.T) {
	tests := []struct {
		s     string
		want  rune
		width int
	}{
		{"", utf8.RuneError, 0},
		{"a", 'a', 1},
		{"\xc2\xa2", 0x00A2, 2},
		{"\xe2\x82\xac", 0x20AC, 3},
		{"\xf0\x9f\x98\x80", 0x1F600, 4},
		{"\xed\xa0\x80", 0xD800, 3}, // Lone surrogates are valid WTF-8
		{"\xc0\x80", utf8.RuneError, 1},
		{"\xff", utf8.RuneError, 1},
	}
	for _, tt := range tests {
		r, width := helpers.DecodeWTF8Rune(tt.s)
		if r != tt.want || width != tt.width {
			t.Errorf("DecodeWTF8Rune(%q) = (%U, %d), want (%U, %d)", tt.s, r, width, tt.want, tt.width)
		}
	}
}

func TestQuoteTerminatesOnTruncatedSequence(t *testing.T) {
	// Regression test: quoting a truncated UTF-8 sequence used to loop forever
	// because the decoded width was zero
	done := make(chan string, 1)
	go func() {
		done <- string(helpers.QuoteForJSON("a\xc2", true))
	}()
	select {
	case got := <-done:
		if want := `"a\uFFFD"`; got != want {
			t.Errorf("QuoteForJSON = %q, want %q", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("QuoteForJSON did not terminate on a truncated UTF-8 sequence")
	}
}
