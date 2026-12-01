package kvstore

import (
	"encoding/json"
	"fmt"
)

// Формат журнала: одна запись — одна строка JSON, заканчивающаяся '\n':
//
//	{"op":"set","key":"name","value":"Гофер"}
//	{"op":"del","key":"tmp"}
//
// JSON сам экранирует переводы строк и кавычки внутри значений, поэтому
// '\n' может встретиться только как разделитель записей.
//
// В настоящих хранилищах формат обычно бинарный: [crc32][len][payload] —
// контрольная сумма ловит порчу, а длина позволяет хранить любые байты.
// JSON выбран ради читаемости журнала глазами.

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
	b, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// decodeRecord разбирает строку журнала (с '\n' на конце или без).
func decodeRecord(line []byte) (record, error) {
	var r record
	if err := json.Unmarshal(line, &r); err != nil {
		return record{}, err
	}
	if r.Op != opSet && r.Op != opDelete {
		return record{}, fmt.Errorf("неизвестная операция %q", r.Op)
	}
	return r, nil
}
