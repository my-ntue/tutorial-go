package internal

import "sync"

type SimpleMetrics struct {
	mu     sync.Mutex
	counts map[string]int
}

func NewSimpleMetrics() *SimpleMetrics {
	return &SimpleMetrics{
		counts: make(map[string]int),
	}
}

func (m *SimpleMetrics) Increment(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counts[key]++
}

func (m *SimpleMetrics) GetCount(key string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.counts[key]
}
