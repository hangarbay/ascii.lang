package lint

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const defaultSourceDir = "ascii"

var ErrSpecNotFound = errors.New("no .ascii specifications found; create an ascii/ directory or pass explicit paths")

func Discover(paths []string) ([]string, error) {
	var files []string
	if len(paths) == 0 {
		info, err := os.Stat(defaultSourceDir)
		if err != nil || !info.IsDir() {
			return nil, ErrSpecNotFound
		}
		err = filepath.WalkDir(defaultSourceDir, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			if strings.HasSuffix(path, ".ascii") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			if strings.HasSuffix(path, ".ascii") {
				files = append(files, path)
			}
			continue
		}
		err = filepath.WalkDir(path, func(current string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if !entry.IsDir() && strings.HasSuffix(current, ".ascii") {
				files = append(files, current)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if len(files) == 0 {
		return nil, ErrSpecNotFound
	}
	sort.Strings(files)
	return files, nil
}
