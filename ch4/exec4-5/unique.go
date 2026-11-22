package exec4_5

// Unique eliminates adjacent duplicates in a string slice in place.
func Unique(strings []string) []string {
	if len(strings) == 0 {
		return strings
	}

	j := 1
	for i := 1; i < len(strings); i++ {
		if strings[i] != strings[i-1] {
			if j != i {
				strings[j] = strings[i]
			}
			j++
		}
	}
	return strings[:j]
}
