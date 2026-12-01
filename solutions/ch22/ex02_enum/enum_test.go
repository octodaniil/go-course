package enum

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestString(t *testing.T) {
	tests := []struct {
		d    Weekday
		want string
	}{
		{Monday, "Monday"},
		{Tuesday, "Tuesday"},
		{Wednesday, "Wednesday"},
		{Thursday, "Thursday"},
		{Friday, "Friday"},
		{Saturday, "Saturday"},
		{Sunday, "Sunday"},
		{Weekday(7), "Weekday(7)"},
		{Weekday(-1), "Weekday(-1)"},
		{Weekday(100), "Weekday(100)"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.d.String(); got != tt.want {
				t.Errorf("Weekday(%d).String() = %q, ожидалось %q", int(tt.d), got, tt.want)
			}
		})
	}
}

func TestStringNoAllocs(t *testing.T) {
	var sink string
	allocs := testing.AllocsPerRun(100, func() {
		for d := Monday; d <= Sunday; d++ {
			sink = d.String()
		}
	})
	if allocs != 0 {
		t.Errorf("String() для допустимых значений: %.0f аллокаций, ожидалось 0 (верни подстроку)", allocs)
	}
	_ = sink
}

func TestParseWeekday(t *testing.T) {
	for d := Monday; d <= Sunday; d++ {
		got, err := ParseWeekday(d.String())
		if err != nil || got != d {
			t.Errorf("ParseWeekday(%q) = %v, %v; ожидалось %v, nil", d.String(), got, err, d)
		}
	}
	for _, s := range []string{"", "monday", "Funday", "Weekday(7)", "Monday "} {
		if _, err := ParseWeekday(s); !errors.Is(err, ErrUnknownWeekday) {
			t.Errorf("ParseWeekday(%q): ошибка %v, ожидалась ErrUnknownWeekday", s, err)
		}
	}
}

type Meeting struct {
	Title string  `json:"title"`
	Day   Weekday `json:"day"`
}

func TestJSON(t *testing.T) {
	data, err := json.Marshal(Meeting{Title: "Ретро", Day: Friday})
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	if want := `{"title":"Ретро","day":"Friday"}`; string(data) != want {
		t.Errorf("json.Marshal = %s, ожидалось %s (реализуй MarshalText)", data, want)
	}

	var m Meeting
	if err := json.Unmarshal([]byte(`{"title":"Планёрка","day":"Monday"}`), &m); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if m.Day != Monday {
		t.Errorf("после Unmarshal Day = %v, ожидалось Monday", m.Day)
	}

	if err := json.Unmarshal([]byte(`{"day":"Caturday"}`), &m); !errors.Is(err, ErrUnknownWeekday) {
		t.Errorf("Unmarshal неизвестного дня: %v, ожидалась ошибка с ErrUnknownWeekday", err)
	}
	if _, err := json.Marshal(Meeting{Day: Weekday(9)}); !errors.Is(err, ErrUnknownWeekday) {
		t.Errorf("Marshal Weekday(9): %v, ожидалась ошибка с ErrUnknownWeekday", err)
	}
}
