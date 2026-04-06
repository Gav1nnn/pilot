package doctor

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zhanggavin/pilot/internal/config"
)

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.25.2", "1.25", 1},
		{"1.24.9", "1.25", -1},
		{"go1.25", "1.25.0", 0},
		{"1.25.0", "1.25.0", 0},
	}
	for _, tt := range tests {
		got := compareVersions(tt.a, tt.b)
		if (got > 0 && tt.want <= 0) || (got < 0 && tt.want >= 0) || (got == 0 && tt.want != 0) {
			t.Fatalf("compareVersions(%q,%q)=%d, want sign %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestReadGoVersionFromMod(t *testing.T) {
	dir := t.TempDir()
	mod := filepath.Join(dir, "go.mod")
	if err := os.WriteFile(mod, []byte("module example\n\ngo 1.24.3\n"), 0o644); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	version, ok := readGoVersionFromMod(mod)
	if !ok {
		t.Fatalf("expected version from go.mod")
	}
	if version != "1.24.3" {
		t.Fatalf("unexpected go.mod version: %s", version)
	}
}

func TestDetectRequiredGoVersionFromConfig(t *testing.T) {
	cfg := config.Config{
		Doctor: config.DoctorConfig{
			GoMinVersion: "go1.25",
		},
	}
	version, ok := detectRequiredGoVersion(cfg, t.TempDir())
	if !ok {
		t.Fatalf("expected required version from config")
	}
	if version != "1.25" {
		t.Fatalf("unexpected normalized version: %s", version)
	}
}
