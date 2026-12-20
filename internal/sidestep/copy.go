package sidestep

import (
	"io"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/sync/errgroup"
)

// Copying through a bounded pool of workers is roughly 2.5x faster than one file at a time.
const copyConcurrency = 16

// CopyProgress is told how many files are copied so far out of the total.
type CopyProgress func(copied, total int)

type fileTask struct {
	source      string
	destination string
	symlink     bool
}

type copyPlan struct {
	directories []string
	files       []fileTask
}

func (plan *copyPlan) collect(root, source, destination string, ignores IgnoreMatcher) error {
	entries, err := os.ReadDir(source)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		sourcePath := filepath.Join(source, entry.Name())
		relativePath, err := filepath.Rel(root, sourcePath)
		if err != nil {
			return err
		}
		if ignores(relativePath, entry.IsDir()) {
			continue
		}
		destinationPath := filepath.Join(destination, entry.Name())
		mode := entry.Type()
		if entry.IsDir() {
			plan.directories = append(plan.directories, destinationPath)
			if err := plan.collect(root, sourcePath, destinationPath, ignores); err != nil {
				return err
			}
			continue
		}
		// Sockets, pipes and devices cannot be copied as files, and a project never needs them.
		if !mode.IsRegular() && mode&os.ModeSymlink == 0 {
			continue
		}
		plan.files = append(plan.files, fileTask{
			source:      sourcePath,
			destination: destinationPath,
			symlink:     mode&os.ModeSymlink != 0,
		})
	}
	return nil
}

func copyRegularFile(source, destination string) error {
	if cloned := cloneFile(source, destination); cloned {
		return nil
	}
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	info, err := input.Stat()
	if err != nil {
		return err
	}
	output, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(output, input); err != nil {
		output.Close()
		return err
	}
	return output.Close()
}

func copyFileTask(file fileTask) error {
	if !file.symlink {
		return copyRegularFile(file.source, file.destination)
	}
	target, err := os.Readlink(file.source)
	if err != nil {
		return err
	}
	return os.Symlink(target, file.destination)
}

// CopyProject copies root into destination, skipping what the project's ignore rules match, and
// returns the number of files copied. Ignored directories are never descended into.
func CopyProject(root, destination string, onProgress CopyProgress) (int, error) {
	plan := copyPlan{directories: []string{destination}}
	if err := plan.collect(root, root, destination, LoadIgnoreMatcher(root)); err != nil {
		return 0, err
	}
	for _, directory := range plan.directories {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			return 0, err
		}
	}
	total := len(plan.files)
	report := func() {}
	if onProgress != nil {
		var mutex sync.Mutex
		copied := 0
		onProgress(0, total)
		report = func() {
			mutex.Lock()
			defer mutex.Unlock()
			copied++
			onProgress(copied, total)
		}
	}
	var group errgroup.Group
	group.SetLimit(copyConcurrency)
	for _, file := range plan.files {
		group.Go(func() error {
			if err := copyFileTask(file); err != nil {
				return err
			}
			report()
			return nil
		})
	}
	return total, group.Wait()
}
