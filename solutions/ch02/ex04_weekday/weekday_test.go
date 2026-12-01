package weekday

import "testing"

func TestConstants(t *testing.T) {
	days := []Weekday{Sunday, Monday, Tuesday, Wednesday, Thursday, Friday, Saturday}
	for i, d := range days {
		if int(d) != i {
			t.Errorf("день #%d имеет значение %d, ожидалось %d (используй iota)", i, d, i)
		}
	}
	if DaysInWeek != 7 {
		t.Errorf("DaysInWeek = %d, ожидалось 7", DaysInWeek)
	}
}

func TestName(t *testing.T) {
	tests := []struct {
		d    Weekday
		want string
	}{
		{Sunday, "воскресенье"},
		{Monday, "понедельник"},
		{Tuesday, "вторник"},
		{Wednesday, "среда"},
		{Thursday, "четверг"},
		{Friday, "пятница"},
		{Saturday, "суббота"},
		{Weekday(7), "неизвестно"},
		{Weekday(-1), "неизвестно"},
	}
	for _, tt := range tests {
		if got := Name(tt.d); got != tt.want {
			t.Errorf("Name(%d) = %q, ожидалось %q", tt.d, got, tt.want)
		}
	}
}

func TestIsWeekend(t *testing.T) {
	// Срез, а не map: в заготовке все константы равны 0, и map-литерал
	// с одинаковыми ключами не скомпилировался бы.
	tests := []struct {
		d    Weekday
		want bool
	}{
		{Sunday, true}, {Monday, false}, {Tuesday, false}, {Wednesday, false},
		{Thursday, false}, {Friday, false}, {Saturday, true},
	}
	for i, tt := range tests {
		if got := IsWeekend(tt.d); got != tt.want {
			t.Errorf("IsWeekend(день #%d) = %v, ожидалось %v", i, got, tt.want)
		}
	}
}

func TestAdd(t *testing.T) {
	tests := []struct {
		d    Weekday
		n    int
		want Weekday
	}{
		{Monday, 1, Tuesday},
		{Saturday, 1, Sunday},
		{Wednesday, 7, Wednesday},
		{Monday, 100, Wednesday},
		{Monday, -1, Sunday},
		{Sunday, -1, Saturday},
		{Friday, -15, Thursday},
		{Thursday, 0, Thursday},
	}
	for _, tt := range tests {
		if got := Add(tt.d, tt.n); got != tt.want {
			t.Errorf("Add(%d, %d) = %d, ожидалось %d", tt.d, tt.n, got, tt.want)
		}
	}
}
