package palindrome

import "testing"

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"", true},
		{"a", true},
		{"!!! ...", true},
		{"Анна", true},
		{"А роза упала на лапу Азора", true},
		{"A man, a plan, a canal: Panama", true},
		{"12321", true},
		{"1231", false},
		{"привет", false},
		{"ab", false},
		{"Was it a car or a cat I saw?", true},
		{"日本日", true},
		{"Ёж жё", true},
		{"абвба!", true},
		{"абвгба", false},
		{"race a car", false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := IsPalindrome(tt.in); got != tt.want {
				t.Errorf("IsPalindrome(%q) = %v, ожидалось %v", tt.in, got, tt.want)
			}
		})
	}
}
