package csvjson

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestConvert(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		comma rune
		want  string
	}{
		{
			name:  "пример из условия",
			in:    "name,age,score,active,city\nАня,30,4.5,true,\n\"Пётр, мл.\",17,NaN,false,Казань\n",
			comma: ',',
			want:  `[{"name":"Аня","age":30,"score":4.5,"active":true,"city":null},{"name":"Пётр, мл.","age":17,"score":"NaN","active":false,"city":"Казань"}]` + "\n",
		},
		{
			name: "порядок ключей как в заголовке, comma=0",
			in:   "z,b,a\n1,2,3\n",
			want: `[{"z":1,"b":2,"a":3}]` + "\n",
		},
		{
			name: "только заголовок",
			in:   "a,b\n",
			want: "[]\n",
		},
		{
			name:  "точка с запятой и пробелы в заголовке",
			in:    " id ; title \n7;Go в действии\n",
			comma: ';',
			want:  `[{"id":7,"title":"Go в действии"}]` + "\n",
		},
		{
			name: "числа и не-числа",
			in:   "v\n-12\n3.0\n1e3\n+Inf\nTrue\n0x1F\n 5\n9223372036854775808\n",
			want: `[{"v":-12},{"v":3},{"v":1000},{"v":"+Inf"},{"v":"True"},{"v":"0x1F"},{"v":" 5"},{"v":9223372036854776000}]` + "\n",
		},
		{
			name: "кавычки и переводы строк внутри ячейки",
			in:   "q\n\"он сказал \"\"привет\"\"\"\n\"две\nстроки\"\n",
			want: `[{"q":"он сказал \"привет\""},{"q":"две\nстроки"}]` + "\n",
		},
		{
			name: "без перевода строки в конце",
			in:   "a\nx",
			want: `[{"a":"x"}]` + "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := Convert(strings.NewReader(tt.in), &out, tt.comma); err != nil {
				t.Fatalf("Convert: неожиданная ошибка: %v", err)
			}
			if out.String() != tt.want {
				t.Errorf("Convert(%q)\n получено: %s\nожидалось: %s", tt.in, out.String(), tt.want)
			}
			if !json.Valid(out.Bytes()) {
				t.Errorf("результат — невалидный JSON: %s", out.String())
			}
		})
	}
}

func TestConvertErrors(t *testing.T) {
	tests := map[string]string{
		"пустой вход":           "",
		"разное число полей":    "a,b\n1,2\n3\n",
		"лишнее поле":           "a,b\n1,2,3\n",
		"дубль колонки":         "id,name,id\n1,x,2\n",
		"дубль после обрезки":   "id, id\n1,2\n",
		"пустое имя колонки":    "id,,name\n1,2,3\n",
		"незакрытая кавычка":    "a\n\"abc\n",
		"кавычка внутри ячейки": "a\nab\"c\n",
	}
	for name, in := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			err := Convert(strings.NewReader(in), &out, 0)
			if err == nil {
				t.Fatalf("Convert(%q): ожидалась ошибка, получено %q", in, out.String())
			}
			if out.Len() != 0 {
				t.Errorf("при ошибке в w ничего не должно попасть, записано %q", out.String())
			}
		})
	}
}

func TestConvertErrorLine(t *testing.T) {
	err := Convert(strings.NewReader("a,b\n1,2\n3,4\n5\n"), &bytes.Buffer{}, 0)
	if err == nil || !strings.Contains(err.Error(), "4") {
		t.Errorf("ошибка должна сообщать номер строки 4, получено: %v", err)
	}
}
