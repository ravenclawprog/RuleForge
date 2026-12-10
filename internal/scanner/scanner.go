package scanner

import (
	"io/fs"
	"path/filepath"
	"ruleforge/internal/logger"
	"slices"
	"strings"
)

func FindCppFiles(rootDir string) ([]string, error) {
	var files []string

	validExts := []string{".h", ".hpp", ".c", ".cpp", ".cc", ".cxx"}

	ignoreDirs := []string{".git", "build", "cmake-build-debug", "vendor", "third_party"}

	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			logger.Errorf("get error at parsing: %s", err)
			return err
		}

		if d.IsDir() {
			if slices.Contains(ignoreDirs, d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(d.Name()))
		if slices.Contains(validExts, ext) {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}
