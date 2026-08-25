package store

import "path/filepath"

func (s *FileStore) Path(name string) string {
	return filepath.Join(s.dir, name+".json")
}
