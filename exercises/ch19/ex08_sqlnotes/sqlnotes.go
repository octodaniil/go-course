// Упражнение 19.8 — database/sql на фейковом драйвере
//
// Тесты регистрируют маленький фейковый драйвер (реализацию интерфейсов
// database/sql/driver поверх слайса в памяти) и открывают пул через
// sql.OpenDB. Настоящая база не нужна, но поведение database/sql — пул,
// Rows, Row, транзакции — самое настоящее. Драйвер узнаёт запросы по
// точному тексту, поэтому используй константы Query* ниже.
//
// Реализуй четыре функции:
//
//	GetTitle(ctx, db, id)      — заголовок заметки; если строки нет —
//	                             ErrNotFound (sql.ErrNoRows наружу не отдавать).
//	ListTitles(ctx, db, owner) — заголовки заметок владельца в порядке,
//	                             в котором их вернула база. Нет заметок —
//	                             пустой результат и nil.
//	Rename(ctx, db, id, title) — UPDATE; если не затронута ни одна строка
//	                             (RowsAffected == 0) — ErrNotFound.
//	MoveNotes(ctx, db, from, to) — В ОДНОЙ ТРАНЗАКЦИИ: QueryMoveNotes
//	                             (аргументы: to, from), затем QueryAddLog с
//	                             сообщением "moved notes <from> -> <to>".
//	                             Любая ошибка — откат всего и возврат ошибки.
//
// Тесты проверяют не только результат, но и гигиену работы с пулом:
//   - после каждого вызова db.Stats().InUse == 0, все Rows закрыты —
//     в том числе при раннем выходе из цикла по ошибке Scan (NULL в string);
//   - обрыв соединения посреди чтения (ошибка из rows.Err()) должен вернуть
//     ошибку, а не «успешный» неполный список;
//   - при ошибке в транзакции изменения откатываются.
//
// Подсказка: QueryRowContext(...).Scan(...) — для одной строки;
// QueryContext + defer rows.Close() + цикл rows.Next() + rows.Err() — для
// многих; ExecContext + RowsAffected — для UPDATE; BeginTx + defer
// tx.Rollback() + запросы через tx + tx.Commit() — для транзакции.
// Подсказка: errors.Is(err, sql.ErrNoRows).
package sqlnotes

import (
	"context"
	"database/sql"
	"errors"
)

// ErrNotFound — доменная ошибка «заметки нет».
var ErrNotFound = errors.New("note not found")

// Тексты запросов. Фейковый драйвер в тестах узнаёт запросы по точному
// совпадению текста, поэтому используй именно эти константы.
const (
	QueryGetTitle   = "SELECT title FROM notes WHERE id = ?"
	QueryListTitles = "SELECT title FROM notes WHERE owner_id = ? ORDER BY id"
	QueryRename     = "UPDATE notes SET title = ? WHERE id = ?"
	QueryMoveNotes  = "UPDATE notes SET owner_id = ? WHERE owner_id = ?"
	QueryAddLog     = "INSERT INTO audit (message) VALUES (?)"
)

// GetTitle возвращает заголовок заметки id.
func GetTitle(ctx context.Context, db *sql.DB, id int64) (string, error) {
	// TODO: реализуй
	_, _, _ = ctx, db, id
	return "", nil
}

// ListTitles возвращает заголовки заметок владельца в порядке id.
func ListTitles(ctx context.Context, db *sql.DB, ownerID int64) ([]string, error) {
	// TODO: реализуй
	_, _, _ = ctx, db, ownerID
	return nil, nil
}

// Rename меняет заголовок заметки id.
func Rename(ctx context.Context, db *sql.DB, id int64, title string) error {
	// TODO: реализуй
	_, _, _, _ = ctx, db, id, title
	return nil
}

// MoveNotes в одной транзакции переносит все заметки владельца from к
// владельцу to и пишет запись в журнал аудита.
func MoveNotes(ctx context.Context, db *sql.DB, from, to int64) error {
	// TODO: реализуй
	_, _, _, _ = ctx, db, from, to
	return nil
}
