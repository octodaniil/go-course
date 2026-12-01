package jsonenum

import (
	"encoding/json"
	"slices"
	"testing"
	"time"
)

func TestPriorityString(t *testing.T) {
	tests := []struct {
		p    Priority
		want string
	}{
		{Low, "low"}, {Medium, "medium"}, {High, "high"}, {Priority(7), "Priority(7)"}, {Priority(-1), "Priority(-1)"},
	}
	for _, tt := range tests {
		if got := tt.p.String(); got != tt.want {
			t.Errorf("Priority(%d).String() = %q, ожидалось %q", int(tt.p), got, tt.want)
		}
	}
}

func TestPriorityMarshal(t *testing.T) {
	for p, want := range map[Priority]string{Low: `"low"`, Medium: `"medium"`, High: `"high"`} {
		got, err := json.Marshal(p)
		if err != nil {
			t.Errorf("json.Marshal(%d): неожиданная ошибка %v", int(p), err)
			continue
		}
		if string(got) != want {
			t.Errorf("json.Marshal(%d) = %s, ожидалось %s", int(p), got, want)
		}
	}
	if _, err := json.Marshal(Priority(42)); err == nil {
		t.Error("json.Marshal(Priority(42)) должен вернуть ошибку")
	}
}

func TestPriorityUnmarshal(t *testing.T) {
	ok := map[string]Priority{`"low"`: Low, `"Medium"`: Medium, `"HIGH"`: High}
	for in, want := range ok {
		got := Priority(-5)
		if err := json.Unmarshal([]byte(in), &got); err != nil {
			t.Errorf("Unmarshal(%s): неожиданная ошибка %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("Unmarshal(%s) = %d, ожидалось %d", in, int(got), int(want))
		}
	}
	for _, in := range []string{`"urgent"`, `2`, `null`, `{}`, `""`} {
		var p Priority
		if err := json.Unmarshal([]byte(in), &p); err == nil {
			t.Errorf("Unmarshal(%s) должен вернуть ошибку", in)
		}
	}
}

func TestDuration(t *testing.T) {
	got, err := json.Marshal(Duration{90 * time.Second})
	if err != nil || string(got) != `"1m30s"` {
		t.Errorf("Marshal(90s) = %s, %v; ожидалось \"1m30s\"", got, err)
	}

	tests := []struct {
		in   string
		want time.Duration
	}{
		{`"1m30s"`, 90 * time.Second},
		{`"250ms"`, 250 * time.Millisecond},
		{`"0s"`, 0},
		{`90`, 90 * time.Second},
		{`0.5`, 500 * time.Millisecond},
	}
	for _, tt := range tests {
		d := Duration{time.Hour}
		if err := json.Unmarshal([]byte(tt.in), &d); err != nil {
			t.Errorf("Unmarshal(%s): неожиданная ошибка %v", tt.in, err)
			continue
		}
		if d.Duration != tt.want {
			t.Errorf("Unmarshal(%s) = %v, ожидалось %v", tt.in, d.Duration, tt.want)
		}
	}
	for _, in := range []string{`"полчаса"`, `true`, `[]`, `"10"`} {
		var d Duration
		if err := json.Unmarshal([]byte(in), &d); err == nil {
			t.Errorf("Unmarshal(%s) в Duration должен вернуть ошибку", in)
		}
	}
}

func TestTaskRoundTrip(t *testing.T) {
	task := Task{Title: "deploy", Priority: High, Timeout: Duration{90 * time.Second}}
	got, err := json.Marshal(task)
	if err != nil {
		t.Fatalf("json.Marshal(Task): %v", err)
	}
	want := `{"title":"deploy","priority":"high","timeout":"1m30s"}`
	if string(got) != want {
		t.Errorf("json.Marshal(Task) = %s\nожидалось              %s", got, want)
	}

	// Указатель на Task: методы на значении тоже должны сработать.
	if got2, err := json.Marshal(&task); err != nil || string(got2) != want {
		t.Errorf("json.Marshal(&Task) = %s, %v", got2, err)
	}

	in := `{"title":"backup","priority":"Medium","timeout":30,"tags":["db","nightly"]}`
	var back Task
	if err := json.Unmarshal([]byte(in), &back); err != nil {
		t.Fatalf("json.Unmarshal(Task): %v", err)
	}
	if back.Title != "backup" || back.Priority != Medium || back.Timeout.Duration != 30*time.Second ||
		!slices.Equal(back.Tags, []string{"db", "nightly"}) {
		t.Errorf("json.Unmarshal(Task) = %+v", back)
	}

	if err := json.Unmarshal([]byte(`{"title":"x","priority":"asap"}`), &back); err == nil {
		t.Error("неизвестный приоритет внутри Task должен давать ошибку Unmarshal")
	}
}
