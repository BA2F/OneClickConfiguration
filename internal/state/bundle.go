package state

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func ExportBundle(runDir, outputPath string) (string, error) {
	run, err := LoadRun(runDir)
	if err != nil {
		return "", err
	}
	if outputPath == "" {
		outputPath = filepath.Join(filepath.Dir(run.Dir), run.State.RunID+"-diagnostics.tar.gz")
	}
	absoluteOutput, err := filepath.Abs(outputPath)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(absoluteOutput), 0o700); err != nil {
		return "", err
	}

	temporary, err := os.CreateTemp(filepath.Dir(absoluteOutput), ".bundle-*.tar.gz")
	if err != nil {
		return "", err
	}
	temporaryPath := temporary.Name()
	committed := false
	defer func() {
		temporary.Close()
		if !committed {
			_ = os.Remove(temporaryPath)
		}
	}()
	if err := temporary.Chmod(0o600); err != nil {
		return "", err
	}

	gzipWriter := gzip.NewWriter(temporary)
	tarWriter := tar.NewWriter(gzipWriter)
	files, err := diagnosticFiles(run.Dir)
	if err != nil {
		return "", err
	}
	for _, path := range files {
		if err := addRedactedFile(tarWriter, run.Dir, path); err != nil {
			return "", err
		}
	}
	if err := tarWriter.Close(); err != nil {
		return "", err
	}
	if err := gzipWriter.Close(); err != nil {
		return "", err
	}
	if err := temporary.Sync(); err != nil {
		return "", err
	}
	if err := temporary.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(temporaryPath, absoluteOutput); err != nil {
		return "", err
	}
	committed = true
	return absoluteOutput, nil
}

func diagnosticFiles(runDir string) ([]string, error) {
	allowedRoot := map[string]bool{
		"agent-context.md": true, "summary.md": true, "system.json": true,
		"selection.json": true, "resolved-plan.json": true, "run-state.json": true,
		"recovery.json": true,
	}
	var paths []string
	err := filepath.WalkDir(runDir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path == runDir {
				return nil
			}
			relative, _ := filepath.Rel(runDir, path)
			if relative == "logs" || relative == "errors" {
				return nil
			}
			return filepath.SkipDir
		}
		relative, err := filepath.Rel(runDir, path)
		if err != nil {
			return err
		}
		if allowedRoot[relative] || strings.HasPrefix(relative, "logs"+string(filepath.Separator)) || strings.HasPrefix(relative, "errors"+string(filepath.Separator)) {
			paths = append(paths, path)
		}
		return nil
	})
	sort.Strings(paths)
	return paths, err
}

func addRedactedFile(writer *tar.Writer, runDir, path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return nil
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	relative, err := filepath.Rel(runDir, path)
	if err != nil || strings.HasPrefix(relative, "..") {
		return fmt.Errorf("unsafe diagnostic path: %s", path)
	}
	content = []byte(redact(string(content)))
	header := &tar.Header{
		Name:    filepath.ToSlash(filepath.Join("oneclick-diagnostics", relative)),
		Mode:    0o600,
		Size:    int64(len(content)),
		ModTime: time.Now(),
	}
	if err := writer.WriteHeader(header); err != nil {
		return err
	}
	_, err = io.Copy(writer, strings.NewReader(string(content)))
	return err
}
