package files

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gtsteffaniak/filebrowser/backend/indexing"
	"github.com/gtsteffaniak/go-logger/logger"
)

// RestoreFile moves a trashed file back to its original location.
func RestoreFile(source, trashedAbsPath string) error {
	index := indexing.GetIndex(source)
	if index == nil {
		return fmt.Errorf("could not get index: %v ", source)
	}

	trashDir := filepath.Join(index.Path, ".trash")
	cleanTrashDir := filepath.Clean(trashDir)
	trashedName := filepath.Base(trashedAbsPath)

	store := NewTrashStore(cleanTrashDir)
	meta, ok := store.Get(trashedName)
	if !ok {
		return fmt.Errorf("no metadata found for trashed file: %s", trashedName)
	}

	originalPath := meta.OriginalPath
	if originalPath == "" {
		return fmt.Errorf("original path not found in metadata for: %s", trashedName)
	}

	// Ensure the original directory exists
	originalDir := filepath.Dir(originalPath)
	if err := os.MkdirAll(originalDir, 0755); err != nil {
		return fmt.Errorf("failed to recreate original directory: %w", err)
	}

	// Handle collisions: if original path already exists, append suffix
	finalPath := originalPath
	counter := 1
	for {
		if _, err := os.Stat(finalPath); os.IsNotExist(err) {
			break
		}
		ext := filepath.Ext(originalPath)
		nameOnly := strings.TrimSuffix(originalPath, ext)
		finalPath = fmt.Sprintf("%s_%d%s", nameOnly, counter, ext)
		counter++
	}

	// Perform the restore (move back)
	if err := os.Rename(trashedAbsPath, finalPath); err != nil {
		return fmt.Errorf("failed to restore file: %w", err)
	}

	// Remove metadata
	if err := store.Remove(trashedName); err != nil {
		logger.Errorf("failed to remove metadata after restore for %s: %v", trashedName, err)
	}

	// Refresh index for the restored path and its parent
	if !index.Config.ResolvedRules.IndexingDisabled {
		RefreshIndex(source, filepath.Dir(finalPath), true, false)
		RefreshIndex(source, finalPath, false, false)
	}

	return nil
}
