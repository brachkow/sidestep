package sidestep

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/brachkow/sidestep/internal/trash"
	"github.com/dustin/go-humanize"
)

// ShrinkDirs are dependency and build directories that setup or a build can regenerate.
var ShrinkDirs = map[string]bool{
	"node_modules": true,
	".wrangler":    true,
	".venv":        true,
	"venv":         true,
	"target":       true,
	"Pods":         true,
	".gradle":      true,
	".dart_tool":   true,
	"_build":       true,
	".stack-work":  true,
	".terraform":   true,
}

var skippedDirs = map[string]bool{".git": true}

// ShrinkTarget is one directory to move to the Trash.
type ShrinkTarget struct {
	Instance Instance
	Path     string
	Bytes    int64
}

// ShrinkResult lists what was moved and how much space it took.
type ShrinkResult struct {
	Targets []ShrinkTarget
	Bytes   int64
}

// A matched directory is not descended into: everything inside it goes with it.
func collectShrinkPaths(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var found []string
	for _, entry := range entries {
		if !entry.IsDir() || skippedDirs[entry.Name()] {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if ShrinkDirs[entry.Name()] {
			found = append(found, path)
			continue
		}
		found = append(found, collectShrinkPaths(path)...)
	}
	return found
}

// One du call sizes every path; du counts hard links once and knows the real block usage.
func diskUsage(paths []string) map[string]int64 {
	sizes := make(map[string]int64, len(paths))
	if len(paths) == 0 {
		return sizes
	}
	var stdout bytes.Buffer
	command := exec.Command("du", append([]string{"-sk"}, paths...)...)
	command.Stdout = &stdout
	_ = command.Run()
	for _, line := range strings.Split(stdout.String(), "\n") {
		kilobytes, path, found := strings.Cut(line, "\t")
		if !found {
			continue
		}
		size, err := strconv.ParseInt(kilobytes, 10, 64)
		if err != nil {
			continue
		}
		sizes[path] = size * 1024
	}
	return sizes
}

// FindShrinkTargets lists the ShrinkDirs of every instance with their size.
func FindShrinkTargets(instances []Instance) []ShrinkTarget {
	found := make([][]string, len(instances))
	var wait sync.WaitGroup
	for index, instance := range instances {
		wait.Go(func() { found[index] = collectShrinkPaths(instance.Path) })
	}
	wait.Wait()
	var all []string
	for _, paths := range found {
		all = append(all, paths...)
	}
	sizes := diskUsage(all)
	var targets []ShrinkTarget
	for index, instance := range instances {
		for _, path := range found[index] {
			targets = append(targets, ShrinkTarget{Instance: instance, Path: path, Bytes: sizes[path]})
		}
	}
	return targets
}

// DescribeTarget prints "myapp/swift-otter/node_modules (120 MB)".
func DescribeTarget(target ShrinkTarget) string {
	relative, err := filepath.Rel(target.Instance.Path, target.Path)
	if err != nil {
		relative = target.Path
	}
	return target.Instance.Name + "/" + filepath.ToSlash(relative) + " (" + humanize.Bytes(uint64(target.Bytes)) + ")"
}

// ShrinkInstances moves every ShrinkDirs match in the instances to the Trash in one call.
func ShrinkInstances(instances []Instance, log Logger) (ShrinkResult, error) {
	log = orDefault(log)
	targets := FindShrinkTargets(instances)
	if len(targets) == 0 {
		return ShrinkResult{}, nil
	}
	paths := make([]string, 0, len(targets))
	var total int64
	for _, target := range targets {
		log("Moving " + DescribeTarget(target) + " to Trash")
		paths = append(paths, target.Path)
		total += target.Bytes
	}
	if err := trash.Move(paths...); err != nil {
		return ShrinkResult{}, err
	}
	return ShrinkResult{Targets: targets, Bytes: total}, nil
}
