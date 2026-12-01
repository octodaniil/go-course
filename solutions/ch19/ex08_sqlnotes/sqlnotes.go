// Упражнение 19.8 — database/sql на фейковом драйвере (решение)
package sqlnotes

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ErrNotFound — доменная ошибка «заметки нет». Слой выше не должен знать
// про sql.ErrNoRows.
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
	var title string
	// QueryRowContext не возвращает ошибку сразу: она откладывается до Scan.
	// Scan сам закрывает Row, поэтому вызвать его нужно обязательно.
	err := db.QueryRowContext(ctx, QueryGetTitle, id).Scan(&title)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound // перевод ошибки хранилища в доменную
	}
	if err != nil {
		return "", fmt.Errorf("get title %d: %w", id, err)
	}
	return title, nil
}

// ListTitles возвращает заголовки заметок владельца в порядке id.
func ListTitles(ctx context.Context, db *sql.DB, ownerID int64) ([]string, error) {
	rows, err := db.QueryContext(ctx, QueryListTitles, ownerID)
	if err != nil {
		return nil, err
	}
	// Без defer rows.Close() ранний return (например, ошибка Scan) оставит
	// соединение занятым — пул «утечёт».
	defer rows.Close()

	var titles []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, fmt.Errorf("scan title: %w", err)
		}
		titles = append(titles, t)
	}
	// Next вернул false: либо строки кончились, либо обрыв посреди чтения.
	// Без этой проверки неполный список выглядел бы как успех.
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list titles: %w", err)
	}
	return titles, nil
}

// Rename меняет заголовок заметки id.
func Rename(ctx context.Context, db *sql.DB, id int64, title string) error {
	// Запрос без результата — ExecContext, а не QueryContext.
	res, err := db.ExecContext(ctx, QueryRename, title, id)
	if err != nil {
		return fmt.Errorf("rename %d: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rename %d: %w", id, err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// MoveNotes в одной транзакции переносит все заметки владельца from к
// владельцу to и пишет запись в журнал аудита.
func MoveNotes(ctx context.Context, db *sql.DB, from, to int64) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// Откат при любом раннем выходе; после успешного Commit — no-op
	// (вернёт sql.ErrTxDone, который мы сознательно игнорируем).
	defer tx.Rollback()

	// Все запросы — через tx: запрос через db ушёл бы по другому соединению
	// и оказался бы вне транзакции.
	if _, err := tx.ExecContext(ctx, QueryMoveNotes, to, from); err != nil {
		return fmt.Errorf("move notes: %w", err)
	}
	msg := fmt.Sprintf("moved notes %d -> %d", from, to)
	if _, err := tx.ExecContext(ctx, QueryAddLog, msg); err != nil {
		return fmt.Errorf("audit: %w", err)
	}
	return tx.Commit()
}
