package registrations

import "testing"

func TestNormalizeMobile(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"09195880123", "+989195880123"},
		{"989195880123", "+989195880123"},
		{"00989195880123", "+989195880123"},
		{"+989195880123", "+989195880123"},
	}

	for _, test := range tests {
		result := NormalizeMobile(test.input)

		if result != test.expected {
			t.Errorf("got %s, want %s", result, test.expected)
		}
	}
}