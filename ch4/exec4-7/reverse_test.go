package exec4_7

import "testing"

func TestReverseChar(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{"Hello, world!", "!dlrow ,olleH"},
		{"Hællå, wørld!", "!dlrøw ,ållæH"},
		{"你好世界", "界世好你"},
		{"Hello世界", "界世olleH"},
		{"🙂a🙃b", "b🙃a🙂"},
		{"", ""},
	}
	for _, tc := range testCases {
		s := []byte(tc.input)
		ReverseChar(s)
		if string(s) != tc.expected {
			t.Errorf("got %q, want %q", string(s), tc.expected)
		}
	}
}
