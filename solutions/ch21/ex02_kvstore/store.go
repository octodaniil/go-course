// Итоговый проект 21.2 — Key-value хранилище с журналом (решение)
package kvstore

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"sync"
)

// Ошибки хранилища.
var (
	ErrNotFound = errors.New("kvstore: key not found")
	ErrClosed   = errors.New("kvstore: store is closed")
	ErrCorrupt  = errors.New("kvstore: corrupt log")
)

// Store — key-value хранилище с журналом на диске.
type Store struct {
	mu     sync.RWMutex
	path   string
	f      *os.File // открыт на дозапись; nil после Close
	data   map[string]string
	closed bool
}

// Open открывает (или создаёт) хранилище и восстанавливает данные из журнала.
func Open(path string) (*Store, error) {
	data, err := replay(path)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return &Store{path: path, f: f, data: data}, nil
}

// replay читает журнал и восстанавливает map. Недописанный хвост
// обрезается, повреждённая целая строка — ошибка.
func replay(path string) (map[string]string, error) {
	data := make(map[string]string)
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return data, nil // новое хранилище
	}
	if err != nil {
		return nil, err
	}

	r := bufio.NewReader(f)
	var good int64 // смещение конца последней целой записи
	lineNo := 0
	truncated := false
	for {
		line, err := r.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			// len(line) > 0 — недописанная запись: процесс упал посреди Write.
			truncated = len(line) > 0
			break
		}
		if err != nil {
			f.Close()
			return nil, err
		}
		lineNo++
		rec, err := decodeRecord(line)
		if err != nil {
			f.Close()
			return nil, fmt.Errorf("%w: строка %d: %v", ErrCorrupt, lineNo, err)
		}
		apply(data, rec)
		good += int64(len(line))
	}
	// Закрываем ДО Truncate: на Windows нельзя менять размер файла,
	// открытого другим дескриптором без общего доступа на запись.
	if err := f.Close(); err != nil {
		return nil, err
	}
	if truncated {
		if err := os.Truncate(path, good); err != nil {
			return nil, fmt.Errorf("обрезка недописанной записи: %w", err)
		}
	}
	return data, nil
}

func apply(data map[string]string, r record) {
	switch r.Op {
	case opSet:
		data[r.Key] = r.Value
	case opDelete:
		delete(data, r.Key)
	}
}

// writeRecord дописывает запись в журнал. Вызывать под s.mu.Lock.
//
// Один вызов Write на запись: строка либо целиком попала в файл, либо
// (при падении процесса) обрезана — и это мы умеем восстанавливать.
// Для защиты от потери питания нужен ещё f.Sync() после каждой записи
// (или группы записей) — это сильно медленнее, и в учебном проекте
// мы им жертвуем.
func (s *Store) writeRecord(r record) error {
	if s.closed {
		return ErrClosed
	}
	line, err := encodeRecord(r)
	if err != nil {
		return err
	}
	_, err = s.f.Write(line)
	return err
}

// Get возвращает значение по ключу.
func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	return v, ok
}

// Set сохраняет значение: сначала журнал, потом память.
func (s *Store) Set(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.writeRecord(record{Op: opSet, Key: key, Value: value}); err != nil {
		return err
	}
	s.data[key] = value
	return nil
}

// Delete удаляет ключ.
func (s *Store) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	if _, ok := s.data[key]; !ok {
		return ErrNotFound
	}
	if err := s.writeRecord(record{Op: opDelete, Key: key}); err != nil {
		return err
	}
	delete(s.data, key)
	return nil
}

// Len возвращает число ключей.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data)
}

// Keys возвращает отсортированный список ключей.
func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.data))
	for k := range s.data {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// Compact переписывает журнал, оставляя только актуальные значения.
//
// Схема «запиши во временный файл → Sync → Rename» атомарна: в любой
// момент на диске лежит либо старый полный журнал, либо новый полный.
func (s *Store) Compact() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}

	tmpPath := s.path + ".tmp"
	if err := s.writeSnapshot(tmpPath); err != nil {
		os.Remove(tmpPath)
		return err
	}

	if err := s.f.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	renameErr := os.Rename(tmpPath, s.path)
	// Переоткрываем журнал в любом случае: и после успешной замены, и
	// после неудачной (тогда продолжаем писать в старый).
	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		s.closed = true // писать больше некуда
		return errors.Join(renameErr, err)
	}
	s.f = f
	if renameErr != nil {
		os.Remove(tmpPath)
		return renameErr
	}
	return nil
}

func (s *Store) writeSnapshot(path string) error {
	tmp, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(tmp)
	keys := make([]string, 0, len(s.data))
	for k := range s.data {
		keys = append(keys, k)
	}
	slices.Sort(keys) // детерминированный порядок удобен для отладки
	for _, k := range keys {
		line, err := encodeRecord(record{Op: opSet, Key: k, Value: s.data[k]})
		if err != nil {
			tmp.Close()
			return err
		}
		if _, err := w.Write(line); err != nil {
			tmp.Close()
			return err
		}
	}
	if err := w.Flush(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	return tmp.Close()
}

// Close закрывает файл журнала.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	s.closed = true
	return s.f.Close()
}
