package discover

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zhanggavin/pilot/internal/config"
)

func TestDiscoverTasksCollectsMultipleSources(t *testing.T) {
	dir := t.TempDir()

	writeFile(t, filepath.Join(dir, "Taskfile.yml"), []byte("tasks:\n  dev:\n    cmds:\n      - go run .\n"))
	writeFile(t, filepath.Join(dir, "Makefile"), []byte("build:\n\tgo build ./...\n"))
	writeFile(t, filepath.Join(dir, "package.json"), []byte(`{"scripts":{"test":"go test ./..."}}`))
	writeFile(t, filepath.Join(dir, "justfile"), []byte("fmt:\n\tgo fmt ./...\n"))

	cfg := config.Config{
		Tasks: map[string]string{
			"lint": "golangci-lint run",
		},
	}

	tasks, err := DiscoverTasks(dir, cfg)
	if err != nil {
		t.Fatalf("DiscoverTasks returned error: %v", err)
	}

	names := taskNames(tasks)
	for _, want := range []string{"lint", "dev", "build", "npm:test", "just:fmt"} {
		if _, ok := names[want]; !ok {
			t.Fatalf("expected task %q, got %v", want, names)
		}
	}
}

func TestDiscoverTasksCollectsReadmeCommands(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "README.md"), []byte(`
# Demo

`+"```bash"+`
$ go test ./...
go test -run TestSomething \
  ./...
`+"```"+`
`))

	tasks, err := DiscoverTasks(dir, config.Config{})
	if err != nil {
		t.Fatalf("DiscoverTasks returned error: %v", err)
	}
	commands := taskCommands(tasks)

	if _, ok := commands["go test ./..."]; !ok {
		t.Fatalf("expected README command to be discovered, got %v", commands)
	}
	if _, ok := commands["go test -run TestSomething ./..."]; !ok {
		t.Fatalf("expected multiline README command to be joined, got %v", commands)
	}
}

func TestDiscoverTasksSkipsConsoleOutputLines(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "README.md"), []byte(`
# Demo

`+"```console"+`
$ npm test
PASS
`+"```"+`
`))

	tasks, err := DiscoverTasks(dir, config.Config{})
	if err != nil {
		t.Fatalf("DiscoverTasks returned error: %v", err)
	}
	commands := taskCommands(tasks)
	if _, ok := commands["npm test"]; !ok {
		t.Fatalf("expected command line from console block, got %v", commands)
	}
	if _, ok := commands["PASS"]; ok {
		t.Fatalf("did not expect output line to be treated as command, got %v", commands)
	}
}

func TestFilterTasksSupportsSubsequenceMatch(t *testing.T) {
	input := []Task{
		{Name: "pilot-dev", Command: "make dev"},
		{Name: "other", Command: "echo ok"},
	}
	got := FilterTasks(input, "pld")
	if len(got) != 1 || got[0].Name != "pilot-dev" {
		t.Fatalf("expected subsequence query to match pilot-dev, got %+v", got)
	}
}

func writeFile(t *testing.T, path string, content []byte) {
	t.Helper()
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func taskNames(tasks []Task) map[string]struct{} {
	out := map[string]struct{}{}
	for _, task := range tasks {
		out[task.Name] = struct{}{}
	}
	return out
}

func taskCommands(tasks []Task) map[string]struct{} {
	out := map[string]struct{}{}
	for _, task := range tasks {
		out[task.Command] = struct{}{}
	}
	return out
}
