package thumbnail

import "testing"

// TestResolveWorkerCount verifies default values, supported
// concurrency settings and invalid configuration handling.
func TestResolveWorkerCount(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  int
	}{
		{"Default", "", 4},
		{"OneWorker", "1", 1},
		{"FourWorkers", "4", 4},
		{"SixWorkers", "6", 6},
		{"EightWorkers", "8", 8},
		{"ZeroWorkers", "0", 4},
		{"NegativeWorkers", "-1", 4},
		{"ExcessiveWorkers", "9", 4},
		{"InvalidValue", "abc", 4},
		{"DecimalValue", "4.5", 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveWorkerCount(tt.value)

			if got != tt.want {
				t.Fatalf(
					"resolveWorkerCount(%q) = %d; want %d",
					tt.value, got, tt.want,
				)
			}
		})
	}
}
