package database

import (
	"reflect"
	"sort"
	"testing"
)

// TestNaturalIssueOrder verifies numeric, decimal,
// negative, variant and missing issue ordering.
func TestNaturalIssueOrder(t *testing.T) {
	numbers := []string{
		"10", "2B", "", "3", "1.5",
		"2A", "11", "Annual 1", "0",
		"-1", "1", "2", "2.5",
	}

	expected := []string{
		"-1", "0", "1", "1.5",
		"2", "2A", "2B", "2.5",
		"3", "10", "11", "Annual 1", "",
	}

	sort.SliceStable(numbers, func(i, j int) bool {
		return CompareIssueNumbers(
			numbers[i], numbers[j],
		) < 0
	})

	if !reflect.DeepEqual(numbers, expected) {
		t.Fatalf("incorrect order: %v", numbers)
	}
}

// TestEquivalentIssueNumbers verifies formatting
// differences do not change numeric issue identity.
func TestEquivalentIssueNumbers(t *testing.T) {
	pairs := [][2]string{
		{"001", "1"},
		{"002A", "2a"},
		{"#12", "12"},
		{"1.50", "1.5"},
	}

	for _, pair := range pairs {
		if CompareIssueNumbers(pair[0], pair[1]) != 0 {
			t.Fatalf("unequal issue numbers: %q", pair)
		}
	}
}

// TestDecimalIssueOrder verifies decimal identifiers
// are compared numerically rather than alphabetically.
func TestDecimalIssueOrder(t *testing.T) {
	if CompareIssueNumbers("1.10", "1.2") >= 0 {
		t.Fatal("incorrect decimal ordering")
	}

	if CompareIssueNumbers("2.5", "10") >= 0 {
		t.Fatal("incorrect mixed numeric ordering")
	}
}
