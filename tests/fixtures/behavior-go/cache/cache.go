// Package cache 是与 stats 路径不相交的第二个模块，用于并行任务验收。
package cache

type Store struct {
	entries map[string]string
}

func New() *Store {
	return &Store{entries: map[string]string{}}
}

func (s *Store) Put(k, v string) {
	s.entries[k] = v
}

func (s *Store) Get(k string) (string, bool) {
	v, ok := s.entries[k]
	return v, ok
}
