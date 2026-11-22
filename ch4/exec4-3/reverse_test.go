package exec4_3

import (
	"reflect"
	"testing"
)

func TestReverse(t *testing.T) {
	testCases := []struct {
		arr      [10]int
		expected [10]int
	}{
		{[...]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, [...]int{9, 8, 7, 6, 5, 4, 3, 2, 1, 0}},
		{[...]int{9, 8, 8, 7, 1, 6, 4, 3, 9, 9}, [...]int{9, 9, 3, 4, 6, 1, 7, 8, 8, 9}},
		{[10]int{}, [10]int{}},
	}
	for _, tc := range testCases {
		Reverse(&tc.arr)
		if !reflect.DeepEqual(tc.arr, tc.expected) {
			t.Errorf("got %v, want %v", tc.arr, tc.expected)
		}
	}
}
