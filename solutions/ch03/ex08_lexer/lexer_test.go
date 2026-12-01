package lexer

import (
	"slices"
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"выражение со скобками", "x1 + 2*(y - 3.5)", []string{"x1", "+", "2", "*", "(", "y", "-", "3.5", ")"}},
		{"кириллица и >=", "цена>=100", []string{"цена", ">=", "100"}},
		{"одиночные = и !", "a = !b", []string{"a", "=", "!", "b"}},
		{"все двухсимвольные", "a==b!=c<=d>=e", []string{"a", "==", "b", "!=", "c", "<=", "d", ">=", "e"}},
		{"все односимвольные", "+-*/%()=<>!", []string{"+", "-", "*", "/", "%", "(", ")", "=", "<", ">", "!"}},
		{"знак перед числом", "x=-1", []string{"x", "=", "-", "1"}},
		{"подчёркивание и цифры", "_tmp2 _ a_b", []string{"_tmp2", "_", "a_b"}},
		{"число и идентификатор слитно", "2x", []string{"2", "x"}},
		{"табы и переводы строк", "a\t+\nb", []string{"a", "+", "b"}},
		{"дробное число", "0.25*4", []string{"0.25", "*", "4"}},
		{"< перед пробелом и =", "a < = b", []string{"a", "<", "=", "b"}},
		{"оператор в конце", "a>", []string{"a", ">"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Tokenize(tt.in)
			if err != nil {
				t.Fatalf("Tokenize(%q) вернула ошибку %v, ожидалось %q", tt.in, err, tt.want)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("Tokenize(%q) = %q, ожидалось %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestTokenizeEmpty(t *testing.T) {
	for _, in := range []string{"", "   ", "\t\n"} {
		got, err := Tokenize(in)
		if err != nil || len(got) != 0 {
			t.Errorf("Tokenize(%q) = (%q, %v), ожидался пустой результат без ошибки", in, got, err)
		}
	}
}

func TestTokenizeErrors(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		wantErr string
	}{
		{"лишняя точка", "1.2.3", "неожиданный символ '.' в позиции 3"},
		{"точка в конце числа", "5.", "неожиданный символ '.' в позиции 1"},
		{"доллар", "a $ b", "неожиданный символ '$' в позиции 2"},
		{"позиция в рунах, не в байтах", "цена # 1", "неожиданный символ '#' в позиции 5"},
		{"запятая", "f(a,b)", "неожиданный символ ',' в позиции 3"},
		{"точка в начале", ".5", "неожиданный символ '.' в позиции 0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Tokenize(tt.in)
			if err == nil {
				t.Fatalf("Tokenize(%q) = %q без ошибки, ожидалась ошибка %q", tt.in, got, tt.wantErr)
			}
			if err.Error() != tt.wantErr {
				t.Errorf("Tokenize(%q): ошибка %q, ожидалось %q", tt.in, err.Error(), tt.wantErr)
			}
			if got != nil {
				t.Errorf("Tokenize(%q): при ошибке токены должны быть nil, получено %q", tt.in, got)
			}
		})
	}
}
