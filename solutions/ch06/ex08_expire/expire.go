// Упражнение 6.8 — Кэш с истечением срока (решение)
package expire

import (
	"slices"
)

// Expire удаляет просроченные записи и возвращает их ключи по алфавиту.
func Expire(cache map[string]int64, now int64) []string {
	var gone []string
	for k, deadline := range cache {
		if deadline <= now {
			// Удаление во время range разрешено спецификацией: удалённые
			// элементы, до которых обход ещё не дошёл, просто не будут выданы.
			delete(cache, k)
			gone = append(gone, k)
		}
	}
	// Порядок обхода map случаен — сортируем для детерминированного результата.
	slices.Sort(gone)
	return gone
}

// Compact возвращает новую map с теми же парами.
func Compact(m map[string]int64) map[string]int64 {
	// Точная подсказка размера: новая таблица сразу нужного размера,
	// а старая (возможно, раздутая) станет мусором, когда на неё не останется ссылок.
	// maps.Clone здесь не подходит: для nil она вернёт nil.
	res := make(map[string]int64, len(m))
	for k, v := range m {
		res[k] = v
	}
	return res
}

// AddTag добавляет tag к item, если его ещё нет.
func AddTag(tags map[string][]string, item, tag string) {
	cur := tags[item] // для нового item — nil, это нормально
	if slices.Contains(cur, tag) {
		return
	}
	// append может вернуть заголовок с новым массивом и в любом случае — с новой
	// длиной, поэтому результат обязательно записываем обратно в map.
	tags[item] = append(cur, tag)
}
