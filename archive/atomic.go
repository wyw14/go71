package archive

import (
	"errors"
	"example.com/go71/record"
)

var ErrNotFound = errors.New("retention item not found")

func (s *Store) Update(id string, fn func(*record.RetentionRecord) error) error {
	s.mu.Lock(); defer s.mu.Unlock()
	current, ok := s.items[id]
	if !ok { return ErrNotFound }
	work := current.Clone()
	if err := fn(&work); err != nil { return err }
	s.items[id] = work.Clone()
	return nil
}
