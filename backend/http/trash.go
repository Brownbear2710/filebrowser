package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/gtsteffaniak/filebrowser/backend/adapters/fs/files"
	"github.com/gtsteffaniak/filebrowser/backend/indexing"
	"github.com/gtsteffaniak/go-logger/logger"
)

type trashItemResponse struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Original string `json:"original_path"`
}

// trashGetHandler lists files in the recycle bin
func trashGetHandler(w http.ResponseWriter, r *http.Request, data *requestContext) (int, error) {
	source := r.URL.Query().Get("source")

	if source == "" {
		return http.StatusBadRequest, fmt.Errorf("source is required")
	}

	idx := indexing.GetIndex(source)
	if idx == nil {
		return http.StatusInternalServerError, fmt.Errorf("could not get index")
	}

	trashDir := filepath.Join(idx.Path, ".trash")
	store := files.NewTrashStore(trashDir)
	metadata := store.List()

	items := []trashItemResponse{}
	for trashedName, meta := range metadata {
		items = append(items, trashItemResponse{
			Name:     meta.OriginalName,
			Path:     filepath.Join(trashDir, trashedName),
			Original: meta.OriginalPath,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(items); err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}

// trashRestoreHandler restores a file from the recycle bin
func trashRestoreHandler(w http.ResponseWriter, r *http.Request, data *requestContext) (int, error) {
	source := r.URL.Query().Get("source")
	trashedPath := r.URL.Query().Get("path")

	if source == "" || trashedPath == "" {
		return http.StatusBadRequest, fmt.Errorf("source and path are required")
	}

	if err := files.RestoreFile(source, trashedPath); err != nil {
		logger.Errorf("failed to restore file: %v", err)
		return http.StatusInternalServerError, err
	}

	return http.StatusOK, nil
}

// trashDeleteHandler permanently deletes a file from the recycle bin
func trashDeleteHandler(w http.ResponseWriter, r *http.Request, data *requestContext) (int, error) {
	source := r.URL.Query().Get("source")
	trashedPath := r.URL.Query().Get("path")

	if source == "" || trashedPath == "" {
		return http.StatusBadRequest, fmt.Errorf("source and path are required")
	}

	if err := files.DeleteFiles(source, trashedPath, false); err != nil {
		logger.Errorf("failed to permanently delete file: %v", err)
		return http.StatusInternalServerError, err
	}

	return http.StatusOK, nil
}
