// Упражнение 6.8 — Кэш с истечением срока
//
// Кэш хранится в map «ключ → момент истечения» (условное время — целое число,
// например секунды). Реализуй три функции.
//
// 1. Expire удаляет из cache ВСЕ записи, у которых срок истёк (deadline <= now),
// и возвращает удалённые ключи, отсортированные по алфавиту (для nil или пустой
// map — пустой срез, можно nil). Удаляй прямо во время range по cache — спецификация
// Go это разрешает.
//
//	cache := map[string]int64{"a": 5, "b": 10, "c": 3}
//	Expire(cache, 5) == []string{"a", "c"}   // в cache остался только "b"
//
// 2. Compact возвращает НОВУЮ map с теми же парами, что и m. Зачем: map никогда не
// уменьшается, и после массового удаления старая таблица продолжает занимать память.
// Копия, созданная через make с точной подсказкой размера, займёт ровно столько,
// сколько нужно. Изменения результата не должны влиять на m. Для nil верни пустую
// (не nil) map.
//
// 3. AddTag добавляет тег tag к элементу item в map «элемент → теги», если такого
// тега у элемента ещё нет. Порядок тегов — порядок добавления.
//
//	tags := map[string][]string{}
//	AddTag(tags, "go", "lang"); AddTag(tags, "go", "lang"); AddTag(tags, "go", "fast")
//	tags["go"] == []string{"lang", "fast"}
//
// Подсказка: delete(m, k) внутри for k, v := range m — корректно.
// Подсказка: append возвращает новый заголовок среза — его нужно ЗАПИСАТЬ обратно
// в map: tags[item] = append(tags[item], tag). Иначе map не изменится.
// Подсказка: slices.Contains, slices.Sort, maps.Clone (но учти, что Clone от nil
// возвращает nil).
package expire

// Expire удаляет просроченные записи и возвращает их ключи по алфавиту.
func Expire(cache map[string]int64, now int64) []string {
	// TODO: реализуй
	return nil
}

// Compact возвращает новую map с теми же парами.
func Compact(m map[string]int64) map[string]int64 {
	// TODO: реализуй
	return nil
}

// AddTag добавляет tag к item, если его ещё нет.
func AddTag(tags map[string][]string, item, tag string) {
	// TODO: реализуй
}
