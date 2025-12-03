package pkg

import (
	"errors"
	"os"
	"path/filepath"
)

var ErrGoModNotFound = errors.New("go.mod not found")

// MustFindProjectRootDown обходит дерево директорий снизу-вверх в смысле обхода
// начиная со startDir и спускаясь во все подпапки.
// Возвращает первую директорию, где найден go.mod.
func MustFindProjectRootDown(startDir string) string {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		panic(err)
	}

	for {
		modPath := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(modPath); err == nil {
			return dir
		}

		// Проверяем, не достигли ли корня
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}

		dir = parent
	}

	panic(ErrGoModNotFound)
}

func MustGetValue[T any](f func() (T, error)) T {
	v, err := f()
	if err != nil {
		panic(err)
	}
	return v
}
