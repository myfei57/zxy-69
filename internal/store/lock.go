package store

import (
	"os"
	"path/filepath"
	"sync"
)

type FileStore struct {
	dir string
	mu  sync.Mutex
}

func (s *FileStore) Acquire(name string) (func(), error) {
	s.mu.Lock()
	path := filepath.Join(s.dir, name+".lock")
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		s.mu.Unlock()
		return nil, err
	}
	_ = file.Close()
	return s.mu.Unlock, nil
}
