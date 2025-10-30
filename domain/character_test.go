package domain

import "testing"

func TestHitPoints(t *testing.T) {
	tests := []struct {
		name     string
		class    string
		race     string
		level    int8
		con      int8
		expected int8
	}{
		{
			name:     "Level 2 Halfling Rogue with 12 CON",
			class:    "rogue",
			race:     "halfling",
			level:    2,
			con:      12,
			expected: 15,
		},
		{
			name:     "Level 6 Hill Dwarf Barbarian with 14 CON",
			class:    "barbarian",
			race:     "hill dwarf",
			level:    6,
			con:      14,
			expected: 59,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			char := NewCharacter(tt.name, tt.race, tt.class, tt.level, 10, 10, tt.con, 10, 10, 10)

			got := char.GetHitPoints()
			if got != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, got)
			}
		})
	}
}
