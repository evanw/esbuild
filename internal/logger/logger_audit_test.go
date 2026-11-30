package logger_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/evanw/esbuild/internal/logger"
)

func TestClippedSourceLinePreservesUTF8(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		column int
	}{
		{"three-byte-runes", strings.Repeat("界", 20), 30},
		{"mixed-rune-widths", strings.Repeat("éé界", 20), 70},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			msg := logger.Msg{
				Kind: logger.Error,
				Data: logger.MsgData{Text: "error", Location: &logger.MsgLocation{
					Line: 1, Column: test.column, Length: 1, LineText: test.line,
				}},
			}
			text := msg.String(logger.OutputOptions{IncludeSource: true}, logger.TerminalInfo{Width: 20})
			if !utf8.ValidString(text) {
				t.Errorf("formatted message is not valid UTF-8: %q", text)
			}
		})
	}
}
