package lru

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func keys[K comparable, V any](c *Cache[K, V]) []K {
	var out []K
	for k := range c.Keys() {
		out = append(out, k)
		if len(out) > 1000 {
			break
		}
	}
	return out
}

func TestBasic(t *testing.T) {
	c := New[string, int](2)
	if c == nil {
		t.Fatal("New вернул nil")
	}
	if _, ok := c.Get("a"); ok {
		t.Errorf("Get в пустом кэше должен вернуть false")
	}
	c.Put("a", 1)
	c.Put("b", 2)
	if v, ok := c.Get("a"); v != 1 || !ok {
		t.Errorf(`Get("a") = (%d, %v), ожидалось (1, true)`, v, ok)
	}
	// "a" только что использован, значит вытеснен будет "b".
	c.Put("c", 3)
	if _, ok := c.Get("b"); ok {
		t.Errorf(`"b" должен быть вытеснен как давно неиспользуемый`)
	}
	if c.Len() != 2 {
		t.Errorf("Len() = %d, ожидалось 2", c.Len())
	}
	if got := keys(c); !reflect.DeepEqual(got, []string{"c", "a"}) {
		t.Errorf("Keys() = %v, ожидалось [c a] (от свежего к старому)", got)
	}
}

func TestUpdateAndOrder(t *testing.T) {
	c := New[int, string](3)
	for i := 1; i <= 3; i++ {
		c.Put(i, fmt.Sprint("v", i))
	}
	c.Put(1, "new") // обновление: не увеличивает размер, делает 1 свежим
	if c.Len() != 3 {
		t.Errorf("после обновления Len() = %d, ожидалось 3", c.Len())
	}
	if got := keys(c); !reflect.DeepEqual(got, []int{1, 3, 2}) {
		t.Errorf("Keys() = %v, ожидалось [1 3 2]", got)
	}
	if v, _ := c.Peek(2); v != "v2" {
		t.Errorf("Peek(2) = %q, ожидалось v2", v)
	}
	if got := keys(c); !reflect.DeepEqual(got, []int{1, 3, 2}) {
		t.Errorf("Peek не должен менять порядок: Keys() = %v", got)
	}
	c.Put(4, "v4") // вытесняет 2
	if _, ok := c.Peek(2); ok {
		t.Errorf("2 должен быть вытеснен")
	}
	var pairs []string
	for k, v := range c.All() {
		pairs = append(pairs, fmt.Sprintf("%d=%s", k, v))
	}
	if want := []string{"4=v4", "1=new", "3=v3"}; !reflect.DeepEqual(pairs, want) {
		t.Errorf("All() = %v, ожидалось %v", pairs, want)
	}
}

func TestEvictCallback(t *testing.T) {
	var evicted []string
	c := New[string, int](2).OnEvict(func(k string, v int) {
		evicted = append(evicted, fmt.Sprintf("%s:%d", k, v))
	})
	if c == nil {
		t.Fatal("OnEvict должен вернуть кэш")
	}
	c.Put("x", 1)
	c.Put("y", 2)
	c.Put("z", 3)
	c.Get("y")
	c.Put("w", 4)
	if want := []string{"x:1", "z:3"}; !reflect.DeepEqual(evicted, want) {
		t.Errorf("вытеснены %v, ожидалось %v", evicted, want)
	}
}

func TestDelete(t *testing.T) {
	c := New[int, int](3)
	c.Put(1, 1)
	c.Put(2, 2)
	c.Put(3, 3)
	if !c.Delete(2) || c.Delete(2) {
		t.Errorf("Delete(2) должен вернуть true, а повторный — false")
	}
	if !c.Delete(3) { // голова списка
		t.Errorf("Delete(3) = false")
	}
	if !c.Delete(1) { // последний элемент
		t.Errorf("Delete(1) = false")
	}
	if c.Len() != 0 || len(keys(c)) != 0 {
		t.Errorf("после удаления всего: Len=%d, Keys=%v", c.Len(), keys(c))
	}
	c.Put(5, 5)
	if got := keys(c); !reflect.DeepEqual(got, []int{5}) {
		t.Errorf("после опустошения кэш должен работать: Keys() = %v", got)
	}
}

func TestCapacityOne(t *testing.T) {
	c := New[string, bool](0) // приводится к 1
	c.Put("a", true)
	c.Put("b", true)
	if got := keys(c); !reflect.DeepEqual(got, []string{"b"}) {
		t.Errorf("кэш ёмкости 1: Keys() = %v, ожидалось [b]", got)
	}
}

func TestEarlyBreak(t *testing.T) {
	c := New[int, int](5)
	for i := range 5 {
		c.Put(i, i*i)
	}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("паника при break: %v", r)
		}
	}()
	for range c.Keys() {
		break
	}
	for range c.All() {
		break
	}
	if got := slices.Collect(c.Keys()); !reflect.DeepEqual(got, []int{4, 3, 2, 1, 0}) {
		t.Errorf("Keys() = %v, ожидалось [4 3 2 1 0]", got)
	}
}
