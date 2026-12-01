package sqlnotes

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"
	"testing"
)

// ---------- Фейковый драйвер ----------
//
// Минимальная реализация интерфейсов database/sql/driver поверх слайса в
// памяти. Запросы узнаются по точному тексту (константы Query* из пакета).
// Драйвер считает открытые Rows, коммиты и откаты, умеет имитировать обрыв
// посреди чтения и ошибку записи в журнал аудита.

type note struct {
	id, owner int64
	title     any // nil — NULL в базе
}

type fakeDB struct {
	mu        sync.Mutex
	notes     []note
	audit     []string
	failAfter int  // > 0: Query по списку отдаёт столько строк, потом ошибку
	failAudit bool // INSERT в audit возвращает ошибку
	openRows  int
	commits   int
	rollbacks int
}

var errBroken = errors.New("fake: connection reset")

type connector struct{ db *fakeDB }

func (c connector) Connect(context.Context) (driver.Conn, error) { return &conn{db: c.db}, nil }
func (c connector) Driver() driver.Driver                        { return fakeDriver{} }

type fakeDriver struct{}

func (fakeDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("используй OpenDB")
}

type conn struct {
	db *fakeDB
	tx *tx
}

func (c *conn) Prepare(q string) (driver.Stmt, error) { return &stmt{c: c, q: q}, nil }
func (c *conn) Close() error                          { return nil }

func (c *conn) Begin() (driver.Tx, error) {
	if c.tx != nil {
		return nil, errors.New("fake: nested transaction")
	}
	c.db.mu.Lock()
	t := &tx{c: c, notes: slices.Clone(c.db.notes), audit: slices.Clone(c.db.audit)}
	c.db.mu.Unlock()
	c.tx = t
	return t, nil
}

type tx struct {
	c     *conn
	notes []note // снимок на момент Begin — для отката
	audit []string
}

func (t *tx) Commit() error {
	t.c.db.mu.Lock()
	defer t.c.db.mu.Unlock()
	t.c.tx = nil
	t.c.db.commits++
	return nil
}

func (t *tx) Rollback() error {
	t.c.db.mu.Lock()
	defer t.c.db.mu.Unlock()
	t.c.db.notes, t.c.db.audit = t.notes, t.audit
	t.c.tx = nil
	t.c.db.rollbacks++
	return nil
}

type stmt struct {
	c *conn
	q string
}

func (s *stmt) Close() error  { return nil }
func (s *stmt) NumInput() int { return -1 }

func (s *stmt) Exec(args []driver.Value) (driver.Result, error) {
	db := s.c.db
	db.mu.Lock()
	defer db.mu.Unlock()
	switch s.q {
	case QueryRename:
		title, id := args[0].(string), args[1].(int64)
		var n int64
		for i := range db.notes {
			if db.notes[i].id == id {
				db.notes[i].title = title
				n++
			}
		}
		return driver.RowsAffected(n), nil
	case QueryMoveNotes:
		to, from := args[0].(int64), args[1].(int64)
		var n int64
		for i := range db.notes {
			if db.notes[i].owner == from {
				db.notes[i].owner = to
				n++
			}
		}
		return driver.RowsAffected(n), nil
	case QueryAddLog:
		if db.failAudit {
			return nil, errors.New("fake: audit table is read-only")
		}
		db.audit = append(db.audit, args[0].(string))
		return driver.RowsAffected(1), nil
	}
	return nil, fmt.Errorf("fake: неизвестный Exec-запрос %q", s.q)
}

func (s *stmt) Query(args []driver.Value) (driver.Rows, error) {
	db := s.c.db
	db.mu.Lock()
	defer db.mu.Unlock()
	r := &rows{db: db, failAt: -1}
	switch s.q {
	case QueryGetTitle:
		id := args[0].(int64)
		for _, n := range db.notes {
			if n.id == id {
				r.vals = append(r.vals, n.title)
			}
		}
	case QueryListTitles:
		owner := args[0].(int64)
		for _, n := range db.notes {
			if n.owner == owner {
				r.vals = append(r.vals, n.title)
			}
		}
		if db.failAfter > 0 {
			r.failAt = db.failAfter
		}
	default:
		return nil, fmt.Errorf("fake: неизвестный Query-запрос %q", s.q)
	}
	db.openRows++
	return r, nil
}

type rows struct {
	db     *fakeDB
	vals   []any
	i      int
	failAt int
	closed bool
}

func (r *rows) Columns() []string { return []string{"title"} }

func (r *rows) Close() error {
	if !r.closed {
		r.closed = true
		r.db.mu.Lock()
		r.db.openRows--
		r.db.mu.Unlock()
	}
	return nil
}

func (r *rows) Next(dest []driver.Value) error {
	if r.failAt >= 0 && r.i == r.failAt {
		return errBroken
	}
	if r.i >= len(r.vals) {
		return io.EOF
	}
	dest[0] = r.vals[r.i]
	r.i++
	return nil
}

// ---------- Хелперы ----------

func newDB(t *testing.T, f *fakeDB) *sql.DB {
	t.Helper()
	db := sql.OpenDB(connector{db: f})
	t.Cleanup(func() { db.Close() })
	return db
}

func seed() *fakeDB {
	return &fakeDB{notes: []note{
		{id: 1, owner: 1, title: "Покупки"},
		{id: 2, owner: 1, title: "Идеи"},
		{id: 3, owner: 2, title: "Отпуск"},
	}}
}

// checkReleased проверяет, что соединение вернулось в пул и курсоры закрыты.
func checkReleased(t *testing.T, db *sql.DB, f *fakeDB) {
	t.Helper()
	if n := db.Stats().InUse; n != 0 {
		t.Errorf("db.Stats().InUse = %d, ожидалось 0 (не закрыты Rows или транзакция?)", n)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.openRows != 0 {
		t.Errorf("открытых Rows: %d, ожидалось 0 (забыт rows.Close?)", f.openRows)
	}
}

// ---------- Тесты ----------

func TestGetTitle(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name    string
		id      int64
		want    string
		wantErr error
	}{
		{"существующая заметка", 2, "Идеи", nil},
		{"нет такой заметки", 42, "", ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := seed()
			db := newDB(t, f)
			got, err := GetTitle(ctx, db, tt.id)
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("GetTitle(%d) = %q, %v; ожидалось %q, %v", tt.id, got, err, tt.want, tt.wantErr)
			}
			if tt.wantErr != nil && errors.Is(err, sql.ErrNoRows) {
				t.Errorf("GetTitle(%d): наружу просочилась sql.ErrNoRows — переведи её в ErrNotFound", tt.id)
			}
			checkReleased(t, db, f)
		})
	}
}

func TestListTitles(t *testing.T) {
	ctx := context.Background()
	t.Run("заголовки владельца по порядку", func(t *testing.T) {
		f := seed()
		db := newDB(t, f)
		got, err := ListTitles(ctx, db, 1)
		want := []string{"Покупки", "Идеи"}
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("ListTitles(1) = %q, %v; ожидалось %q, nil", got, err, want)
		}
		checkReleased(t, db, f)
	})
	t.Run("нет заметок — пусто и без ошибки", func(t *testing.T) {
		f := seed()
		db := newDB(t, f)
		got, err := ListTitles(ctx, db, 99)
		if err != nil || len(got) != 0 {
			t.Errorf("ListTitles(99) = %q, %v; ожидалось [], nil", got, err)
		}
		checkReleased(t, db, f)
	})
	t.Run("обрыв посреди чтения — ошибка, а не неполный список", func(t *testing.T) {
		f := seed()
		f.failAfter = 1
		db := newDB(t, f)
		got, err := ListTitles(ctx, db, 1)
		if !errors.Is(err, errBroken) {
			t.Errorf("ListTitles(1) = %q, %v; ожидалась ошибка обрыва (проверь rows.Err())", got, err)
		}
		checkReleased(t, db, f)
	})
	t.Run("NULL в заголовке — ошибка Scan, курсор закрыт", func(t *testing.T) {
		f := seed()
		f.notes = append(f.notes, note{id: 4, owner: 3, title: nil}, note{id: 5, owner: 3, title: "x"})
		db := newDB(t, f)
		got, err := ListTitles(ctx, db, 3)
		if err == nil {
			t.Errorf("ListTitles(3) = %q, nil; ожидалась ошибка сканирования NULL в string", got)
		}
		checkReleased(t, db, f)
	})
}

func TestRename(t *testing.T) {
	ctx := context.Background()
	t.Run("переименование", func(t *testing.T) {
		f := seed()
		db := newDB(t, f)
		if err := Rename(ctx, db, 3, "Отпуск-2027"); err != nil {
			t.Fatalf("Rename(3) = %v, ожидалось nil", err)
		}
		if got := f.notes[2].title; got != "Отпуск-2027" {
			t.Errorf("после Rename(3) заголовок = %v, ожидалось %q", got, "Отпуск-2027")
		}
		checkReleased(t, db, f)
	})
	t.Run("нет такой заметки", func(t *testing.T) {
		f := seed()
		db := newDB(t, f)
		if err := Rename(ctx, db, 42, "x"); !errors.Is(err, ErrNotFound) {
			t.Errorf("Rename(42) = %v, ожидалось ErrNotFound (RowsAffected == 0)", err)
		}
		checkReleased(t, db, f)
	})
}

func TestMoveNotes(t *testing.T) {
	ctx := context.Background()
	owners := func(f *fakeDB) []int64 {
		var res []int64
		for _, n := range f.notes {
			res = append(res, n.owner)
		}
		return res
	}
	t.Run("успех — изменения и аудит зафиксированы", func(t *testing.T) {
		f := seed()
		db := newDB(t, f)
		if err := MoveNotes(ctx, db, 1, 2); err != nil {
			t.Fatalf("MoveNotes(1, 2) = %v, ожидалось nil", err)
		}
		if got, want := owners(f), []int64{2, 2, 2}; !slices.Equal(got, want) {
			t.Errorf("владельцы после MoveNotes = %v, ожидалось %v", got, want)
		}
		if want := []string{"moved notes 1 -> 2"}; !slices.Equal(f.audit, want) {
			t.Errorf("audit = %q, ожидалось %q", f.audit, want)
		}
		if f.commits != 1 {
			t.Errorf("коммитов: %d, ожидалось 1 (все запросы — в одной транзакции)", f.commits)
		}
		checkReleased(t, db, f)
	})
	t.Run("ошибка аудита — всё откатывается", func(t *testing.T) {
		f := seed()
		f.failAudit = true
		db := newDB(t, f)
		if err := MoveNotes(ctx, db, 1, 2); err == nil {
			t.Fatalf("MoveNotes(1, 2) = nil, ожидалась ошибка записи аудита")
		}
		if got, want := owners(f), []int64{1, 1, 2}; !slices.Equal(got, want) {
			t.Errorf("владельцы после неудачного MoveNotes = %v, ожидалось %v (откат)", got, want)
		}
		if f.commits != 0 || f.rollbacks != 1 {
			t.Errorf("коммитов %d, откатов %d; ожидалось 0 и 1", f.commits, f.rollbacks)
		}
		checkReleased(t, db, f)
	})
}
