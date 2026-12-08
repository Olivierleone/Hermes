package archive

import "strings"

// isDigit reports whether a byte represents an ASCII decimal digit.
func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// naturalLess compares two names using case-insensitive natural order.
//
// Consecutive numeric sequences are compared by their numeric
// magnitude rather than ordinary alphabetical ordering.
// This ensures page2.jpg appears before page10.jpg.
//
// Leading zeros are ignored during numeric comparison. Numeric
// strings are compared without integer conversion to avoid overflow.
func naturalLess(a, b string) bool {
	a = strings.ToLower(a)
	b = strings.ToLower(b)

	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if isDigit(a[i]) && isDigit(b[j]) {
			startI, startJ := i, j

			for i < len(a) && isDigit(a[i]) {
				i++
			}

			for j < len(b) && isDigit(b[j]) {
				j++
			}

			numA := strings.TrimLeft(a[startI:i], "0")
			numB := strings.TrimLeft(b[startJ:j], "0")

			if len(numA) != len(numB) {
				return len(numA) < len(numB)
			}

			if numA != numB {
				return numA < numB
			}

			continue
		}

		if a[i] != b[j] {
			return a[i] < b[j]
		}

		i++
		j++
	}

	return len(a)-i < len(b)-j
}
