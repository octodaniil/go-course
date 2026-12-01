package marshal

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

type Address struct {
	City string `json:"city"`
	Zip  string `json:"zip,omitempty"`
}

type Status int

type User struct {
	ID       int64             `json:"id"`
	Name     string            `json:"name"`
	Email    string            `json:"email,omitempty"`
	Age      uint8             `json:"age,omitempty"`
	Admin    bool              `json:"admin"`
	Score    float64           `json:"score"`
	Tags     []string          `json:"tags"`
	Meta     map[string]any    `json:"meta,omitempty"`
	Address  *Address          `json:"address"`
	Home     Address           `json:"home"`
	Password string            `json:"-"`
	secret   string            // неэкспортируемое — пропускается
	NoTag    int               // без тега — имя поля
	Status   Status            `json:"status"`
	Limits   map[string]int    `json:"limits"`
	Matrix   [2][2]int         `json:"matrix"`
	Any      any               `json:"any"`
	Ratio    float32           `json:"ratio"`
	Labels   map[string]string `json:"labels,omitempty"`
}

func check(t *testing.T, name string, v any) {
	t.Helper()
	want, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("%s: encoding/json не смог закодировать эталон: %v", name, err)
	}
	got, err := Marshal(v)
	if err != nil {
		t.Errorf("%s: Marshal(%#v) вернул ошибку %v, ожидалось %s", name, v, err, want)
		return
	}
	if string(got) != string(want) {
		t.Errorf("%s:\nMarshal       = %s\nencoding/json = %s", name, got, want)
	}
}

func TestScalars(t *testing.T) {
	tests := []struct {
		name string
		v    any
	}{
		{"nil", nil},
		{"true", true},
		{"false", false},
		{"int", 42},
		{"отрицательный int8", int8(-128)},
		{"uint64 max", uint64(math.MaxUint64)},
		{"именованный int", Status(3)},
		{"float целое", 3.0},
		{"float дробное", -0.25},
		{"float большое", 1e21},
		{"float маленькое", 1e-7},
		{"float32", float32(0.1)},
		{"строка", "привет, мир"},
		{"кавычки и слеши", `say "hi" \ bye`},
		{"управляющие", "a\nb\tc\rd\x01e\x1f"},
		{"html-символы", "<b>Tom & Jerry</b>"},
		{"U+2028", "строка\u2028разделитель"},
		{"пустая строка", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { check(t, tt.name, tt.v) })
	}
}

func TestComposite(t *testing.T) {
	var nilSlice []int
	var nilMap map[string]int
	var nilPtr *Address
	tests := []struct {
		name string
		v    any
	}{
		{"срез", []int{1, 2, 3}},
		{"пустой срез", []string{}},
		{"nil-срез", nilSlice},
		{"[]byte — base64", []byte("hello")},
		{"массив", [3]bool{true, false, true}},
		{"map — ключи отсортированы", map[string]int{"b": 2, "a": 1, "c": 3, "aa": 0}},
		{"nil-map", nilMap},
		{"указатель на структуру", &Address{City: "Казань"}},
		{"nil-указатель", nilPtr},
		{"срез интерфейсов", []any{1, "два", nil, 3.5, []int{4}}},
		{"вложенные map", map[string]any{"x": map[string]any{"y": []any{true, nil}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { check(t, tt.name, tt.v) })
	}
}

func TestStruct(t *testing.T) {
	full := User{
		ID: 7, Name: "Аня", Email: "anya@example.com", Age: 30, Admin: true, Score: 99.5,
		Tags: []string{"go", "sql"}, Meta: map[string]any{"z": 1, "a": "x"},
		Address: &Address{City: "Казань", Zip: "420000"}, Home: Address{City: "Москва"},
		Password: "qwerty", secret: "s", NoTag: 5, Status: 2,
		Limits: map[string]int{"rps": 100}, Matrix: [2][2]int{{1, 2}, {3, 4}},
		Any: []any{"a", 1}, Ratio: 0.5, Labels: map[string]string{"env": "prod"},
	}
	check(t, "заполненная структура", full)
	check(t, "нулевая структура (omitempty, nil, пустые значения)", User{})
	check(t, "указатель на структуру", &full)
	check(t, "структура в срезе", []User{{ID: 1}, {ID: 2, Tags: []string{}}})
	check(t, "анонимная структура", struct {
		A int    `json:"a,omitempty"`
		B string `json:"b"`
	}{B: "x"})
}

func TestUnsupported(t *testing.T) {
	tests := []struct {
		name string
		v    any
	}{
		{"канал", make(chan int)},
		{"функция", func() {}},
		{"комплексное", complex(1, 2)},
		{"map с int-ключами", map[int]string{1: "a"}},
		{"NaN", math.NaN()},
		{"+Inf", math.Inf(1)},
		{"канал внутри структуры", struct{ C chan int }{make(chan int)}},
		{"функция в срезе", []any{1, func() {}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Marshal(tt.v)
			if !errors.Is(err, ErrUnsupported) {
				t.Errorf("Marshal(%s) = %s, %v; ожидалась ошибка с ErrUnsupported", tt.name, got, err)
			}
		})
	}
}
