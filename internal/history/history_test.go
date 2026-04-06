package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRecordProjectAndTask(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	project := filepath.Join(home, "workspace", "app")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatalf("mkdir project: %v", err)
	}

	if err := RecordProject(project); err != nil {
		t.Fatalf("RecordProject error: %v", err)
	}
	if err := RecordTask(project, "test"); err != nil {
		t.Fatalf("RecordTask error: %v", err)
	}

	store, err := Load()
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}

	projectEntry, ok := store.ProjectUsage(project)
	if !ok || projectEntry.Count != 1 {
		t.Fatalf("unexpected project usage: %+v, exists=%v", projectEntry, ok)
	}
	if projectEntry.LastUsed.IsZero() || time.Since(projectEntry.LastUsed) > time.Minute {
		t.Fatalf("unexpected project timestamp: %v", projectEntry.LastUsed)
	}

	taskEntry, ok := store.TaskUsage(project, "test")
	if !ok || taskEntry.Count != 1 {
		t.Fatalf("unexpected task usage: %+v, exists=%v", taskEntry, ok)
	}
}
