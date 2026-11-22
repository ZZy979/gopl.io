package exec4_4

// Rotate rotates a slice left by n elements, rotates right if n is negative.
func Rotate(s []int, n int) {
	m := len(s)
	if m == 0 {
		return
	}

	n = (n%m + m) % m // (-inf, inf) -> [0, m-1] or [-(m-1), 0] -> [0, m-1]
	if n == 0 {
		return
	}

	tmp := make([]int, n)
	copy(tmp, s[:n])
	copy(s[:m-n], s[n:])
	copy(s[m-n:], tmp)
}
