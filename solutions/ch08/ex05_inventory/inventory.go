// Упражнение 8.5 — Склад (решение)
package inventory

import (
	"errors"
	"slices"
	"strings"
)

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
//
// Храним указатели *Item: тогда количество можно менять «на месте»
// (inv.items[name].Qty += qty). С map[string]Item пришлось бы читать копию,
// менять её и записывать обратно — элемент map неадресуем.
type Inventory struct {
	items map[string]*Item
}

// NewInventory создаёт пустой склад. Конструктор нужен, чтобы инициализировать
// map: запись в nil map вызвала бы панику.
func NewInventory() *Inventory {
	return &Inventory{items: make(map[string]*Item)}
}

// Add принимает qty штук товара name по цене price.
func (inv *Inventory) Add(name string, price int64, qty int) error {
	if name == "" {
		return ErrEmptyName
	}
	if qty <= 0 || price < 0 {
		return ErrInvalid
	}
	if it, ok := inv.items[name]; ok {
		if it.Price != price {
			return ErrPriceMismatch
		}
		it.Qty += qty // меняем структуру через указатель
		return nil
	}
	inv.items[name] = &Item{Name: name, Price: price, Qty: qty}
	return nil
}

// Remove отгружает qty штук товара name.
func (inv *Inventory) Remove(name string, qty int) error {
	it, ok := inv.items[name]
	if !ok {
		return ErrNotFound
	}
	if qty <= 0 {
		return ErrInvalid
	}
	if it.Qty < qty {
		return ErrNotEnough
	}
	it.Qty -= qty
	if it.Qty == 0 {
		delete(inv.items, name)
	}
	return nil
}

// Quantity возвращает количество товара name.
func (inv *Inventory) Quantity(name string) int {
	if it, ok := inv.items[name]; ok {
		return it.Qty
	}
	return 0 // для отсутствующего ключа inv.items[name] — nil, обращаться к полю нельзя
}

// TotalValue возвращает суммарную стоимость склада в копейках.
func (inv *Inventory) TotalValue() int64 {
	var total int64
	for _, it := range inv.items {
		total += it.Price * int64(it.Qty)
	}
	return total
}

// Items возвращает копии всех товаров, отсортированные по названию.
func (inv *Inventory) Items() []Item {
	res := make([]Item, 0, len(inv.items))
	for _, it := range inv.items {
		res = append(res, *it) // *it — копия структуры, а не указатель на внутренние данные
	}
	slices.SortFunc(res, func(a, b Item) int { return strings.Compare(a.Name, b.Name) })
	return res
}

// LowStock возвращает отсортированные названия товаров, которых меньше threshold.
func (inv *Inventory) LowStock(threshold int) []string {
	var res []string
	for name, it := range inv.items {
		if it.Qty < threshold {
			res = append(res, name)
		}
	}
	slices.Sort(res) // порядок обхода map случаен
	return res
}
