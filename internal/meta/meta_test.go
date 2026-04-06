package meta

import "testing"

func TestBuildInfo(t *testing.T) {
	info := BuildInfo()
	if info.Version == "" {
		t.Fatalf("expected version to be set")
	}
	if info.Go == "" || info.OS == "" || info.Arch == "" {
		t.Fatalf("expected runtime metadata, got %+v", info)
	}
}
