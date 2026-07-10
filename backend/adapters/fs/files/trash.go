package files

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// TrashMetadata stores the original location of a trashed file
type TrashMetadata struct {
	OriginalPath string `json:"original_path"`
	OriginalName string `json:"original_name"`
	IsDir        bool   `json:"is_dir"`
}

// TrashStore handles the persistence of trash metadata in a JSON file
type TrashStore struct {
	path string
	mu   sync.RWMutex
	data map[string]TrashMetadata
}

func NewTrashStore(trashDir string) *TrashStore {
	return &TrashStore{
		path: filepath.Join(trashDir, "metadata.json"),
		data: make(map[string]TrashMetadata),
	}
}

func (s *TrashStore) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := os.Stat(s.path); os.IsNotExist(err) {
		return nil
	}

	bytes, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}

	return json.Unmarshal(bytes, &s.data)
}

func (s *TrashStore) save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	bytes, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.path, bytes, 0644)
}

// Add records a file's original path before it is moved to trash
func (s *TrashStore) Add(trashedName, originalPath, originalName string, isDir bool) error {
	if err := s.load(); err != nil {
		return err
	}

	s.mu.Lock()
	s.data[trashedName] = TrashMetadata{
		OriginalPath: originalPath,
		OriginalName: originalName,
		IsDir:        isDir,
	}
	s.mu.Unlock()

	return s.save()
}

// Remove deletes metadata for a file that has been permanently deleted
func (s *TrashStore) Remove(trashedName string) error {
	if err := s.load(); err != nil {
		return err
	}

	s.mu.Lock()
	delete(s.data, trashedName)
	s.mu.Unlock()

	return s.save()
}

// Get retrieves the original path for a trashed file
func (s *TrashStore) Get(trashedName string) (TrashMetadata, bool) {
	if err := s.load(); err != nil {
		return TrashMetadata{}, false
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	meta, ok := s.data[trashedName]
	return meta, ok
}

// List returns all trashed items and their metadata
func (s *TrashStore) List() map[string]TrashMetadata {
	if err := s.load(); err != nil {
		return make(map[string]TrashMetadata)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	// Return a copy to avoid race conditions
	copy := make(map[string]TrashMetadata)
	for k, v := range s.data {
		copy[k] = v
	}
	return copy
}
