// Упражнение 5.6 — Матрицы (решение)
package matrix

// New создаёт нулевую матрицу rows×cols.
//
// Все данные выделяются одним куском (rows*cols), а строки — окна в него.
// Это одна аллокация вместо rows+1 и лучшая локальность в кеше процессора.
// Трёхиндексный срез ограничивает ёмкость каждой строки, чтобы append к строке
// не мог залезть в следующую.
func New(rows, cols int) [][]int {
	if rows <= 0 || cols <= 0 {
		return nil
	}
	data := make([]int, rows*cols)
	m := make([][]int, rows)
	for i := range m {
		m[i] = data[i*cols : (i+1)*cols : (i+1)*cols]
	}
	return m
}

// Transpose возвращает транспонированную копию m.
func Transpose(m [][]int) [][]int {
	if len(m) == 0 || len(m[0]) == 0 {
		return nil
	}
	rows, cols := len(m), len(m[0])
	res := New(cols, rows)
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			res[j][i] = m[i][j]
		}
	}
	return res
}

// Multiply перемножает матрицы a (R×K) и b (K×C).
func Multiply(a, b [][]int) ([][]int, bool) {
	if len(a) == 0 || len(b) == 0 || len(a[0]) != len(b) || len(b[0]) == 0 {
		return nil, false
	}
	r, k, c := len(a), len(b), len(b[0])
	res := New(r, c)
	for i := 0; i < r; i++ {
		for j := 0; j < c; j++ {
			sum := 0
			for x := 0; x < k; x++ {
				sum += a[i][x] * b[x][j]
			}
			res[i][j] = sum
		}
	}
	return res, true
}
