package js_lexer

import (
	"math"
	"testing"

	"github.com/evanw/esbuild/internal/config"
	"github.com/evanw/esbuild/internal/logger"
	"github.com/evanw/esbuild/internal/test"
)

func TestAuditNonDecimalIntegerRoundsExactValue(t *testing.T) {
	tests := []struct {
		text string
		bits uint64
	}{
		{"0x3e3886b84f6a75c", 0x438f1c435c27b53b},
		{"0x3e_3886_b84f_6a75c", 0x438f1c435c27b53b},
		{"0b1111010101110101011111110010010001010010110101111010011", 0x435eaeafe48a5af5},
		{"0o4061462114030737414", 0x4370633226063bf1},
	}

	for _, item := range tests {
		t.Run(item.text, func(t *testing.T) {
			log := logger.NewDeferLog(logger.DeferLogNoVerboseOrDebug, nil)
			lexer := NewLexer(log, test.SourceForTest(item.text), config.TSOptions{})

			if lexer.Token != TNumericLiteral {
				t.Fatalf("got token %v, want %v", lexer.Token, TNumericLiteral)
			}
			if messages := log.Done(); len(messages) > 0 {
				t.Fatalf("unexpected lexer diagnostics: %v", messages)
			}
			if actual := math.Float64bits(lexer.Number); actual != item.bits {
				t.Fatalf("got float64 bits %#x, want %#x", actual, item.bits)
			}
		})
	}
}
