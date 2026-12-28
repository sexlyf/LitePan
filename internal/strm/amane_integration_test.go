package strm

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAmaneIntegrationEnabledPersists(t *testing.T) {
	dataDir := t.TempDir()
	primaryDir := filepath.Join(t.TempDir(), "strm")
	amaneDir := filepath.Join(t.TempDir(), "amane-strm")
	if err := os.MkdirAll(primaryDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(amaneDir, 0o755); err != nil {
		t.Fatal(err)
	}

	svc := &Service{dataDir: dataDir, strmDir: primaryDir, amaneStrmDir: amaneDir}
	if err := svc.SetAmaneIntegrationEnabled(true); err != nil {
		t.Fatal(err)
	}
	if !svc.AmaneIntegrationStatus().Enabled {
		t.Fatal("Amane integration should be enabled")
	}

	reloaded := &Service{dataDir: dataDir, strmDir: primaryDir, amaneStrmDir: amaneDir}
	reloaded.loadAmaneIntegrationEnabled()
	if !reloaded.AmaneIntegrationStatus().Enabled {
		t.Fatal("Amane integration state was not restored")
	}
	if err := reloaded.SetAmaneIntegrationEnabled(false); err != nil {
		t.Fatal(err)
	}
	if reloaded.AmaneIntegrationStatus().Enabled {
		t.Fatal("Amane integration should be disabled")
	}
}

func TestAmaneIntegrationRejectsMissingOrOverlappingDirectory(t *testing.T) {
	base := t.TempDir()
	primaryDir := filepath.Join(base, "strm")
	if err := os.MkdirAll(primaryDir, 0o755); err != nil {
		t.Fatal(err)
	}

	missing := &Service{
		dataDir: t.TempDir(), strmDir: primaryDir,
		amaneStrmDir: filepath.Join(base, "missing"),
	}
	if missing.AmaneIntegrationStatus().Available {
		t.Fatal("missing Amane directory must not be available")
	}
	if err := missing.SetAmaneIntegrationEnabled(true); err == nil {
		t.Fatal("enabling without a mounted directory should fail")
	}

	overlapDir := filepath.Join(primaryDir, "nested")
	if err := os.MkdirAll(overlapDir, 0o755); err != nil {
		t.Fatal(err)
	}
	overlap := &Service{
		dataDir: t.TempDir(), strmDir: primaryDir,
		amaneStrmDir: overlapDir,
	}
	if overlap.AmaneIntegrationStatus().Available {
		t.Fatal("nested output directory must be rejected")
	}
}
