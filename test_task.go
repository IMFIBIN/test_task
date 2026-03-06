// Петров Д.А.

package main

import "sync"

type safeMap struct {
	mu          sync.Mutex
	data        map[int]int
	accessCount int
	addCount    int
}

func NewSafeMap() *safeMap {
	return &safeMap{
		data: make(map[int]int),
	}
}

func (m *safeMap) Access(key int) int {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.accessCount++

	val, ok := m.data[key]
	if !ok {
		m.addCount++
		m.data[key] = 0
		val = 0
	}

	return val
}

func (m *safeMap) Set(key int, value int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.data[key] = value
}

func (m *safeMap) Get(key int) int {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.data[key]
}

func (m *safeMap) Stats() (int, int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.accessCount, m.addCount
}