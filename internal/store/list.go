package store

import (
	"os"
	"path/filepath"
	"strings"
)

func (s *FileStore) Keys() []string {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil
	}
	out := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		out = append(out, strings.TrimSuffix(entry.Name(), ".json"))
	}
	return out
}

func (s *FileStore) Delete(name string) error {
	return os.Remove(filepath.Join(s.dir, name+".json"))
}
