// Упражнение 17.6 — Обход дерева файлов (решение)
package walk

import (
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Report — сводка по дереву каталогов.
type Report struct {
	Files     int
	Dirs      int
	TotalSize int64
	ByExt     map[string]int
	Largest   string
}

// isHidden сообщает, скрытое ли имя. Корни "." и ".." скрытыми не считаем.
func isHidden(name string) bool {
	return strings.HasPrefix(name, ".") && name != "." && name != ".."
}

// Scan обходит дерево root и собирает Report.
func Scan(root string) (Report, error) {
	rep := Report{ByExt: map[string]int{}}
	var largestSize int64 = -1

	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			// Ошибка доступа (в т.ч. отсутствие root) — прерываем обход.
			return err
		}
		if p == root {
			return nil // сам корень не считаем и не проверяем на «скрытость»
		}
		if isHidden(d.Name()) {
			if d.IsDir() {
				return fs.SkipDir // пропустить каталог со всем содержимым
			}
			return nil
		}
		if d.IsDir() {
			rep.Dirs++
			return nil
		}
		if !d.Type().IsRegular() {
			return nil // симлинки, сокеты и т.п. не считаем
		}

		// WalkDir не делает stat на каждый файл (в отличие от старого Walk) —
		// поэтому он быстрее. Info() мы вызываем только там, где нужен размер.
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		size := info.Size()
		rep.Files++
		rep.TotalSize += size
		rep.ByExt[strings.ToLower(filepath.Ext(p))]++
		if size > largestSize || (size == largestSize && rel < rep.Largest) {
			largestSize, rep.Largest = size, rel
		}
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	return rep, nil
}

// FindByExt возвращает отсортированные пути файлов с расширением ext.
func FindByExt(fsys fs.FS, ext string) ([]string, error) {
	var found []string
	// fs.WalkDir работает с любой fs.FS; пути в ней всегда со слешами "/",
	// поэтому для расширения используем path.Ext, а не filepath.Ext.
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p != "." && isHidden(d.Name()) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !d.IsDir() && strings.EqualFold(path.Ext(p), ext) {
			found = append(found, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// WalkDir идёт в лексическом порядке внутри каталога, но итоговый порядок
	// («a/z» раньше «b») — не то же самое, что сортировка строк. Сортируем явно.
	slices.Sort(found)
	return found, nil
}
