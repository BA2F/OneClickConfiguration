package detect

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadOSRelease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "os-release")
	content := "# comment\nID=ubuntu\nVERSION_ID=\"24.04\"\nVERSION_CODENAME=noble\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	values := readOSRelease(path)
	if values["ID"] != "ubuntu" || values["VERSION_ID"] != "24.04" || values["VERSION_CODENAME"] != "noble" {
		t.Fatalf("unexpected values: %#v", values)
	}
}

func TestFirstNonEmpty(t *testing.T) {
	if value := firstNonEmpty("", "  ", "wayland"); value != "wayland" {
		t.Fatalf("got %q", value)
	}
	if value := firstNonEmpty("", " "); value != "unknown" {
		t.Fatalf("got %q", value)
	}
}
