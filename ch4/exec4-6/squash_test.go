package exec4_6

import (
	"bytes"
	"testing"
)

func TestSquashSpace(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{"var  x    int =    0", "var x int = 0"},
		{"hello\t\t world\n\n\n!", "hello world !"},
		{"\r\n\thello    world\v\f", " hello world "},
		{"hello\u2028\u2029world", "hello world"},
		{"no-space", "no-space"},
		{" ", " "},
		{"", ""},
	}
	for _, tc := range testCases {
		if r := SquashSpace([]byte(tc.input)); !bytes.Equal(r, []byte(tc.expected)) {
			t.Errorf("got % x, want % x", r, tc.expected)
		}
	}
}
