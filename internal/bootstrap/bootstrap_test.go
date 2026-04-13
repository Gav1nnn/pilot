package bootstrap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhanggavin/pilot/internal/config"
)

func TestBuildPlanNodeProject(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "package.json"), `{"scripts":{"dev":"vite"}}`)
	write(t, filepath.Join(dir, "pnpm-lock.yaml"), "lockfileVersion: 9")
	write(t, filepath.Join(dir, "compose.yaml"), "services:\n  db:\n    image: postgres:16")
	write(t, filepath.Join(dir, ".env.example"), "APP_ENV=dev")

	cfg := config.Default()
	plan, err := BuildPlan(dir, cfg, Options{})
	if err != nil {
		t.Fatalf("BuildPlan returned error: %v", err)
	}

	if plan.ProjectKind != "node" {
		t.Fatalf("expected node project kind, got %q", plan.ProjectKind)
	}
	if plan.PackageManager != "pnpm" {
		t.Fatalf("expected pnpm package manager, got %q", plan.PackageManager)
	}
	if plan.InstallCommand != "pnpm install" {
		t.Fatalf("expected pnpm install command, got %q", plan.InstallCommand)
	}
	if plan.MainTask.Command != "pnpm run dev" {
		t.Fatalf("expected pnpm run dev task, got %+v", plan.MainTask)
	}
	if len(plan.ServiceCommands) != 1 || !strings.Contains(plan.ServiceCommands[0], "up -d") {
		t.Fatalf("expected compose up service command, got %+v", plan.ServiceCommands)
	}
	if len(plan.EnvChecks) != 1 || plan.EnvChecks[0].File != ".env" || plan.EnvChecks[0].Exists {
		t.Fatalf("expected missing .env check, got %+v", plan.EnvChecks)
	}
}

func TestBuildPlanTaskOverride(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example\n\ngo 1.25.0\n")

	cfg := config.Default()
	plan, err := BuildPlan(dir, cfg, Options{TaskOverride: "echo boot"})
	if err != nil {
		t.Fatalf("BuildPlan returned error: %v", err)
	}
	if plan.MainTask.Source != "override" || plan.MainTask.Command != "echo boot" {
		t.Fatalf("expected override task, got %+v", plan.MainTask)
	}
}

func TestBuildPlanServicesRequired(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example\n\ngo 1.25.0\n")

	cfg := config.Default()
	cfg.Up.Services = "required"

	_, err := BuildPlan(dir, cfg, Options{})
	if err == nil {
		t.Fatalf("expected error when services are required but not found")
	}
}

func TestBuildPlanServicesOnlyWithoutTask(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "compose.yml"), "services:\n  db:\n    image: postgres:16\n")

	cfg := config.Default()
	plan, err := BuildPlan(dir, cfg, Options{ServicesOnly: true})
	if err != nil {
		t.Fatalf("BuildPlan returned error: %v", err)
	}
	if len(plan.ServiceCommands) == 0 {
		t.Fatalf("expected services command in services-only mode")
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
