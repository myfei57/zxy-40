package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FileStore persists JSON records as individual files under a root directory.
type FileStore struct {
	root string
}

// NewFileStore creates the root directory and returns a store bound to it.
func NewFileStore(root string) (*FileStore, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("create store root: %w", err)
	}
	return &FileStore{root: root}, nil
}

// Path joins record parts into an absolute path inside the store root.
func (s *FileStore) Path(parts ...string) string {
	clean := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			clean = append(clean, part)
		}
	}
	return filepath.Join(append([]string{s.root}, clean...)...)
}

// WriteJSON atomically persists value at the relative path.
func (s *FileStore) WriteJSON(rel string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", rel, err)
	}
	return WriteFileAtomic(s.Path(rel), data)
}

// ReadJSON loads a JSON record from the relative path.
func (s *FileStore) ReadJSON(rel string, value any) error {
	data, err := s.ReadBytes(rel)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, value); err != nil {
		return fmt.Errorf("decode %s: %w", rel, err)
	}
	return nil
}

// WriteBytes atomically persists raw bytes at the relative path.
func (s *FileStore) WriteBytes(rel string, data []byte) error {
	return WriteFileAtomic(s.Path(rel), data)
}

// ReadBytes loads raw bytes from the relative path.
func (s *FileStore) ReadBytes(rel string) ([]byte, error) {
	data, err := os.ReadFile(s.Path(rel))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", rel, err)
	}
	return data, nil
}

// Exists reports whether a file exists at the relative path.
func (s *FileStore) Exists(rel string) bool {
	info, err := os.Stat(s.Path(rel))
	return err == nil && !info.IsDir()
}

// Remove deletes the file at the relative path.
func (s *FileStore) Remove(rel string) error {
	return os.Remove(s.Path(rel))
}

// ListDir returns file names (without directories) under the relative path.
func (s *FileStore) ListDir(rel string) ([]string, error) {
	entries, err := os.ReadDir(s.Path(rel))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("list %s: %w", rel, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}
