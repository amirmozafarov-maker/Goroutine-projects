package main

import (
	"sync"
)

// элемент двусвязного списка
type cacheItem[K comparable, V any] struct {
	key   K
	value V
	prev  *cacheItem[K, V]
	next  *cacheItem[K, V]
}

// Cache представляет собой LRU-кэш с поддержкой generics
type Cache[K comparable, V any] struct {
	mu       sync.RWMutex
	capacity int
	items    map[K]*cacheItem[K, V]
	head     *cacheItem[K, V] // самый свежий элемент
	tail     *cacheItem[K, V] // самый старый элемент
}

// NewCache создает новый кэш с указанной ёмкостью
func NewCache[K comparable, V any](capacity int) *Cache[K, V] {
	if capacity <= 0 {
		capacity = 1
	}
	return &Cache[K, V]{
		capacity: capacity,
		items:    make(map[K]*cacheItem[K, V]),
	}
}

// Set добавляет или обновляет элемент в кэше
func (c *Cache[K, V]) Set(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// если элемент уже существует
	if item, exists := c.items[key]; exists {
		item.value = value
		c.moveToFront(item)
		return
	}

	// создаем новый элемент
	newItem := &cacheItem[K, V]{
		key:   key,
		value: value,
	}

	// добавляем в начало
	c.addToFront(newItem)
	c.items[key] = newItem

	// проверяем превышение ёмкости
	if len(c.items) > c.capacity {
		c.removeTail()
	}
}

// Get возвращает элемент по ключу
func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	item, exists := c.items[key]
	if !exists {
		var zero V
		return zero, false
	}

	// перемещаем элемент в начало
	c.moveToFront(item)
	return item.value, true
}

// Clear удаляет все элементы из кэша
func (c *Cache[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[K]*cacheItem[K, V])
	c.head = nil
	c.tail = nil
}

// addToFront добавляет элемент в начало списка
func (c *Cache[K, V]) addToFront(item *cacheItem[K, V]) {
	if c.head == nil {
		c.head = item
		c.tail = item
		return
	}

	item.next = c.head
	c.head.prev = item
	c.head = item
}

// moveToFront перемещает элемент в начало списка
func (c *Cache[K, V]) moveToFront(item *cacheItem[K, V]) {
	if c.head == item {
		return
	}

	// удаляем из текущей позиции
	if item.prev != nil {
		item.prev.next = item.next
	}
	if item.next != nil {
		item.next.prev = item.prev
	}
	if c.tail == item {
		c.tail = item.prev
	}

	// вставляем в начало
	item.prev = nil
	item.next = c.head
	if c.head != nil {
		c.head.prev = item
	}
	c.head = item

	// обновляем tail если необходимо
	if c.tail == nil {
		c.tail = item
	}
}

// removeTail удаляет последний элемент (самый старый)
func (c *Cache[K, V]) removeTail() {
	if c.tail == nil {
		return
	}

	delete(c.items, c.tail.key)

	if c.head == c.tail {
		c.head = nil
		c.tail = nil
		return
	}

	c.tail = c.tail.prev
	if c.tail != nil {
		c.tail.next = nil
	}
}
