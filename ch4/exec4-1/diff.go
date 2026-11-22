package exec4_1

// pc[i] is the population count of i.
var pc [256]byte

func init() {
	for i := range pc {
		pc[i] = pc[i/2] + byte(i&1)
	}
}

// DifferentBitsCount counts the number of bits that are different in two SHA256 hashes.
func DifferentBitsCount(s1 [32]byte, s2 [32]byte) int {
	diff := 0
	for i := 0; i < 32; i++ {
		diff += int(pc[s1[i]^s2[i]])
	}
	return diff
}
