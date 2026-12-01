package compose

import "testing"

func inc(x int) int    { return x + 1 }
func double(x int) int { return x * 2 }
func square(x int) int { return x * x }

func TestCompose(t *testing.T) {
	tests := []struct {
		name string
		f    IntFunc
		x    int
		want int
	}{
		{"пусто — тождество", Compose(), 7, 7},
		{"одна функция", Compose(inc), 7, 8},
		{"inc(double(x))", Compose(inc, double), 5, 11},
		{"double(inc(x))", Compose(double, inc), 5, 12},
		{"square(inc(double(x)))", Compose(square, inc, double), 3, 49},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.f(tt.x); got != tt.want {
				t.Errorf("результат(%d) = %d, ожидалось %d", tt.x, got, tt.want)
			}
		})
	}
}

func TestPipe(t *testing.T) {
	tests := []struct {
		name string
		f    IntFunc
		x    int
		want int
	}{
		{"пусто — тождество", Pipe(), 7, 7},
		{"double, затем inc", Pipe(double, inc), 5, 11},
		{"inc, затем double", Pipe(inc, double), 5, 12},
		{"double, inc, square", Pipe(double, inc, square), 3, 49},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.f(tt.x); got != tt.want {
				t.Errorf("результат(%d) = %d, ожидалось %d", tt.x, got, tt.want)
			}
		})
	}
}

func TestComposeDoesNotAlias(t *testing.T) {
	// Изменение исходного среза после создания композиции не должно
	// влиять на уже созданную функцию.
	fs := []IntFunc{inc, double}
	c := Compose(fs...)
	fs[0] = square
	if got := c(5); got != 11 {
		t.Errorf("после изменения исходного среза c(5) = %d, ожидалось 11", got)
	}
}

func TestPartial(t *testing.T) {
	sub := func(a, b int) int { return a - b }
	from10 := Partial(sub, 10)
	if got := from10(3); got != 7 {
		t.Errorf("Partial(sub, 10)(3) = %d, ожидалось 7", got)
	}
	if got := from10(-5); got != 15 {
		t.Errorf("Partial(sub, 10)(-5) = %d, ожидалось 15", got)
	}
}

func TestCurry(t *testing.T) {
	sub := func(a, b int) int { return a - b }
	c := Curry(sub)
	if got := c(10)(3); got != 7 {
		t.Errorf("Curry(sub)(10)(3) = %d, ожидалось 7", got)
	}
	minus1 := Curry(sub)(1)
	if got := minus1(4); got != -3 {
		t.Errorf("Curry(sub)(1)(4) = %d, ожидалось -3", got)
	}
}

func TestFlip(t *testing.T) {
	sub := func(a, b int) int { return a - b }
	if got := Flip(sub)(10, 3); got != -7 {
		t.Errorf("Flip(sub)(10, 3) = %d, ожидалось -7", got)
	}
}
