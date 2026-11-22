package exec4_4

import (
	"slices"
	"testing"
)

func TestRotate(t *testing.T) {
	testCases := []struct {
		s        []int
		n        int
		expected []int
	}{
		{[]int{0, 1, 2, 3, 4, 5}, 2, []int{2, 3, 4, 5, 0, 1}},
		{[]int{0, 1, 2, 3, 4, 5}, 62, []int{2, 3, 4, 5, 0, 1}},
		{[]int{0, 1, 2, 3, 4, 5}, -3, []int{3, 4, 5, 0, 1, 2}},
		{[]int{0, 1, 2, 3, 4, 5}, -123, []int{3, 4, 5, 0, 1, 2}},
		{[]int{0, 1, 2, 3, 4, 5}, 0, []int{0, 1, 2, 3, 4, 5}},
		{[]int{0, 1, 2, 3, 4, 5}, 66666666, []int{0, 1, 2, 3, 4, 5}},
		{[]int{888}, 2147483647, []int{888}},
		{[]int{}, 4294967295, []int{}},
	}
	for _, tc := range testCases {
		Rotate(tc.s, tc.n)
		if !slices.Equal(tc.s, tc.expected) {
			t.Errorf("got %v, want %v", tc.s, tc.expected)
		}
	}
}
