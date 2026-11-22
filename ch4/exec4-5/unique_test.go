package exec4_5

import (
	"slices"
	"testing"
)

func TestUnique(t *testing.T) {
	testCases := []struct {
		strings  []string
		expected []string
	}{
		{[]string{"a", "b", "a", "a", "c", "c", "c", "d", "e", "d"}, []string{"a", "b", "a", "c", "d", "e", "d"}},
		{[]string{"A", "B", "C", "D"}, []string{"A", "B", "C", "D"}},
		{[]string{"$", "$", "$", "$", "$"}, []string{"$"}},
		{[]string{"###"}, []string{"###"}},
		{[]string{}, []string{}},
	}
	for _, tc := range testCases {
		if r := Unique(tc.strings); !slices.Equal(r, tc.expected) {
			t.Errorf("got %v, want %v", r, tc.expected)
		}
	}
}
