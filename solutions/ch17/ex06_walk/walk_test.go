package walk

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// makeTree создаёт в t.TempDir() файлы: путь (со слешами) → содержимое.
func makeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for p, content := range files {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestScan(t *testing.T) {
	root := makeTree(t, map[string]string{
		"main.go":                   "package main\n",            // 13
		"README":                    "readme",                    // 6
		"docs/guide.MD":             "# guide",                   // 7
		"docs/api/v1.md":            strings.Repeat("a", 100),    // 100
		"internal/db/db.go":         strings.Repeat("b", 100),    // 100 (равен v1.md, но путь больше)
		"internal/db/db_test.go":    "package db",                // 10
		".git/objects/aa":           strings.Repeat("x", 10_000), // скрытое — пропустить
		".env":                      "SECRET=1",                  // скрытое — пропустить
		"docs/.drafts/secret.md":    "черновик",                  // скрытое — пропустить
		"web/static/app.min.JS":     "console.log(1)",            // 14
		"web/static/.cache/big.bin": strings.Repeat("z", 50_000), // скрытое — пропустить
	})
	if err := os.MkdirAll(filepath.Join(root, "empty", "nested"), 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := Scan(root)
	if err != nil {
		t.Fatalf("Scan: неожиданная ошибка: %v", err)
	}
	// Каталоги: docs, docs/api, internal, internal/db, web, web/static, empty, empty/nested.
	if got.Files != 7 || got.Dirs != 8 {
		t.Errorf("Files=%d Dirs=%d, ожидалось Files=7 Dirs=8", got.Files, got.Dirs)
	}
	if want := int64(13 + 6 + 7 + 100 + 100 + 10 + 14); got.TotalSize != want {
		t.Errorf("TotalSize = %d, ожидалось %d", got.TotalSize, want)
	}
	wantExt := map[string]int{".go": 3, "": 1, ".md": 2, ".js": 1}
	if !maps.Equal(got.ByExt, wantExt) {
		t.Errorf("ByExt = %v, ожидалось %v", got.ByExt, wantExt)
	}
	if got.Largest != "docs/api/v1.md" {
		t.Errorf("Largest = %q, ожидалось %q (при равенстве размеров — меньший путь, слеши /)", got.Largest, "docs/api/v1.md")
	}
}

func TestScanEmpty(t *testing.T) {
	got, err := Scan(t.TempDir())
	if err != nil {
		t.Fatalf("Scan(пустой): неожиданная ошибка: %v", err)
	}
	if got.Files != 0 || got.Dirs != 0 || got.TotalSize != 0 || got.Largest != "" || len(got.ByExt) != 0 {
		t.Errorf("Scan(пустой каталог) = %+v, ожидался пустой отчёт", got)
	}
}

func TestScanMissing(t *testing.T) {
	if _, err := Scan(filepath.Join(t.TempDir(), "нет-такого")); err == nil {
		t.Error("Scan несуществующего каталога должен вернуть ошибку")
	}
}

func TestFindByExtMapFS(t *testing.T) {
	fsys := fstest.MapFS{
		"a.txt":              {Data: []byte("1")},
		"b.TXT":              {Data: []byte("2")},
		"notes/c.txt":        {Data: []byte("3")},
		"notes/c.txt.bak":    {Data: []byte("4")},
		"notes/deep/d.txt":   {Data: []byte("5")},
		".hidden/e.txt":      {Data: []byte("6")},
		"notes/.f.txt":       {Data: []byte("7")},
		"img/photo.png":      {Data: []byte("8")},
		"txt/readme":         {Data: []byte("9")},
		"notes/deep/z/y.txt": {Data: []byte("10")},
	}
	got, err := FindByExt(fsys, ".txt")
	if err != nil {
		t.Fatalf("FindByExt: неожиданная ошибка: %v", err)
	}
	want := []string{"a.txt", "b.TXT", "notes/c.txt", "notes/deep/d.txt", "notes/deep/z/y.txt"}
	if !slices.Equal(got, want) {
		t.Errorf("FindByExt(.txt) = %q,\nожидалось %q", got, want)
	}

	got, err = FindByExt(fsys, ".go")
	if err != nil || len(got) != 0 {
		t.Errorf("FindByExt(.go) = %q, %v; ожидался пустой результат", got, err)
	}
}

func TestFindByExtDirFS(t *testing.T) {
	root := makeTree(t, map[string]string{
		"x/one.md":     "1",
		"two.md":       "2",
		".git/HEAD.md": "3",
		"three.go":     "4",
	})
	got, err := FindByExt(os.DirFS(root), ".MD")
	if err != nil {
		t.Fatalf("FindByExt(os.DirFS): неожиданная ошибка: %v", err)
	}
	if want := []string{"two.md", "x/one.md"}; !slices.Equal(got, want) {
		t.Errorf("FindByExt(os.DirFS, .MD) = %q, ожидалось %q", got, want)
	}
}
