package sourcemap

import "testing"

func TestDecodeVLQUTF16RejectsNonASCII(t *testing.T) {
	for _, input := range [][]uint16{
		{0x0141},         // U+0141 has the same low byte as ASCII 'A'
		{'g', 0x0141},    // A non-ASCII continuation digit must also be rejected
		{0xD83D, 0xDE00}, // U+1F600 is represented as a surrogate pair
	} {
		if value, consumed, ok := DecodeVLQUTF16(input); ok {
			t.Errorf("unexpectedly decoded %04X as a VLQ digit: value=%d consumed=%d", input, value, consumed)
		}
	}
}

func TestDecodeVLQUTF16RoundTrip(t *testing.T) {
	for _, want := range []int{-123456, -16, -1, 0, 1, 15, 123456} {
		encoded := encodeVLQ(nil, want)
		input := make([]uint16, len(encoded))
		for i, c := range encoded {
			input[i] = uint16(c)
		}
		got, consumed, ok := DecodeVLQUTF16(input)
		if !ok || consumed != len(input) || int(got) != want {
			t.Errorf("DecodeVLQUTF16(%q) = (%d, %d, %t), want (%d, %d, true)", encoded, got, consumed, ok, want, len(input))
		}
	}
}
