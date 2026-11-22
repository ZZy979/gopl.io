package exec4_6

import (
	"unicode"
	"unicode/utf8"
)

// SquashSpace squashes each run of adjacent Unicode spaces in a UTF-8-encoded []byte slice
// into a single ASCII space.
func SquashSpace(s []byte) []byte {
	j := 0
	inSpace := false
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRune(s[i:])
		if unicode.IsSpace(r) {
			if !inSpace {
				s[j] = ' '
				j += 1
			}
			inSpace = true
		} else {
			copy(s[j:j+size], s[i:i+size])
			j += size
			inSpace = false
		}
		i += size
	}
	return s[:j]
}
