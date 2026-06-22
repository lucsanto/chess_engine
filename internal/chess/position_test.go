package chess

import "testing"

func TestParsePosition(t *testing.T) {
	tests := []struct {
		name     string
		notation string
		expected Position
	}{
		{
			name:     "e2",
			notation: "e2",
			expected: Position{Row: 6, Col: 4},
		},
		{
			name:     "a8",
			notation: "a8",
			expected: Position{Row: 0, Col: 0},
		},
		{
			name:     "h1",
			notation: "h1",
			expected: Position{Row: 7, Col: 7},
		},
		{
			name:     "uppercase",
			notation: "E4",
			expected: Position{Row: 4, Col: 4},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			position, err := ParsePosition(test.notation)

			if err != nil {
				t.Fatalf(
					"ParsePosition(%q) returned an unexpected error: %v",
					test.notation,
					err,
				)
			}

			if !position.Equals(test.expected) {
				t.Errorf(
					"expected %+v, got %+v",
					test.expected,
					position,
				)
			}
		})
	}
}

func TestParsePositionRejectsInvalidNotation(t *testing.T) {
	tests := []string{
		"",
		"e",
		"e22",
		"i2",
		"a0",
		"a9",
		"22",
	}

	for _, notation := range tests {
		t.Run(notation, func(t *testing.T) {
			_, err := ParsePosition(notation)

			if err == nil {
				t.Errorf(
					"expected invalid square %q to return an error",
					notation,
				)
			}
		})
	}
}
