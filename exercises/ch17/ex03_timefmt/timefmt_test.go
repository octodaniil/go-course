package timefmt

import (
	"testing"
	"time"
)

var msk = time.FixedZone("MSK", 3*60*60)

func TestFormatRU(t *testing.T) {
	tests := []struct {
		in   time.Time
		want string
	}{
		{time.Date(2024, 3, 8, 9, 5, 0, 0, time.UTC), "08.03.2024 09:05"},
		{time.Date(1999, 12, 31, 23, 59, 59, 999, time.UTC), "31.12.1999 23:59"},
		{time.Date(2024, 1, 1, 0, 0, 0, 0, msk), "01.01.2024 00:00"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := FormatRU(tt.in); got != tt.want {
				t.Errorf("FormatRU(%v) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseRU(t *testing.T) {
	got, err := ParseRU("  08.03.2024 09:05 ", msk)
	if err != nil {
		t.Fatalf("ParseRU: неожиданная ошибка: %v", err)
	}
	want := time.Date(2024, 3, 8, 9, 5, 0, 0, msk)
	if !got.Equal(want) {
		t.Errorf("ParseRU = %v, ожидалось %v", got, want)
	}
	if _, off := got.Zone(); off != 3*60*60 {
		t.Errorf("ParseRU вернул время со смещением %d с, ожидалось +3ч (пояс loc)", off)
	}
	if got.UTC().Hour() != 6 {
		t.Errorf("09:05 MSK — это 06:05 UTC, получено %v", got.UTC())
	}

	for _, bad := range []string{"", "2024-03-08 09:05", "32.01.2024 10:00", "08.03.2024", "08.03.2024 25:00"} {
		if _, err := ParseRU(bad, msk); err == nil {
			t.Errorf("ParseRU(%q) должен вернуть ошибку", bad)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	orig := time.Date(2030, 7, 15, 18, 45, 0, 0, msk)
	back, err := ParseRU(FormatRU(orig), msk)
	if err != nil || !back.Equal(orig) {
		t.Errorf("ParseRU(FormatRU(t)) = %v, %v; ожидалось %v", back, err, orig)
	}
}

func TestHuman(t *testing.T) {
	tests := []struct {
		in   time.Duration
		want string
	}{
		{0, "0с"},
		{999 * time.Millisecond, "0с"},
		{1500 * time.Millisecond, "1с"},
		{45 * time.Second, "45с"},
		{90 * time.Second, "1м 30с"},
		{time.Hour, "1ч"},
		{time.Hour + 3*time.Second, "1ч 3с"},
		{3661 * time.Second, "1ч 1м 1с"},
		{26*time.Hour + 5*time.Second, "1д 2ч 5с"},
		{72 * time.Hour, "3д"},
		{-90 * time.Second, "-1м 30с"},
		{-500 * time.Millisecond, "0с"},
	}
	for _, tt := range tests {
		t.Run(tt.in.String(), func(t *testing.T) {
			if got := Human(tt.in); got != tt.want {
				t.Errorf("Human(%v) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestAge(t *testing.T) {
	d := func(y int, m time.Month, day int) time.Time { return time.Date(y, m, day, 12, 0, 0, 0, time.UTC) }
	tests := []struct {
		name       string
		birth, now time.Time
		want       int
	}{
		{"ровно в день рождения", d(1990, 5, 20), d(2024, 5, 20), 34},
		{"за день до", d(1990, 5, 20), d(2024, 5, 19), 33},
		{"месяц раньше", d(1990, 5, 20), d(2024, 4, 30), 33},
		{"месяц позже", d(1990, 5, 20), d(2024, 6, 1), 34},
		{"новорождённый", d(2024, 1, 1), d(2024, 12, 31), 0},
		{"29 февраля, 28 февраля невисокосного", d(2000, 2, 29), d(2023, 2, 28), 22},
		{"29 февраля, 1 марта невисокосного", d(2000, 2, 29), d(2023, 3, 1), 23},
		{"29 февраля, високосный", d(2000, 2, 29), d(2024, 2, 29), 24},
		{"now раньше birth", d(2024, 1, 1), d(2020, 1, 1), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Age(tt.birth, tt.now); got != tt.want {
				t.Errorf("Age(%s, %s) = %d, ожидалось %d",
					tt.birth.Format(time.DateOnly), tt.now.Format(time.DateOnly), got, tt.want)
			}
		})
	}
}
