package ch5

import (
	"testing"

	"gopl.io/testutil"
)

func TestFindlinks1(t *testing.T) {
	testCases := []struct {
		input  string
		output string
	}{
		{"Gumby.html", "findlinks1_output1.txt"},
		{"go.dev.html", "findlinks1_output2.txt"},
		{"gopl.io.html", "findlinks1_output3.txt"},
	}
	for _, tc := range testCases {
		testutil.RunTestWithInput(t, "ch5", "findlinks1", tc.output, tc.input)
	}
}

func TestOutline(t *testing.T) {
	testCases := []struct {
		input  string
		output string
	}{
		{"Gumby.html", "outline_output1.txt"},
		{"go.dev.html", "outline_output2.txt"},
		{"gopl.io.html", "outline_output3.txt"},
	}
	for _, tc := range testCases {
		testutil.RunTestWithInput(t, "ch5", "outline", tc.output, tc.input)
	}
}

func TestSquares(t *testing.T) {
	testutil.RunTest(t, "ch5", "squares", "squares_output.txt")
}

func TestToposort(t *testing.T) {
	testutil.RunTest(t, "ch5", "toposort", "toposort_output.txt")
}

func TestSum(t *testing.T) {
	testutil.RunTest(t, "ch5", "sum", "sum_output.txt")
}
