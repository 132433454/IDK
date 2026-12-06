//go:build windows

package main

import (
	"fmt"
	"os"
)

func createLockedDummyFiles() error {
	const dir = `C:\Users\Public\IDK_Simulation`

	if err := os.Mkdir(dir, 0755); err != nil {
		return fmt.Errorf("create simulation directory %q: %w", dir, err)
	}

	createdFiles := make(map[string]struct{}, 10)
	for i := 1; i <= 10; i++ {
		name := fmt.Sprintf("file%d.txt", i)
		path := dir + string(os.PathSeparator) + name
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			return fmt.Errorf("create dummy file %q: %w", path, err)
		}
		if _, err := file.WriteString("Dummy simulation file.\n"); err != nil {
			_ = file.Close()
			return fmt.Errorf("write dummy file %q: %w", path, err)
		}
		if err := file.Close(); err != nil {
			return fmt.Errorf("close dummy file %q: %w", path, err)
		}
		createdFiles[name] = struct{}{}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read simulation directory %q: %w", dir, err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			continue
		}
		if _, ok := createdFiles[name]; !ok {
			continue
		}

		oldPath := dir + string(os.PathSeparator) + name
		if err := os.Rename(oldPath, oldPath+".LOCKED"); err != nil {
			return fmt.Errorf("rename dummy file %q: %w", oldPath, err)
		}
	}

	return nil
}
