package ch4

import (
	"testing"

	"gopl.io/testutil"
)

func TestSha256(t *testing.T) {
	testutil.RunTest(t, "ch4", "sha256", "sha256_output.txt")
}

func TestExec4_2(t *testing.T) {
	testCases := []struct {
		input  string
		args   []string
		output string
	}{
		{"to-be-or-not-to-be.txt", []string{"-s", "256"}, "exec4-2_output1_256.txt"},
		{"to-be-or-not-to-be.txt", []string{"-s", "384"}, "exec4-2_output1_384.txt"},
		{"to-be-or-not-to-be.txt", []string{"-s", "512"}, "exec4-2_output1_512.txt"},
		{"the-summer-day.txt", []string{}, "exec4-2_output2_256.txt"},
	}
	for _, tc := range testCases {
		testutil.RunTestWithInput(t, "ch4", "exec4-2", tc.output, tc.input, tc.args...)
	}
}

func TestRev(t *testing.T) {
	testutil.RunTestWithInput(t, "ch4", "rev", "rev_output.txt", "rev_input.txt")
}

func TestAppend(t *testing.T) {
	testutil.RunTest(t, "ch4", "append", "append_output.txt")
}

func TestNonempty(t *testing.T) {
	testutil.RunTest(t, "ch4", "nonempty", "nonempty_output.txt")
}

func TestDedup(t *testing.T) {
	testutil.RunTestWithInput(t, "ch4", "dedup", "dedup_output.txt", "fruits.txt")
}

func TestCharcount(t *testing.T) {
	testCases := []struct {
		input  string
		output string
	}{
		{"charcount_input.txt", "charcount_output.txt"},
		{"Alice's Adventures in Wonderland.txt", "charcount_output_alice.txt"},
		{"employee.ser", "charcount_output_invalid.txt"},
	}
	for _, tc := range testCases {
		c := testutil.TestCase{
			Program:    &testutil.Program{"ch4", "charcount"},
			OutputFile: tc.output, InputFile: tc.input, SortLines: true,
		}
		c.Run(t)
	}
}

func TestExec4_8(t *testing.T) {
	testCases := []struct {
		input  string
		output string
	}{
		{"charcount_input.txt", "exec4-8_output.txt"},
		{"Alice's Adventures in Wonderland.txt", "exec4-8_output_alice.txt"},
	}
	for _, tc := range testCases {
		c := testutil.TestCase{
			Program:    &testutil.Program{"ch4", "exec4-8"},
			OutputFile: tc.output, InputFile: tc.input, SortLines: true,
		}
		c.Run(t)
	}
}

func TestExec4_9(t *testing.T) {
	testCases := []struct {
		input  string
		output string
	}{
		{"fruits.txt", "exec4-9_output1.txt"},
		{"the-summer-day.txt", "exec4-9_output2.txt"},
	}
	for _, tc := range testCases {
		c := testutil.TestCase{
			Program:    &testutil.Program{"ch4", "exec4-9"},
			OutputFile: tc.output, InputFile: tc.input, SortLines: true,
		}
		c.Run(t)
	}
}

func TestEmbed(t *testing.T) {
	testutil.RunTest(t, "ch4", "embed", "embed_output.txt")
}

func TestMovie(t *testing.T) {
	testutil.RunTest(t, "ch4", "movie", "movie_output.txt")
}

func TestXkcdSearch(t *testing.T) {
	testutil.RunTest(t, "ch4", "xkcd", "xkcd_search_output.txt",
		"-i", "ch4/testdata/xkcd.jsonl", "barrel")
}

func TestAutoescape(t *testing.T) {
	testutil.RunTest(t, "ch4", "autoescape", "autoescape.html")
}
