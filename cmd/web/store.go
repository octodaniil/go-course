package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Progress — прогресс одного пользователя.
type Progress struct {
	Exercises map[string]string            `json:"exercises"` // id → pass | fail
	Sections  map[string]map[string]bool   `json:"sections"`  // глава → раздел → изучен
	Questions map[string]map[string]string `json:"questions"` // глава → номер вопроса → know | again
	Visited   map[string]int64             `json:"visited"`   // глава → время последнего визита
	Last      *Last                        `json:"last,omitempty"`
	Updated   int64                        `json:"updated"`
}

type Last struct {
	Href  string `json:"href"`
	Title string `json:"title"`
}

func (p *Progress) init() {
	if p.Exercises == nil {
		p.Exercises = map[string]string{}
	}
	if p.Sections == nil {
		p.Sections = map[string]map[string]bool{}
	}
	if p.Questions == nil {
		p.Questions = map[string]map[string]string{}
	}
	if p.Visited == nil {
		p.Visited = map[string]int64{}
	}
}

// Store хранит прогресс и код пользователей.
type Store interface {
	LoadProgress(user string) (*Progress, error)
	UpdateProgress(user string, fn func(*Progress)) (*Progress, error)
	// UserCode — сохранённые пользователем файлы упражнения (имя → содержимое); nil, если не менял.
	UserCode(user, id string) (map[string]string, error)
	SaveCode(user, id string, files map[string]string) error
	ResetCode(user, id string) error
}

// ---------- общая часть: JSON-файл прогресса ----------

type progressFiles struct {
	mu    sync.Mutex
	locks map[string]*sync.Mutex
}

func (pf *progressFiles) lock(key string) *sync.Mutex {
	pf.mu.Lock()
	defer pf.mu.Unlock()
	if pf.locks == nil {
		pf.locks = map[string]*sync.Mutex{}
	}
	m, ok := pf.locks[key]
	if !ok {
		m = &sync.Mutex{}
		pf.locks[key] = m
	}
	return m
}

func readProgress(path string) (*Progress, error) {
	p := &Progress{}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		p.init()
		return p, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, p); err != nil || p.Exercises == nil {
		// Старый формат: плоская карта id → статус.
		var flat map[string]string
		if json.Unmarshal(b, &flat) == nil {
			p = &Progress{Exercises: flat}
		}
	}
	p.init()
	for k, v := range p.Exercises {
		if v == "" {
			delete(p.Exercises, k)
		}
	}
	return p, nil
}

func writeJSONFile(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ---------- локальный режим: один пользователь, код прямо в exercises/ ----------

type LocalStore struct {
	stateDir string
	pf       progressFiles
}

func (s *LocalStore) path() string { return filepath.Join(s.stateDir, "progress.json") }

func (s *LocalStore) LoadProgress(string) (*Progress, error) {
	m := s.pf.lock("local")
	m.Lock()
	defer m.Unlock()
	return readProgress(s.path())
}

func (s *LocalStore) UpdateProgress(_ string, fn func(*Progress)) (*Progress, error) {
	m := s.pf.lock("local")
	m.Lock()
	defer m.Unlock()
	p, err := readProgress(s.path())
	if err != nil {
		return nil, err
	}
	fn(p)
	p.Updated = now()
	return p, writeJSONFile(s.path(), p)
}

func (s *LocalStore) UserCode(string, string) (map[string]string, error) { return nil, nil }

func (s *LocalStore) SaveCode(_ string, id string, files map[string]string) error {
	dir, err := exerciseDir("exercises", id)
	if err != nil {
		return err
	}
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if _, err := os.Stat(p); err != nil {
			return errors.New("файл не найден: " + name)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func (s *LocalStore) ResetCode(_ string, id string) error {
	dir, err := exerciseDir("exercises", id)
	if err != nil {
		return err
	}
	orig := filepath.Join(s.stateDir, "originals", dir)
	return filepath.WalkDir(orig, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(orig, p)
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, rel), b, 0o644)
	})
}

// ---------- серверный режим: у каждого пользователя свой каталог ----------

type ServerStore struct {
	dataDir string
	pf      progressFiles
}

func (s *ServerStore) userDir(user string) string {
	return filepath.Join(s.dataDir, "users", user)
}

func (s *ServerStore) LoadProgress(user string) (*Progress, error) {
	m := s.pf.lock(user)
	m.Lock()
	defer m.Unlock()
	return readProgress(filepath.Join(s.userDir(user), "progress.json"))
}

func (s *ServerStore) UpdateProgress(user string, fn func(*Progress)) (*Progress, error) {
	m := s.pf.lock(user)
	m.Lock()
	defer m.Unlock()
	path := filepath.Join(s.userDir(user), "progress.json")
	p, err := readProgress(path)
	if err != nil {
		return nil, err
	}
	fn(p)
	p.Updated = now()
	return p, writeJSONFile(path, p)
}

func (s *ServerStore) codeDir(user, id string) string {
	return filepath.Join(s.userDir(user), "code", filepath.FromSlash(id))
}

func (s *ServerStore) UserCode(user, id string) (map[string]string, error) {
	dir := s.codeDir(user, id)
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		files[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	return files, err
}

func (s *ServerStore) SaveCode(user, id string, files map[string]string) error {
	base, err := exerciseDir("exercises", id)
	if err != nil {
		return err
	}
	dir := s.codeDir(user, id)
	for name, content := range files {
		// Сохранять можно только файлы, которые есть в заготовке.
		if _, err := os.Stat(filepath.Join(base, filepath.FromSlash(name))); err != nil {
			return errors.New("файл не найден: " + name)
		}
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func (s *ServerStore) ResetCode(user, id string) error {
	if !reID.MatchString(id) {
		return errors.New("некорректный id")
	}
	return os.RemoveAll(s.codeDir(user, id))
}

// validCodeName — можно ли пользователю сохранять файл с таким именем.
func validCodeName(name string) bool {
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(name)))
	return clean == name && strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") &&
		!strings.HasPrefix(name, "../") && !strings.HasPrefix(name, "/") && !strings.Contains(name, ":") &&
		!strings.Contains(name, "testdata/")
}
