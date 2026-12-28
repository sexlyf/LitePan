package strm

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAmaneOutputAvailableRequiresIndependentExistingDirectory(t *testing.T) {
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
	if !svc.amaneOutputAvailable() {
		t.Fatal("independent existing Amane directory should be available")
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
