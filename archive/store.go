package archive

import (
	"sync"
	"example.com/go71/record"
)

type Store struct {
	mu sync.RWMutex
	items map[string]record.RetentionRecord
}

func New() *Store { return &Store{items: make(map[string]record.RetentionRecord)} }

func (s *Store) Save(e record.RetentionRecord) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (record.RetentionRecord, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
