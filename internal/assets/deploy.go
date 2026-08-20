package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Request struct {
	Source       string
	Target       string
	Mode         string
	ModuleID     string
	TargetHome   string
	AssetRoot    string
	BackupRoot   string
	ManifestPath string
	Tree         bool
}

type Change struct {
	ModuleID  string    `json:"module_id"`
	Source    string    `json:"source"`
	Target    string    `json:"target"`
	Mode      string    `json:"mode"`
	Action    string    `json:"action"`
	BeforeSHA string    `json:"before_sha256,omitempty"`
	AfterSHA  string    `json:"after_sha256,omitempty"`
	Backup    string    `json:"backup,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

func Deploy(request Request) ([]Change, error) {
	if request.ModuleID == "" || request.Source == "" || request.Target == "" || request.TargetHome == "" || request.AssetRoot == "" {
		return nil, errors.New("source, target, module, home and asset-root are required")
	}
	if request.Mode != "overlay" && request.Mode != "create-if-missing" && request.Mode != "managed-block" {
		return nil, fmt.Errorf("unsupported deployment mode %q", request.Mode)
	}
	source, err := securePath(request.AssetRoot, request.Source, true)
	if err != nil {
		return nil, fmt.Errorf("source: %w", err)
	}
	target, err := securePath(request.TargetHome, request.Target, false)
	if err != nil {
		return nil, fmt.Errorf("target: %w", err)
	}
	request.Source = source
	request.Target = target
	targetHomeAbsolute, err := filepath.Abs(request.TargetHome)
	if err != nil {
		return nil, err
	}
	request.TargetHome, err = filepath.EvalSymlinks(targetHomeAbsolute)
	if err != nil {
		return nil, err
	}

	var changes []Change
	if request.Tree {
		if request.Mode == "managed-block" {
			return nil, errors.New("managed-block cannot deploy a tree")
		}
		info, err := os.Stat(source)
		if err != nil || !info.IsDir() {
			return nil, fmt.Errorf("tree source is not a directory: %s", source)
		}
		err = filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			if entry.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("asset symlinks are not allowed: %s", path)
			}
			relative, err := filepath.Rel(source, path)
			if err != nil {
				return err
			}
			child := request
			child.Source = path
			child.Target = filepath.Join(target, relative)
			child.Tree = false
			change, err := deployFile(child)
			if err != nil {
				return err
			}
			changes = append(changes, change)
			return nil
		})
		if err != nil {
			return nil, err
		}
	} else {
		change, err := deployFile(request)
		if err != nil {
			return nil, err
		}
		changes = append(changes, change)
	}
	if request.ManifestPath != "" {
		if err := appendManifest(request.ManifestPath, changes); err != nil {
			return nil, err
		}
	}
	return changes, nil
}

func deployFile(request Request) (Change, error) {
	sourceContent, err := os.ReadFile(request.Source)
	if err != nil {
		return Change{}, err
	}
	change := Change{
		ModuleID: request.ModuleID, Source: request.Source, Target: request.Target,
		Mode: request.Mode, AfterSHA: sum(sourceContent), Timestamp: time.Now(),
	}
	existing, readErr := os.ReadFile(request.Target)
	exists := readErr == nil
	if readErr != nil && !os.IsNotExist(readErr) {
		return Change{}, readErr
	}
	if exists {
		change.BeforeSHA = sum(existing)
	}

	result := sourceContent
	if request.Mode == "managed-block" {
		result = mergeBlock(existing, sourceContent, request.ModuleID)
		change.AfterSHA = sum(result)
	}
	if exists && string(existing) == string(result) {
		change.Action = "unchanged"
		return change, nil
	}
	if exists && request.Mode == "create-if-missing" {
		change.Action = "kept-existing"
		change.AfterSHA = change.BeforeSHA
		return change, nil
	}
	if exists && request.BackupRoot != "" {
		backup, err := backupFile(request, existing)
		if err != nil {
			return Change{}, err
		}
		change.Backup = backup
		change.Action = "updated"
	} else {
		change.Action = "created"
	}
	if err := atomicWrite(request.Target, result, 0o600); err != nil {
		return Change{}, err
	}
	return change, nil
}

func backupFile(request Request, content []byte) (string, error) {
	relative, err := filepath.Rel(request.TargetHome, request.Target)
	if err != nil || strings.HasPrefix(relative, "..") {
		return "", fmt.Errorf("cannot derive safe backup path for %s", request.Target)
	}
	backup := filepath.Join(request.BackupRoot, request.ModuleID, relative)
	if _, err := os.Stat(backup); err == nil {
		backup += "." + time.Now().Format("20060102-150405.000000000")
	}
	if err := atomicWrite(backup, content, 0o600); err != nil {
		return "", err
	}
	return backup, nil
}

func mergeBlock(existing, source []byte, moduleID string) []byte {
	begin := "# >>> OneClickConfiguration:" + moduleID + " >>>"
	end := "# <<< OneClickConfiguration:" + moduleID + " <<<"
	block := begin + "\n" + strings.TrimSpace(string(source)) + "\n" + end
	value := string(existing)
	start := strings.Index(value, begin)
	if start >= 0 {
		finishRelative := strings.Index(value[start:], end)
		if finishRelative >= 0 {
			finish := start + finishRelative + len(end)
			value = value[:start] + block + value[finish:]
			return []byte(strings.TrimRight(value, "\n") + "\n")
		}
	}
	if strings.TrimSpace(value) == "" {
		return []byte(block + "\n")
	}
	return []byte(strings.TrimRight(value, "\n") + "\n\n" + block + "\n")
}

func securePath(root, path string, requireExisting bool) (string, error) {
	rootAbsolute, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	rootResolved, err := filepath.EvalSymlinks(rootAbsolute)
	if err != nil {
		return "", err
	}
	pathAbsolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	pathResolved, err := resolveWithMissing(pathAbsolute)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(rootResolved, pathResolved)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %s is outside %s", pathResolved, rootResolved)
	}
	if requireExisting {
		if _, err := os.Stat(pathResolved); err != nil {
			return "", err
		}
	}
	return pathResolved, nil
}

func resolveWithMissing(path string) (string, error) {
	current := filepath.Clean(path)
	var missing []string
	for {
		if _, err := os.Lstat(current); err == nil {
			resolved, err := filepath.EvalSymlinks(current)
			if err != nil {
				return "", err
			}
			for index := len(missing) - 1; index >= 0; index-- {
				resolved = filepath.Join(resolved, missing[index])
			}
			return resolved, nil
		} else if !os.IsNotExist(err) {
			return "", err
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", fmt.Errorf("no existing parent for %s", path)
		}
		missing = append(missing, filepath.Base(current))
		current = parent
	}
}

func appendManifest(path string, changes []Change) error {
	var existing []Change
	if content, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(content, &existing); err != nil {
			return fmt.Errorf("decode change manifest: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	existing = append(existing, changes...)
	content, err := json.MarshalIndent(existing, "", "  ")
	if err != nil {
		return err
	}
	return atomicWrite(path, append(content, '\n'), 0o600)
}

func atomicWrite(path string, content []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".asset-*")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(mode); err != nil {
		temporary.Close()
		return err
	}
	if _, err := temporary.Write(content); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporaryPath, path)
}

func sum(content []byte) string {
	hash := sha256.Sum256(content)
	return hex.EncodeToString(hash[:])
}
