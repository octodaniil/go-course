// Упражнение 22.5 — Свой JSON-кодировщик на reflect
//
// encoding/json не знает заранее, какие типы ему передадут, — он
// разбирает их рефлексией. Напиши упрощённую версию: Marshal(v any) должен
// выдавать РОВНО ТЕ ЖЕ байты, что json.Marshal (тесты сравнивают с ним).
//
// Поддержать (ветвись по reflect.Value.Kind):
//
//   - nil (невалидный Value), nil-указатель, nil-интерфейс, nil-срез,
//     nil-map → null; указатель и интерфейс — кодировать то, на что указывают;
//   - bool; целые знаковые и беззнаковые (strconv.AppendInt/AppendUint);
//   - float32/float64: как в encoding/json — strconv.AppendFloat(buf, f, 'f',
//     -1, bits), но если |f| < 1e-6 или |f| >= 1e21 (и f != 0) — формат 'e',
//     причём "e-07" превращается в "e-7"; NaN и ±Inf — ErrUnsupported;
//   - строки в кавычках с экранированием: \" \\ \n \r \t; остальные байты
//     < 0x20, а также < > & — как \u00XX (строчные hex-цифры); U+2028 и
//     U+2029 — как   и  ; остальной UTF-8 — как есть;
//   - срезы и массивы → [a,b]; пустой срез → []; []byte → строка в base64
//     (base64.StdEncoding), как у encoding/json;
//   - map только со строковыми ключами (иначе ErrUnsupported) → {"k":v},
//     ключи ОТСОРТИРОВАНЫ;
//   - структуры → {"name":v}: только экспортируемые поля; имя — из тега
//     `json:"name"`, иначе имя поля; `json:"-"` — пропустить; опция
//     omitempty пропускает false, 0, "", nil-указатель/интерфейс и пустые
//     срез/map/массив/строку (структуры пустыми не считаются);
//   - всё остальное (каналы, функции, комплексные числа) — ошибка,
//     оборачивающая ErrUnsupported. Ошибка во вложенном значении — тоже.
//
// Не нужно: встроенные (embedded) поля, опция ",string", интерфейсы
// json.Marshaler/encoding.TextMarshaler, циклические ссылки.
//
// Подсказка: удобна рекурсивная функция appendValue(buf []byte,
// v reflect.Value) ([]byte, error) — как strconv.Append*, она дописывает в
// buf и возвращает его.
// Подсказка: v.MapKeys() + slices.SortFunc; v.MapIndex(k); v.Index(i);
// t.Field(i).Tag.Get("json"); strings.Cut(tag, ",").
package marshal

import "errors"

// ErrUnsupported — значение нельзя закодировать.
var ErrUnsupported = errors.New("marshal: неподдерживаемое значение")

// Marshal кодирует v в JSON.
func Marshal(v any) ([]byte, error) {
	// TODO: реализуй
	_ = v
	return nil, nil
}
