package grade

import "testing"

func TestGrade(t *testing.T) {
	tests := []struct {
		score int
		want  string
	}{
		{100, "A"}, {95, "A"}, {90, "A"},
		{89, "B"}, {80, "B"},
		{79, "C"}, {70, "C"},
		{69, "D"}, {60, "D"},
		{59, "F"}, {0, "F"},
		{-1, ""}, {101, ""}, {1000, ""},
	}
	for _, tt := range tests {
		if got := Grade(tt.score); got != tt.want {
			t.Errorf("Grade(%d) = %q, ожидалось %q", tt.score, got, tt.want)
		}
	}
}

func TestSeason(t *testing.T) {
	tests := []struct {
		month int
		want  string
	}{
		{1, "зима"}, {2, "зима"}, {12, "зима"},
		{3, "весна"}, {4, "весна"}, {5, "весна"},
		{6, "лето"}, {7, "лето"}, {8, "лето"},
		{9, "осень"}, {10, "осень"}, {11, "осень"},
		{0, ""}, {13, ""}, {-3, ""},
	}
	for _, tt := range tests {
		if got := Season(tt.month); got != tt.want {
			t.Errorf("Season(%d) = %q, ожидалось %q", tt.month, got, tt.want)
		}
	}
}

func TestDaysInMonth(t *testing.T) {
	tests := []struct {
		month, year int
		want        int
	}{
		{1, 2023, 31}, {2, 2023, 28}, {2, 2024, 29},
		{2, 1900, 28}, {2, 2000, 29}, {2, 2100, 28},
		{4, 2023, 30}, {6, 2023, 30}, {9, 2023, 30}, {11, 2023, 30},
		{7, 2023, 31}, {8, 2023, 31}, {12, 2023, 31},
		{0, 2023, 0}, {13, 2023, 0},
	}
	for _, tt := range tests {
		if got := DaysInMonth(tt.month, tt.year); got != tt.want {
			t.Errorf("DaysInMonth(%d, %d) = %d, ожидалось %d", tt.month, tt.year, got, tt.want)
		}
	}
}
