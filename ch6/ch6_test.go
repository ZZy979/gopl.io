package ch6

import (
	"testing"

	"gopl.io/testutil"
)

func TestUrlValues(t *testing.T) {
	testutil.RunTest(t, "ch6", "urlvalues", "urlvalues_output.txt")
}

func TestColoredPoint(t *testing.T) {
	testutil.RunTest(t, "ch6", "coloredpoint", "coloredpoint_output.txt")
}
