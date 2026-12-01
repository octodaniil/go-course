// Упражнение 17.8 — Бинарные рамки: encoding/binary и io.ReadFull (решение)
package frames

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// MaxFrameSize — максимальный размер полезной нагрузки для WriteFrame.
const MaxFrameSize = 1 << 20 // 1 МиБ

// ErrTooLarge — рамка больше допустимого размера.
var ErrTooLarge = errors.New("frames: рамка слишком большая")

// headerSize — размер заголовка: длина в виде uint32.
const headerSize = 4

// WriteFrame пишет одну рамку: 4 байта длины (big-endian) + payload.
func WriteFrame(w io.Writer, payload []byte) error {
	// Проверяем размер ДО записи: при ошибке в w не должно попасть ни байта.
	if len(payload) > MaxFrameSize {
		return fmt.Errorf("%w: %d байт (максимум %d)", ErrTooLarge, len(payload), MaxFrameSize)
	}
	// Заголовок и данные собираем в один буфер и пишем одним Write:
	// рамка не «разорвётся» между двумя вызовами (важно, если в сокет пишут
	// несколько горутин под мьютексом), и это один системный вызов вместо двух.
	buf := make([]byte, 0, headerSize+len(payload))
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(payload)))
	buf = append(buf, payload...)
	_, err := w.Write(buf)
	return err
}

// ReadFrame читает одну рамку, длина которой не больше max.
func ReadFrame(r io.Reader, max int) ([]byte, error) {
	var hdr [headerSize]byte
	// io.ReadFull различает «не прочитано ничего» (io.EOF — штатный конец
	// потока) и «прочитано частично» (io.ErrUnexpectedEOF — обрыв).
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		if err == io.EOF {
			return nil, io.EOF // без обёртки: вызывающие сравнивают с io.EOF
		}
		return nil, fmt.Errorf("frames: чтение заголовка: %w", err)
	}
	n := binary.BigEndian.Uint32(hdr[:])
	// Проверяем длину ДО make: недоверенный заголовок не должен управлять
	// размером аллокации. Сравниваем в uint64, чтобы не было переполнения
	// int на 32-битных платформах.
	if uint64(n) > uint64(max) {
		return nil, fmt.Errorf("%w: %d байт (максимум %d)", ErrTooLarge, n, max)
	}
	payload := make([]byte, n)
	if _, err := io.ReadFull(r, payload); err != nil {
		// Заголовок уже прочитан, значит, конец потока здесь — обрыв, а не
		// штатный конец. При нуле прочитанных байтов io.ReadFull вернул бы
		// io.EOF — заменяем его на io.ErrUnexpectedEOF.
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return nil, fmt.Errorf("frames: чтение данных (%d байт): %w", n, err)
	}
	return payload, nil
}

// ReadAll читает все рамки до конца потока.
func ReadAll(r io.Reader, max int) ([][]byte, error) {
	var frames [][]byte
	for {
		f, err := ReadFrame(r, max)
		if err == io.EOF {
			return frames, nil // штатный конец потока между рамками
		}
		if err != nil {
			return frames, err // отдаём и то, что успели прочитать
		}
		frames = append(frames, f)
	}
}
