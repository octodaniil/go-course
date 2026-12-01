// Упражнение 8.5 — Склад
//
// Реализуй учёт товаров на складе. Это упражнение объединяет структуры, методы, map
// (глава 6) и сортировку срезов (глава 5).
//
// Item — товар: название, цена за штуку в копейках и количество.
//
// Inventory — склад. Внутреннее устройство выбери сам (подсказка: map[string]*Item или
// map[string]Item — подумай, чем они отличаются при изменении количества). Создаётся
// конструктором NewInventory.
//
// Методы:
//   - Add(name, price, qty) error — принять товар на склад.
//     Ошибки: пустое название (ErrEmptyName), qty <= 0 или price < 0 (ErrInvalid).
//     Если товар уже есть, его количество увеличивается, а цена должна совпадать с
//     сохранённой — иначе ErrPriceMismatch (и ничего не меняется).
//   - Remove(name, qty) error — отгрузить qty штук. Ошибки: товара нет — ErrNotFound;
//     qty <= 0 — ErrInvalid; на складе меньше qty — ErrNotEnough. Если количество стало 0,
//     товар удаляется со склада полностью.
//   - Quantity(name) int — количество товара (0, если его нет).
//   - TotalValue() int64 — суммарная стоимость всех товаров (цена × количество).
//   - Items() []Item — КОПИИ всех товаров, отсортированные по названию. Изменение
//     возвращённых структур не должно менять склад.
//   - LowStock(threshold) []string — отсортированные названия товаров, которых осталось
//     меньше threshold штук.
//
// Пример:
//
//	inv := NewInventory()
//	inv.Add("молоко", 8900, 10)  // 89.00 ₽ × 10
//	inv.Add("хлеб", 4500, 3)
//	inv.Remove("молоко", 4)
//	inv.TotalValue()             // 8900*6 + 4500*3 = 66900
//	inv.LowStock(5)              // [хлеб]
//
// Подсказка: если хранишь map[string]Item (значения), то inv.items[name].Qty += qty не
// скомпилируется — перечитай раздел 6.6. С map[string]*Item это работает.
package inventory

import "errors"

// Ошибки склада.
var (
	ErrEmptyName     = errors.New("inventory: пустое название")
	ErrInvalid       = errors.New("inventory: некорректное количество или цена")
	ErrPriceMismatch = errors.New("inventory: цена не совпадает с ранее заданной")
	ErrNotFound      = errors.New("inventory: товар не найден")
	ErrNotEnough     = errors.New("inventory: недостаточно товара")
)

// Item — товар на складе.
type Item struct {
	Name  string
	Price int64 // цена за штуку в копейках
	Qty   int
}

// Inventory — склад.
type Inventory struct {
	// TODO: добавь поля
}

// NewInventory создаёт пустой склад.
func NewInventory() *Inventory {
	// TODO: реализуй
	return &Inventory{}
}

// Add принимает qty штук товара name по цене price.
func (inv *Inventory) Add(name string, price int64, qty int) error {
	// TODO: реализуй
	return nil
}

// Remove отгружает qty штук товара name.
func (inv *Inventory) Remove(name string, qty int) error {
	// TODO: реализуй
	return nil
}

// Quantity возвращает количество товара name.
func (inv *Inventory) Quantity(name string) int {
	// TODO: реализуй
	return 0
}

// TotalValue возвращает суммарную стоимость склада в копейках.
func (inv *Inventory) TotalValue() int64 {
	// TODO: реализуй
	return 0
}

// Items возвращает копии всех товаров, отсортированные по названию.
func (inv *Inventory) Items() []Item {
	// TODO: реализуй
	return nil
}

// LowStock возвращает отсортированные названия товаров, которых меньше threshold.
func (inv *Inventory) LowStock(threshold int) []string {
	// TODO: реализуй
	return nil
}
