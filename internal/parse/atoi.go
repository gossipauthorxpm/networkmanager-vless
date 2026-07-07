package parse

import "strconv"

// AtoiSafe parses a base-10 integer string.
func AtoiSafe(s string) (int, error) {
	return strconv.Atoi(s)
}
