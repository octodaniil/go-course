package kvstore

// Формат журнала: одна запись — одна строка JSON, заканчивающаяся '\n':
//
//	{"op":"set","key":"name","value":"Гофер"}
//	{"op":"del","key":"tmp"}
//
// JSON сам экранирует переводы строк и кавычки внутри значений, поэтому
// '\n' может встретиться только как разделитель записей.

const (
	opSet    = "set"
	opDelete = "del"
)

// record — одна запись журнала.
type record struct {
	Op    string `json:"op"`
	Key   string `json:"key"`
	Value string `json:"value,omitempty"`
}

// encodeRecord кодирует запись в одну строку JSON с '\n' на конце.
func encodeRecord(r record) ([]byte, error) {
	// TODO: реализуй (json.Marshal + '\n')
	return nil, nil
}

// decodeRecord разбирает строку журнала (с '\n' на конце или без).
// Ошибка — если это не JSON или op не "set"/"del".
func decodeRecord(line []byte) (record, error) {
	// TODO: реализуй
	return record{}, nil
}
