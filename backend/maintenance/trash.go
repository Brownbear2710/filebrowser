package maintenance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/gtsteffaniak/filebrowser/backend/adapters/fs/files"
	"github.com/gtsteffaniak/filebrowser/backend/common/settings"
	"github.com/gtsteffaniak/filebrowser/backend/indexing"
	"github.com/robfig/cron/v3"
)

func RunTrashCleaner() {
	c := cron.New()
	_, err := c.AddFunc("0 0 * * *", performTrashCleanup)
	if err != nil {
		return
	}
	c.Start()
}

func performTrashCleanup() {
	threshold := time.Now().AddDate(0, 0, -30)

	for _, source := range settings.Config.Server.SourceMap {
		idx := indexing.GetIndex(source.Name)
		if idx == nil {
			continue
		}

		trashDir := filepath.Join(idx.Path, ".trash")
		metadataPath := filepath.Join(trashDir, "metadata.json")

		data, err := os.ReadFile(metadataPath)
		if err != nil {
			continue
		}

		var manifest map[string]files.TrashMetadata
		if json.Unmarshal(data, &manifest) != nil {
			continue
		}

		for fileName, meta := range manifest {
			if meta.DeletedAt.Before(threshold) {
				trashPath := filepath.Join(trashDir, fileName)
				
				isDir := false
				if info, err := os.Stat(trashPath); err == nil {
					isDir = info.IsDir()
				}
				
				// Use the existing DeleteFiles function for actual deletion and cleanup
				files.DeleteFiles(source.Name, trashPath, isDir)
			}
		}
	}
}
