package main

import (
	"sync"
	"testing"
)

func TestLRUCache_BasicOperations(t *testing.T) {
	cache := NewCache[string, int](3)

	// тестируем Set и Get
	cache.Set("a", 1)
	cache.Set("b", 2)
	cache.Set("c", 3)

	val, ok := cache.Get("a")
	if !ok || val != 1 {
		t.Errorf("Expected (1, true), got (%d, %v)", val, ok)
	}

	val, ok = cache.Get("b")
	if !ok || val != 2 {
		t.Errorf("Expected (2, true), got (%d, %v)", val, ok)
	}

	val, ok = cache.Get("c")
	if !ok || val != 3 {
		t.Errorf("Expected (3, true), got (%d, %v)", val, ok)
	}

	// тестируем получение несуществующего элемента
	val, ok = cache.Get("d")
	if ok {
		t.Errorf("Expected false, got %v", ok)
	}
	var zero int
	if val != zero {
		t.Errorf("Expected zero value %d, got %d", zero, val)
	}
}

func TestLRUCache_Eviction(t *testing.T) {
	cache := NewCache[string, int](3)

	cache.Set("a", 1)
	cache.Set("b", 2)
	cache.Set("c", 3)

	// используем "a" чтобы сделать его свежим
	cache.Get("a")

	// добавляем новый элемент, должен вытесниться "b"
	cache.Set("d", 4)

	// проверяем что "b" удален
	_, ok := cache.Get("b")
	if ok {
		t.Error("Expected 'b' to be evicted, but it still exists")
	}

	// проверяем что остальные элементы на месте
	if _, ok := cache.Get("a"); !ok {
		t.Error("Expected 'a' to exist")
	}
	if _, ok := cache.Get("c"); !ok {
		t.Error("Expected 'c' to exist")
	}
	if _, ok := cache.Get("d"); !ok {
		t.Error("Expected 'd' to exist")
	}
}

func TestLRUCache_UpdateExisting(t *testing.T) {
	cache := NewCache[string, int](2)

	cache.Set("a", 1)
	cache.Set("b", 2)

	// обновляем существующий элемент
	cache.Set("a", 10)

	// добавляем новый, должен вытесниться "b"
	cache.Set("c", 3)

	// проверяем что "b" удален
	_, ok := cache.Get("b")
	if ok {
		t.Error("Expected 'b' to be evicted")
	}

	// проверяем обновленное значение
	val, ok := cache.Get("a")
	if !ok || val != 10 {
		t.Errorf("Expected (10, true), got (%d, %v)", val, ok)
	}

	val, ok = cache.Get("c")
	if !ok || val != 3 {
		t.Errorf("Expected (3, true), got (%d, %v)", val, ok)
	}
}

func TestLRUCache_Clear(t *testing.T) {
	cache := NewCache[string, int](3)

	cache.Set("a", 1)
	cache.Set("b", 2)
	cache.Set("c", 3)

	cache.Clear()

	// проверяем что все элементы удалены
	for _, key := range []string{"a", "b", "c"} {
		_, ok := cache.Get(key)
		if ok {
			t.Errorf("Expected key '%s' to be cleared", key)
		}
	}

	// проверяем что кэш снова работает
	cache.Set("d", 4)
	val, ok := cache.Get("d")
	if !ok || val != 4 {
		t.Errorf("Expected (4, true), got (%d, %v)", val, ok)
	}
}

func TestLRUCache_Concurrency(t *testing.T) {
	cache := NewCache[int, int](100)

	var wg sync.WaitGroup

	// конкурентная запись
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cache.Set(i, i*10)
		}(i)
	}

	// конкурентное чтение
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cache.Get(i)
		}(i)
	}

	wg.Wait()

	// проверяем что данные согласованы
	for i := 0; i < 100; i++ {
		val, ok := cache.Get(i)
		if !ok {
			// некоторые элементы могли быть вытеснены из-за ёмкости
			continue
		}
		if val != i*10 {
			t.Errorf("Expected %d, got %d for key %d", i*10, val, i)
		}
	}
}

func TestLRUCache_DifferentTypes(t *testing.T) {
	// тестируем с разными типами

	// string -> string
	cache1 := NewCache[string, string](2)
	cache1.Set("key", "value")
	val, ok := cache1.Get("key")
	if !ok || val != "value" {
		t.Errorf("Expected (value, true), got (%s, %v)", val, ok)
	}

	// int -> float64
	cache2 := NewCache[int, float64](2)
	cache2.Set(1, 3.14)
	val2, ok := cache2.Get(1)
	if !ok || val2 != 3.14 {
		t.Errorf("Expected (3.14, true), got (%f, %v)", val2, ok)
	}

	// struct -> struct
	type Key struct {
		ID int
	}
	type Value struct {
		Name string
	}
	cache3 := NewCache[Key, Value](2)
	key := Key{ID: 1}
	value := Value{Name: "test"}
	cache3.Set(key, value)
	val3, ok := cache3.Get(key)
	if !ok || val3 != value {
		t.Errorf("Expected (%v, true), got (%v, %v)", value, val3, ok)
	}
}

func TestLRUCache_ZeroCapacity(t *testing.T) {
	cache := NewCache[string, int](0) // должна быть установлена минимальная ёмкость 1

	cache.Set("a", 1)
	val, ok := cache.Get("a")
	if !ok || val != 1 {
		t.Errorf("Expected (1, true), got (%d, %v)", val, ok)
	}
}

// бенчмарк для проверки производительности
func BenchmarkCache_Set(b *testing.B) {
	cache := NewCache[int, int](1000)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Set(i, i)
	}
}

func BenchmarkCache_Get(b *testing.B) {
	cache := NewCache[int, int](1000)
	for i := 0; i < 1000; i++ {
		cache.Set(i, i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Get(i % 1000)
	}
}
