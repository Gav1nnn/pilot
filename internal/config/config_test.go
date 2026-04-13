package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMergesGlobalAndNearestLocal(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	globalRoot, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir returned error: %v", err)
	}
	globalDir := filepath.Join(globalRoot, "pilot")
	if err := os.MkdirAll(globalDir, 0o755); err != nil {
		t.Fatalf("mkdir global config dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(globalDir, "config.yaml"), []byte(`
project_roots:
  - ~/workspace
doctor:
  commands:
    - go
  go_min_version: "1.24"
`), 0o644); err != nil {
		t.Fatalf("write global config: %v", err)
	}

	projectRoot := filepath.Join(tmp, "project")
	nested := filepath.Join(projectRoot, "app", "api")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("mkdir project tree: %v", err)
	}
	if err := os.WriteFile(filepath.Join(projectRoot, ".pilot.yaml"), []byte(`
tasks:
  dev: "go run ./cmd/pilot"
doctor:
  env:
    - GOPATH
`), 0o644); err != nil {
		t.Fatalf("write local config: %v", err)
	}

	cfg, _, err := Load(nested, "")
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if len(cfg.ProjectRoots) == 0 || cfg.ProjectRoots[0] != "~/workspace" {
		t.Fatalf("expected global project root to be merged, got %+v", cfg.ProjectRoots)
	}
	if cfg.Tasks["dev"] != "go run ./cmd/pilot" {
		t.Fatalf("expected local task to be merged, got %+v", cfg.Tasks)
	}
	if !contains(cfg.Doctor.Commands, "go") {
		t.Fatalf("expected global doctor commands to include go, got %+v", cfg.Doctor.Commands)
	}
	if !contains(cfg.Doctor.Env, "GOPATH") {
		t.Fatalf("expected local doctor env to include GOPATH, got %+v", cfg.Doctor.Env)
	}
	if cfg.Doctor.GoMinVersion != "1.24" {
		t.Fatalf("expected go_min_version from global config, got %q", cfg.Doctor.GoMinVersion)
	}
}

func TestLoadLocalCanDisableSession(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	globalRoot, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir returned error: %v", err)
	}
	globalDir := filepath.Join(globalRoot, "pilot")
	if err := os.MkdirAll(globalDir, 0o755); err != nil {
		t.Fatalf("mkdir global config dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(globalDir, "config.yaml"), []byte(`
session:
  enabled: true
`), 0o644); err != nil {
		t.Fatalf("write global config: %v", err)
	}

	projectRoot := filepath.Join(tmp, "project")
	nested := filepath.Join(projectRoot, "app")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("mkdir project tree: %v", err)
	}
	if err := os.WriteFile(filepath.Join(projectRoot, ".pilot.yaml"), []byte(`
session:
  enabled: false
`), 0o644); err != nil {
		t.Fatalf("write local config: %v", err)
	}

	cfg, _, err := Load(nested, "")
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if SessionEnabled(cfg) {
		t.Fatalf("expected local config to disable session")
	}
}

func contains(items []string, value string) bool {
	for _, item := range items {
		if item == value {
			return true
		}
	}
	return false
}
