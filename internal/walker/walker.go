package walker

import (
	"io/fs"
	"path/filepath"

	"github.com/wicakson0/lockr/internal/dirlist"
)

func walk(dirlist *dirlist.DirList) error {
	err := filepath.WalkDir(dirlist.RootPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		dirlist.AddPath(path)
		return nil
	})

	return err
}
