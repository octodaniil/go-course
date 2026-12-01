// Упражнение 3.7 — Спиральная матрица
//
// Эталонное решение.
package spiral

// Spiral строит матрицу n×n, заполненную числами 1..n*n по спирали
// по часовой стрелке, начиная с левого верхнего угла.
func Spiral(n int) [][]int {
	if n <= 0 {
		return [][]int{}
	}
	m := make([][]int, n)
	for i := range m {
		m[i] = make([]int, n)
	}

	// Держим четыре границы ещё не заполненной области и «сжимаем» их
	// после прохода каждой стороны. Это надёжнее, чем считать повороты.
	top, bottom, left, right := 0, n-1, 0, n-1
	v := 1
	for top <= bottom && left <= right {
		for c := left; c <= right; c++ { // → по верхней строке
			m[top][c] = v
			v++
		}
		top++
		for r := top; r <= bottom; r++ { // ↓ по правому столбцу
			m[r][right] = v
			v++
		}
		right--
		for c := right; c >= left && top <= bottom; c-- { // ← по нижней строке
			m[bottom][c] = v
			v++
		}
		bottom--
		for r := bottom; r >= top && left <= right; r-- { // ↑ по левому столбцу
			m[r][left] = v
			v++
		}
		left++
	}
	return m
}

// Order возвращает элементы прямоугольной матрицы в порядке обхода по спирали.
func Order(m [][]int) []int {
	res := []int{}
	if len(m) == 0 || len(m[0]) == 0 {
		return res
	}
	top, bottom, left, right := 0, len(m)-1, 0, len(m[0])-1
	for top <= bottom && left <= right {
		for c := left; c <= right; c++ {
			res = append(res, m[top][c])
		}
		top++
		for r := top; r <= bottom; r++ {
			res = append(res, m[r][right])
		}
		right--
		// Дополнительные условия top <= bottom и left <= right нужны для
		// матриц из одной строки или одного столбца: без них мы прошли бы
		// по той же строке/столбцу второй раз в обратную сторону.
		for c := right; c >= left && top <= bottom; c-- {
			res = append(res, m[bottom][c])
		}
		bottom--
		for r := bottom; r >= top && left <= right; r-- {
			res = append(res, m[r][left])
		}
		left++
	}
	return res
}
