// Упражнение 8.7 — Кольцевой буфер (решение)
package ringbuffer

// RingBuffer — кольцевой буфер целых чисел фиксированной ёмкости.
//
// Храним голову и количество элементов: хвост вычисляется как (head+size)%len(data).
// Так не нужен отдельный флаг «полон», чтобы отличать полный буфер от пустого
// (при head == tail это неоднозначно).
type RingBuffer struct {
	data []int // выделяется один раз в New; len(data) — ёмкость
	head int   // индекс самого старого элемента
	size int   // количество элементов
}

// New создаёт буфер ёмкости capacity (минимум 1).
func New(capacity int) *RingBuffer {
	capacity = max(capacity, 1)
	return &RingBuffer{data: make([]int, capacity)}
}

// Push добавляет v; возвращает true, если был вытеснен самый старый элемент.
func (r *RingBuffer) Push(v int) bool {
	if r.size == len(r.data) {
		// Буфер полон: пишем на место самого старого и сдвигаем голову.
		r.data[r.head] = v
		r.head = (r.head + 1) % len(r.data)
		return true
	}
	r.data[(r.head+r.size)%len(r.data)] = v // запись по индексу — без аллокаций
	r.size++
	return false
}

// Pop извлекает самый старый элемент.
func (r *RingBuffer) Pop() (int, bool) {
	if r.size == 0 {
		return 0, false
	}
	v := r.data[r.head]
	r.head = (r.head + 1) % len(r.data)
	r.size--
	return v, true
}

// Peek возвращает самый старый элемент без извлечения.
func (r *RingBuffer) Peek() (int, bool) {
	if r.size == 0 {
		return 0, false
	}
	return r.data[r.head], true
}

// Len возвращает количество элементов в буфере.
func (r *RingBuffer) Len() int { return r.size }

// Cap возвращает ёмкость буфера.
func (r *RingBuffer) Cap() int { return len(r.data) }

// Values возвращает копию элементов от самого старого к самому новому.
// Данные могут «переходить» через конец среза, поэтому копируем в два приёма.
func (r *RingBuffer) Values() []int {
	res := make([]int, 0, r.size)
	end := r.head + r.size
	if end <= len(r.data) {
		return append(res, r.data[r.head:end]...)
	}
	res = append(res, r.data[r.head:]...)
	return append(res, r.data[:end-len(r.data)]...)
}
