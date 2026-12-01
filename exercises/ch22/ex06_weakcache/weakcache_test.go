//go:build go1.24

package weakcache

import (
	"runtime"
	"testing"
	"time"
)

// Image — «тяжёлое» значение. Достаточно большое и с указателем, чтобы
// аллокатор не упаковывал такие объекты по несколько в один слот (для
// крошечных объектов без указателей очистка может не запуститься вовсе).
type Image struct {
	Name   string
	Pixels [256]byte
}

// eventually многократно запускает GC и проверяет cond, пока не истечёт время.
func eventually(cond func() bool) bool {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		runtime.GC()
		if cond() {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return cond()
}

//go:noinline
func store(c *Cache[string, Image], key, name string) {
	c.Set(key, &Image{Name: name}) // единственная сильная ссылка умирает при выходе
}

func TestSetGet(t *testing.T) {
	c := New[string, Image]()
	img := &Image{Name: "cat.png"}
	c.Set("cat", img)

	got, ok := c.Get("cat")
	if !ok || got != img {
		t.Fatalf("Get(cat) = %p, %v; ожидалось %p, true (тот же указатель)", got, ok, img)
	}
	if got, ok := c.Get("dog"); ok || got != nil {
		t.Errorf("Get(dog) = %p, %v; ожидалось nil, false", got, ok)
	}
	if n := c.Len(); n != 1 {
		t.Errorf("Len() = %d, ожидалось 1", n)
	}
	runtime.KeepAlive(img)
}

func TestLiveValueSurvivesGC(t *testing.T) {
	c := New[string, Image]()
	img := &Image{Name: "keep.png"}
	c.Set("keep", img)
	for range 3 {
		runtime.GC()
	}
	if got, ok := c.Get("keep"); !ok || got != img {
		t.Errorf("после GC Get(keep) = %p, %v; живое значение должно остаться в кэше", got, ok)
	}
	runtime.KeepAlive(img)
}

func TestDeadValueDisappears(t *testing.T) {
	c := New[string, Image]()
	store(c, "tmp", "tmp.png")
	if c.Len() != 1 {
		t.Fatalf("после Set Len() = %d, ожидалось 1", c.Len())
	}
	if !eventually(func() bool { _, ok := c.Get("tmp"); return !ok }) {
		t.Fatalf("Get(tmp) всё ещё находит значение, хотя сильных ссылок нет — кэш держит его сильной ссылкой?")
	}
	if !eventually(func() bool { return c.Len() == 0 }) {
		t.Errorf("Len() = %d, ожидалось 0: запись о собранном значении не удалена (нужен runtime.AddCleanup)", c.Len())
	}
}

func TestReplaceKeepsNewValue(t *testing.T) {
	c := New[string, Image]()
	store(c, "k", "old.png") // старое значение умрёт
	fresh := &Image{Name: "new.png"}
	c.Set("k", fresh)
	// Очистка старого значения не должна удалить запись с новым живым.
	for range 5 {
		runtime.GC()
		time.Sleep(5 * time.Millisecond)
	}
	if got, ok := c.Get("k"); !ok || got != fresh {
		t.Errorf("Get(k) = %v, %v; ожидалось новое значение %q", got, ok, fresh.Name)
	}
	if n := c.Len(); n != 1 {
		t.Errorf("Len() = %d, ожидалось 1", n)
	}
	runtime.KeepAlive(fresh)
}

func TestGetOrCreate(t *testing.T) {
	c := New[string, Image]()
	calls := 0
	create := func() *Image { calls++; return &Image{Name: "logo.png"} }

	a := c.GetOrCreate("logo", create)
	b := c.GetOrCreate("logo", create)
	if a == nil || a != b || calls != 1 {
		t.Fatalf("два GetOrCreate подряд: a=%p b=%p, create вызван %d раз; ожидался один и тот же указатель и 1 вызов", a, b, calls)
	}
	runtime.KeepAlive(a)
	a, b = nil, nil

	// Значение больше никому не нужно — после сборки create вызовется снова.
	if !eventually(func() bool { _, ok := c.Get("logo"); return !ok }) {
		t.Fatalf("значение logo не собрано, хотя ссылок на него нет")
	}
	d := c.GetOrCreate("logo", create)
	if d == nil || calls != 2 {
		t.Errorf("после сборки GetOrCreate: %p, create вызван %d раз; ожидалось новое значение и 2 вызова", d, calls)
	}
	runtime.KeepAlive(d)
}
