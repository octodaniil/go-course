// Упражнение 14.9 — Свой singleflight (решение)
package singleflight

import (
	"errors"
	"sync"
)

// errFnPanicked получают ждущие, если fn запаниковала или вызвала runtime.Goexit.
var errFnPanicked = errors.New("singleflight: fn завершилась аварийно")

// call — один вызов fn «в полёте».
type call[V any] struct {
	wg   sync.WaitGroup // на ней ждут присоединившиеся вызовы
	val  V              // результат; пишется до wg.Done(), читается после wg.Wait()
	err  error
	dups int // сколько вызовов присоединилось; защищено Group.mu
}

// Group склеивает одновременные вызовы с одинаковым ключом.
// Нулевое значение готово к работе.
type Group[V any] struct {
	mu sync.Mutex          // защищает m и call.dups
	m  map[string]*call[V] // ключ → вызов в процессе
}

// Do выполняет fn для key не более одного раза на все одновременные вызовы.
func (g *Group[V]) Do(key string, fn func() (V, error)) (v V, err error, shared bool) {
	g.mu.Lock()
	if g.m == nil {
		g.m = make(map[string]*call[V]) // ленивая инициализация: нулевой Group работает
	}
	if c, ok := g.m[key]; ok {
		// Вызов уже идёт — присоединяемся и ждём его результата.
		c.dups++
		g.mu.Unlock()
		c.wg.Wait()
		// wg.Done() синхронизирован перед возвратом из Wait, поэтому c.val и
		// c.err, записанные до Done, здесь гарантированно видны.
		return c.val, c.err, true
	}
	c := new(call[V])
	c.wg.Add(1) // до публикации в map — иначе присоединившийся мог бы вызвать Wait раньше Add
	g.m[key] = c
	g.mu.Unlock() // fn выполняем БЕЗ мьютекса: другие ключи не должны ждать

	normal := false
	defer func() {
		if !normal {
			c.err = errFnPanicked // ждущие не зависнут и узнают о сбое; паника пойдёт дальше
		}
		g.mu.Lock()
		delete(g.m, key) // освобождаем ключ: singleflight — не кэш
		shared = c.dups > 0
		g.mu.Unlock()
		c.wg.Done() // будим присоединившихся (после записи результата)
	}()

	c.val, c.err = fn()
	normal = true
	return c.val, c.err, false // shared выставит defer
}
