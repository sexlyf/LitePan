package strm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAmaneOutputAvailableRequiresMountedIndependentDirectory(t *testing.T) {
	base := t.TempDir()
	primaryDir := filepath.Join(base, "strm")
	amaneDir := filepath.Join(base, "amane-strm")
	if err := os.MkdirAll(primaryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(amaneDir, 0o755); err != nil {
		t.Fatal(err)
	}
	svc := &Service{strmDir: primaryDir, amaneStrmDir: amaneDir}
	if svc.amaneOutputAvailable() {
		t.Fatal("an ordinary directory without a mount must not be available")
	}

	missing := &Service{strmDir: primaryDir, amaneStrmDir: filepath.Join(base, "missing")}
	if missing.amaneOutputAvailable() {
		t.Fatal("missing Amane directory must not be available")
	}

	nestedDir := filepath.Join(primaryDir, "nested")
	if err := os.MkdirAll(nestedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	nested := &Service{strmDir: primaryDir, amaneStrmDir: nestedDir}
	if nested.amaneOutputAvailable() {
		t.Fatal("nested Amane output directory must be rejected")
	}

	parent := &Service{strmDir: primaryDir, amaneStrmDir: base}
	if parent.amaneOutputAvailable() {
		t.Fatal("parent Amane output directory must be rejected")
	}
}

func TestMountInfoContainsExactMountPoint(t *testing.T) {
	mountInfo := "36 25 0:32 / /app/amane-strm rw,relatime - ext4 /dev/sda rw\n" +
		"37 25 0:33 / /app/path\\040with\\040space rw,relatime - ext4 /dev/sdb rw\n"

	if !mountInfoContains(strings.NewReader(mountInfo), "/app/amane-strm") {
		t.Fatal("expected exact Amane mount point to be detected")
	}
	if mountInfoContains(strings.NewReader(mountInfo), "/app") {
		t.Fatal("parent directory must not be treated as the Amane mount point")
	}
	if !mountInfoContains(strings.NewReader(mountInfo), "/app/path with space") {
		t.Fatal("mountinfo escaped spaces should be decoded")
	}
}
