package archive

import "strings"

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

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
