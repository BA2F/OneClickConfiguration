package detect

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/BA2F/OneClickConfiguration/internal/domain"
)

func System() (domain.System, error) {
	current, err := user.Current()
	if err != nil {
		return domain.System{}, fmt.Errorf("detect current user: %w", err)
	}

	target := current
	if sudoUser := os.Getenv("SUDO_USER"); sudoUser != "" && sudoUser != "root" {
		if candidate, lookupErr := user.Lookup(sudoUser); lookupErr == nil {
			target = candidate
		}
	}

	system := domain.System{
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		TargetUser: target.Username,
		TargetHome: target.HomeDir,
		Desktop:    firstNonEmpty(os.Getenv("XDG_CURRENT_DESKTOP"), os.Getenv("DESKTOP_SESSION")),
		Session:    firstNonEmpty(os.Getenv("XDG_SESSION_TYPE")),
	}

	if runtime.GOOS == "linux" {
		values := readOSRelease("/etc/os-release")
		system.Distro = strings.ToLower(values["ID"])
		system.Version = values["VERSION_ID"]
		system.Codename = firstNonEmpty(values["VERSION_CODENAME"], values["UBUNTU_CODENAME"])
	}
	if runtime.GOOS == "darwin" {
		system.Distro = "macos"
		system.Version = commandOutput("sw_vers", "-productVersion")
	}

	system.Timezone = detectTimezone()
	system.Filesystem = detectFilesystem()
	return system, nil
}

func readOSRelease(path string) map[string]string {
	result := map[string]string{}
	file, err := os.Open(path)
	if err != nil {
		return result
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if ok {
			result[key] = strings.Trim(strings.TrimSpace(value), "\"")
		}
	}
	return result
}

func detectTimezone() string {
	if target, err := filepath.EvalSymlinks("/etc/localtime"); err == nil {
		if _, value, ok := strings.Cut(target, "zoneinfo/"); ok {
			return value
		}
	}
	if value := commandOutput("timedatectl", "show", "--property=Timezone", "--value"); value != "" {
		return value
	}
	if value := os.Getenv("TZ"); value != "" {
		return value
	}
	return "unknown"
}

func detectFilesystem() string {
	if runtime.GOOS == "darwin" {
		for _, line := range strings.Split(commandOutput("diskutil", "info", "/"), "\n") {
			if strings.Contains(line, "Type (Bundle):") {
				_, value, _ := strings.Cut(line, ":")
				return strings.TrimSpace(value)
			}
		}
		return "unknown"
	}
	output := commandOutput("findmnt", "-n", "-o", "FSTYPE", "/")
	if output != "" {
		return output
	}
	return commandOutput("stat", "-f", "-c", "%T", "/")
}

func commandOutput(name string, args ...string) string {
	output, err := exec.Command(name, args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return "unknown"
}
