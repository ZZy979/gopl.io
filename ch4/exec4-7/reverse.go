package exec4_7

// ReverseChar reversed the characters of a []byte slice that represents a
// UTF-8-encoded string, in place.
func ReverseChar(s []byte) {
	reverse(s, 0, len(s))
	for i := len(s) - 1; i >= 0; {
		n := runeLen(s[i])
		if n > 1 {
			reverse(s, i-n+1, i+1)
		}
		i -= n
	}
}

// reverse reverses s[start:end] in place.
func reverse(s []byte, start, end int) {
	for i, j := start, end-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

// runeLen returns length of UTF-8 rune based on its first byte.
func runeLen(b byte) int {
	if b < 0x80 {
		return 1
	} else if b&0xE0 == 0xC0 {
		return 2
	} else if b&0xF0 == 0xE0 {
		return 3
	} else {
		return 4
	}
}
