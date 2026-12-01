package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// ---------- модель курса ----------

type Exercise struct {
	ID      string `json:"id"`      // "ch05/ex03_rotate"
	Chapter string `json:"chapter"` // "ch05"
	Title   string `json:"title"`
	Stars   int    `json:"stars"`
}

// Section — раздел главы (заголовок уровня ##).
type Section struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Kind  string `json:"kind"` // content | intro | questions | exercises
}

type Chapter struct {
	Slug      string     `json:"slug"` // "05-arrays-slices"
	Key       string     `json:"key"`  // "ch05" ("" у приложения)
	Num       int        `json:"num"`  // 0 — приложение
	Title     string     `json:"title"`
	Sections  []Section  `json:"sections"`
	Questions int        `json:"questions"`
	Exercises []Exercise `json:"exercises"`
	markdown  string
}

type File struct {
	Name     string `json:"name"`
	Content  string `json:"content"`
	ReadOnly bool   `json:"readOnly"`
}

// ---------- загрузка с кэшем ----------

type courseCache struct {
	mu       sync.Mutex
	stamp    string
	chapters []*Chapter
}

var course courseCache

func (c *courseCache) get() ([]*Chapter, error) {
	stamp, err := courseStamp()
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if stamp == c.stamp && c.chapters != nil {
		return c.chapters, nil
	}
	chs, err := loadCourse()
	if err != nil {
		return nil, err
	}
	c.stamp, c.chapters = stamp, chs
	return chs, nil
}

// courseStamp меняется, когда меняется любая глава или набор упражнений.
func courseStamp() (string, error) {
	var b strings.Builder
	for _, pat := range []string{"chapters/*.md", "exercises/ch*/ex*"} {
		m, err := filepath.Glob(pat)
		if err != nil {
			return "", err
		}
		for _, p := range m {
			st, err := os.Stat(p)
			if err == nil {
				fmt.Fprintf(&b, "%s:%d:%d;", p, st.Size(), st.ModTime().UnixNano())
			}
		}
	}
	return b.String(), nil
}

var (
	reListItem = regexp.MustCompile(`\*\*\s*(?:Упражнение\s+|Проект\s+)?([\d.]+)\s*[.:—-]?\s*([^*]+?)\*\*\s*(⭐*)[^\n]*?` + "`exercises/(ch\\d+/[^`/]+)`")
	reHeader   = regexp.MustCompile(`^//\s*(?:Итоговый\s+)?(?:[Уу]пражнение|[Пп]роект)\s+([\d.]+)\s*[—-]\s*(.+)$`)
	reID       = regexp.MustCompile(`^ch\d{2}/ex\d{2}_[a-z0-9_]+$`)
)

func loadCourse() ([]*Chapter, error) {
	mds, err := filepath.Glob("chapters/*.md")
	if err != nil {
		return nil, err
	}
	sort.Strings(mds)

	exByCh := map[string][]string{}
	chDirs, _ := filepath.Glob("exercises/ch*")
	for _, cd := range chDirs {
		exDirs, _ := filepath.Glob(filepath.Join(cd, "ex*"))
		sort.Strings(exDirs)
		for _, ed := range exDirs {
			if tests, _ := filepath.Glob(filepath.Join(ed, "*_test.go")); len(tests) > 0 {
				exByCh[filepath.Base(cd)] = append(exByCh[filepath.Base(cd)], filepath.Base(cd)+"/"+filepath.Base(ed))
			}
		}
	}

	var out []*Chapter
	for _, md := range mds {
		data, err := os.ReadFile(md)
		if err != nil {
			return nil, err
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		slug := strings.TrimSuffix(filepath.Base(md), ".md")
		ch := &Chapter{Slug: slug, Title: slug, Exercises: []Exercise{}, markdown: text}
		if n, err := strconv.Atoi(strings.SplitN(slug, "-", 2)[0]); err == nil {
			ch.Num = n
			ch.Key = fmt.Sprintf("ch%02d", n)
		}
		ch.Title, ch.Sections, ch.Questions = parseChapter(text)
		if ch.Title == "" {
			ch.Title = slug
		}
		meta := map[string]Exercise{}
		for _, m := range reListItem.FindAllStringSubmatch(text, -1) {
			if _, ok := meta[m[4]]; !ok {
				meta[m[4]] = Exercise{Title: strings.TrimSpace(m[1] + " " + strings.TrimSpace(m[2])), Stars: strings.Count(m[3], "⭐")}
			}
		}
		for _, id := range exByCh[ch.Key] {
			e := meta[id]
			e.ID, e.Chapter = id, ch.Key
			if e.Title == "" {
				e.Title = headerTitle(id)
			}
			ch.Exercises = append(ch.Exercises, e)
		}
		out = append(out, ch)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Num != 0 && out[j].Num == 0 })
	return out, nil
}

// parseChapter находит заголовок главы, разделы (##, вне блоков кода) и число вопросов
// для самопроверки (<details> в разделе вопросов).
func parseChapter(md string) (title string, sections []Section, questions int) {
	seen := map[string]int{}
	inFence := false
	fence := ""
	cur := ""
	sections = []Section{}
	for _, line := range strings.Split(md, "\n") {
		t := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			mark := t[:3]
			if !inFence {
				inFence, fence = true, mark
			} else if mark == fence {
				inFence = false
			}
			continue
		}
		if inFence {
			continue
		}
		if title == "" && strings.HasPrefix(line, "# ") {
			title = strings.TrimSpace(line[2:])
			continue
		}
		if strings.HasPrefix(line, "## ") {
			h := strings.TrimSpace(strings.TrimRight(line[3:], "#"))
			id := slugify(h)
			if n := seen[id]; n > 0 {
				seen[id]++
				id = fmt.Sprintf("%s-%d", id, n)
			} else {
				seen[id] = 1
			}
			kind := "content"
			low := strings.ToLower(stripMD(h))
			switch {
			case strings.Contains(low, "что ты узнаешь"):
				kind = "intro"
			case strings.Contains(low, "вопросы для самопроверки") || strings.Contains(low, "вопросы с собеседован"):
				kind = "questions"
			case strings.HasPrefix(low, "упражнения") || strings.Contains(low, "📝 практика"):
				kind = "exercises"
			}
			cur = kind
			sections = append(sections, Section{ID: id, Title: stripMD(h), Kind: kind})
			continue
		}
		if cur == "questions" {
			questions += strings.Count(line, "<details")
		}
	}
	return title, sections, questions
}

var reMDInline = regexp.MustCompile("[`*_]")

func stripMD(s string) string { return strings.TrimSpace(reMDInline.ReplaceAllString(s, "")) }

func slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(stripMD(s)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			dash = false
		case unicode.IsSpace(r) || r == '-' || r == '.' || r == '/':
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	id := strings.Trim(b.String(), "-")
	if id == "" {
		id = "section"
	}
	return id
}

func chapterBySlug(slug string) (*Chapter, error) {
	chs, err := course.get()
	if err != nil {
		return nil, err
	}
	for _, c := range chs {
		if c.Slug == slug {
			return c, nil
		}
	}
	return nil, errors.New("глава не найдена")
}

func headerTitle(id string) string {
	files, _ := readExerciseDir(filepath.Join("exercises", filepath.FromSlash(id)))
	for _, f := range files {
		if m := reHeader.FindStringSubmatch(firstLine(f.Content)); m != nil {
			return m[1] + " " + strings.TrimSpace(m[2])
		}
	}
	return id
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return strings.TrimSpace(line)
}

// ---------- файлы упражнений ----------

func exerciseDir(base, id string) (string, error) {
	if !reID.MatchString(id) {
		return "", errors.New("некорректный id упражнения")
	}
	dir := filepath.Join(base, filepath.FromSlash(id))
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return "", errors.New("упражнение не найдено")
	}
	return dir, nil
}

// readExerciseDir возвращает .go-файлы каталога: главный (с условием) первым,
// затем остальные редактируемые, затем тесты (только чтение). testdata пропускается.
func readExerciseDir(dir string) ([]File, error) {
	var code, tests []File
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "testdata" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		f := File{Name: filepath.ToSlash(rel), Content: string(b)}
		if strings.HasSuffix(p, "_test.go") {
			f.ReadOnly = true
			tests = append(tests, f)
		} else {
			code = append(code, f)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sortCode(code)
	return append(code, tests...), nil
}

func sortCode(code []File) {
	sort.SliceStable(code, func(i, j int) bool {
		ci, cj := reHeader.MatchString(firstLine(code[i].Content)), reHeader.MatchString(firstLine(code[j].Content))
		if ci != cj {
			return ci
		}
		return strings.Count(code[i].Name, "/") < strings.Count(code[j].Name, "/")
	})
}

// allExerciseFiles — все файлы каталога упражнения (включая testdata), пути относительно корня модуля.
func allExerciseFiles(dir string) (map[string]string, error) {
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(p)] = string(b)
		return nil
	})
	return files, err
}

// taskText — условие: ведущий комментарий главного файла.
func taskText(files []File) string {
	if len(files) == 0 {
		return ""
	}
	var b strings.Builder
	for _, line := range strings.Split(files[0].Content, "\n") {
		t := strings.TrimRight(line, "\r")
		if !strings.HasPrefix(t, "//") {
			break
		}
		t = strings.TrimPrefix(strings.TrimPrefix(t, "//"), " ")
		b.WriteString(t + "\n")
	}
	return strings.TrimSpace(b.String())
}

// backupOriginals сохраняет исходные заготовки (локальный режим, кнопка «Сбросить»).
func backupOriginals(stateDir string) error {
	return filepath.WalkDir("exercises", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		dst := filepath.Join(stateDir, "originals", p)
		if _, err := os.Stat(dst); err == nil {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0o644)
	})
}

func now() int64 { return time.Now().Unix() }
