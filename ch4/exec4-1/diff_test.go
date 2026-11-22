package exec4_1

import (
	"crypto/sha256"
	"testing"
)

func TestDifferentBitsCount(t *testing.T) {
	testCases := []struct {
		s1, s2   [32]byte
		expected int
	}{
		{sha256.Sum256([]byte("hello")), sha256.Sum256([]byte("Hello")), 125},
		{sha256.Sum256([]byte("hello")), sha256.Sum256([]byte("hello")), 0},
		{sha256.Sum256([]byte("")), sha256.Sum256([]byte("hello")), 139},
	}
	for _, tc := range testCases {
		if d := DifferentBitsCount(tc.s1, tc.s2); d != tc.expected {
			t.Errorf("TestDifferentBitsCount('%x', '%x') = %d; want %d)", tc.s1, tc.s2, d, tc.expected)
		}
	}
}
