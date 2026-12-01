// Упражнение 17.8 — Бинарные рамки: encoding/binary и io.ReadFull
//
// Чтобы передавать отдельные сообщения по потоку байтов (TCP, файл, pipe),
// их упаковывают в «рамки» (frames): сначала длина сообщения — 4 байта
// в сетевом порядке (big-endian, binary.BigEndian), затем ровно столько
// байтов полезной нагрузки.
//
//	WriteFrame(w, []byte("abc")) пишет в w байты: 00 00 00 03 61 62 63
//
// Реализуй:
//
// WriteFrame(w, payload):
//   - если len(payload) > MaxFrameSize — вернуть ошибку, для которой
//     errors.Is(err, ErrTooLarge) == true, и НИЧЕГО не писать в w;
//   - иначе записать заголовок и данные; ошибку записи вернуть.
//   - Пустое сообщение допустимо: это рамка 00 00 00 00.
//
// ReadFrame(r, max) читает ОДНУ рамку:
//   - поток закончился ровно перед рамкой (0 байт заголовка) → вернуть io.EOF
//     (именно io.EOF, без обёртки: это нормальный конец потока);
//   - поток оборвался посреди заголовка или данных → ошибка, для которой
//     errors.Is(err, io.ErrUnexpectedEOF) == true;
//   - объявленная длина больше max → ошибка с errors.Is(err, ErrTooLarge),
//     причём БЕЗ выделения памяти под данные и без их чтения (иначе
//     злоумышленник заголовком FF FF FF FF заставит выделить 4 ГБ);
//   - иная ошибка чтения → вернуть её (можно обёрнутой);
//   - рамка нулевой длины → пустой срез (len 0) и nil.
//
// ReadAll(r, max) читает рамки до конца потока и возвращает их все.
// Чистый io.EOF между рамками — успешное завершение (ошибка nil).
// Любая другая ошибка — вернуть её вместе с уже прочитанными рамками.
//
// Ограничения:
//   - Ридер может отдавать данные кусками любого размера (даже по байту).
//     Обычный r.Read вправе вернуть МЕНЬШЕ, чем просили, — не полагайся на это.
//
// Подсказка: io.ReadFull(r, buf) читает ровно len(buf) байт; если не прочитал
// ни одного — вернёт io.EOF, если прочитал часть — io.ErrUnexpectedEOF.
// Подсказка: binary.BigEndian.Uint32 / binary.BigEndian.PutUint32
// (или AppendUint32).
package frames

import (
	"errors"
	"io"
)

// MaxFrameSize — максимальный размер полезной нагрузки для WriteFrame.
const MaxFrameSize = 1 << 20 // 1 МиБ

// ErrTooLarge — рамка больше допустимого размера.
var ErrTooLarge = errors.New("frames: рамка слишком большая")

// WriteFrame пишет одну рамку: 4 байта длины (big-endian) + payload.
func WriteFrame(w io.Writer, payload []byte) error {
	// TODO: реализуй
	return nil
}

// ReadFrame читает одну рамку, длина которой не больше max.
func ReadFrame(r io.Reader, max int) ([]byte, error) {
	// TODO: реализуй
	return nil, nil
}

// ReadAll читает все рамки до конца потока.
func ReadAll(r io.Reader, max int) ([][]byte, error) {
	// TODO: реализуй
	return nil, nil
}
