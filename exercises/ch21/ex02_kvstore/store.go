// Итоговый проект 21.2 — Key-value хранилище с журналом (append-only log)
//
// Полное ТЗ — в главе 21, раздел «Проект 2». Кратко:
//
// Хранилище держит все данные в map в памяти, а каждое изменение
// ДОПИСЫВАЕТ в конец файла-журнала. При старте журнал «проигрывается»
// сначала до конца, и map восстанавливается. Так устроены Bitcask, WAL в
// PostgreSQL, AOF в Redis.
//
// Этап 1 (record.go). encodeRecord / decodeRecord.
//
// Этап 2. Open(path) создаёт файл, если его нет. Set/Delete сначала пишут
// запись в журнал и только при успехе меняют map (иначе после падения
// память и диск разойдутся). Delete отсутствующего ключа — ErrNotFound,
// в журнал ничего не пишется. Keys() — отсортированы. После Close все
// операции записи и повторный Close возвращают ErrClosed.
//
// Этап 3. Восстановление при Open:
//   - последняя строка без '\n' — это недописанная запись (процесс упал во
//     время записи). Её надо проигнорировать И обрезать файл до конца
//     последней целой записи (os.Truncate), иначе следующая запись
//     «приклеится» к мусору;
//   - повреждённая ЦЕЛАЯ строка (с '\n') — это настоящая порча данных:
//     верни ошибку, оборачивающую ErrCorrupt (с номером строки).
//
// Этап 4. Compact(): журнал растёт бесконечно (200 Set одного ключа —
// 200 строк). Compact пишет актуальное состояние в path+".tmp", делает
// Sync, закрывает текущий файл, атомарно заменяет журнал через os.Rename
// и открывает его заново на дозапись.
//
// Всё должно быть потокобезопасно (sync.RWMutex).
//
// Подсказка: bufio.NewReader(f).ReadBytes('\n') возвращает io.EOF вместе
// с недописанным хвостом — по этому и определяется обрезанная запись.
// Подсказка: для дозаписи — os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644).
// Подсказка: на Windows файл нельзя переименовать поверх открытого — закрой
// его перед os.Rename. Тесты используют t.TempDir(): незакрытый файл не даст
// удалить каталог.
package kvstore

import (
	"errors"
)

// Ошибки хранилища.
var (
	ErrNotFound = errors.New("kvstore: key not found")
	ErrClosed   = errors.New("kvstore: store is closed")
	ErrCorrupt  = errors.New("kvstore: corrupt log")
)

// Store — key-value хранилище с журналом на диске.
type Store struct {
	// TODO: добавь поля: мьютекс, путь, *os.File, map, флаг closed
}

// Open открывает (или создаёт) хранилище и восстанавливает данные из журнала.
func Open(path string) (*Store, error) {
	// TODO: реализуй
	return &Store{}, nil
}

// Get возвращает значение по ключу.
func (s *Store) Get(key string) (string, bool) {
	// TODO: реализуй
	return "", false
}

// Set сохраняет значение.
func (s *Store) Set(key, value string) error {
	// TODO: реализуй
	return nil
}

// Delete удаляет ключ.
func (s *Store) Delete(key string) error {
	// TODO: реализуй
	return nil
}

// Len возвращает число ключей.
func (s *Store) Len() int {
	// TODO: реализуй
	return 0
}

// Keys возвращает отсортированный список ключей.
func (s *Store) Keys() []string {
	// TODO: реализуй
	return nil
}

// Compact переписывает журнал, оставляя только актуальные значения.
func (s *Store) Compact() error {
	// TODO: реализуй
	return nil
}

// Close закрывает файл журнала.
func (s *Store) Close() error {
	// TODO: реализуй
	return nil
}
