package discover

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/zhanggavin/pilot/internal/config"
	"gopkg.in/yaml.v3"
)

var makeTargetRegexp = regexp.MustCompile(`^([A-Za-z0-9_.-]+):(?:\s|$)`)

type Task struct {
	Name    string
	Command string
	Source  string
}

func DiscoverTasks(dir string, cfg config.Config) ([]Task, error) {
	seen := map[string]struct{}{}
	tasks := []Task{}

	for name, command := range cfg.Tasks {
		addTask(Task{Name: name, Command: command, Source: "config"}, seen, &tasks)
	}

	collectTaskfile(dir, seen, &tasks)
	collectMakefile(dir, seen, &tasks)
	collectPackageScripts(dir, seen, &tasks)
	collectJustfile(dir, seen, &tasks)
	collectReadmeCommands(dir, seen, &tasks)

	slices.SortFunc(tasks, func(a, b Task) int {
		return strings.Compare(a.Name+a.Source, b.Name+b.Source)
	})
	return tasks, nil
}

func FilterTasks(tasks []Task, query string) []Task {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return tasks
	}
	out := []Task{}
	for _, task := range tasks {
		if queryMatch(query, task.Name) ||
			queryMatch(query, task.Command) ||
			queryMatch(query, task.Source) {
			out = append(out, task)
		}
	}
	return out
}

func collectTaskfile(dir string, seen map[string]struct{}, out *[]Task) {
	candidates := []string{
		filepath.Join(dir, "Taskfile.yml"),
		filepath.Join(dir, "Taskfile.yaml"),
	}
	for _, file := range candidates {
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var data struct {
			Tasks map[string]any `yaml:"tasks"`
		}
		if err := yaml.Unmarshal(content, &data); err != nil {
			continue
		}
		for name := range data.Tasks {
			addTask(Task{
				Name:    name,
				Command: "task " + name,
				Source:  filepath.Base(file),
			}, seen, out)
		}
	}
}

func collectMakefile(dir string, seen map[string]struct{}, out *[]Task) {
	candidates := []string{
		filepath.Join(dir, "Makefile"),
		filepath.Join(dir, "makefile"),
	}
	for _, file := range candidates {
		fd, err := os.Open(file)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(fd)
		for scanner.Scan() {
			line := scanner.Text()
			matches := makeTargetRegexp.FindStringSubmatch(line)
			if len(matches) != 2 {
				continue
			}
			target := matches[1]
			if strings.HasPrefix(target, ".") {
				continue
			}
			addTask(Task{
				Name:    target,
				Command: "make " + target,
				Source:  filepath.Base(file),
			}, seen, out)
		}
		_ = fd.Close()
	}
}

func collectPackageScripts(dir string, seen map[string]struct{}, out *[]Task) {
	file := filepath.Join(dir, "package.json")
	content, err := os.ReadFile(file)
	if err != nil {
		return
	}
	var data struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(content, &data); err != nil {
		return
	}
	for name, script := range data.Scripts {
		if strings.TrimSpace(script) == "" {
			continue
		}
		addTask(Task{
			Name:    "npm:" + name,
			Command: "npm run " + name,
			Source:  "package.json",
		}, seen, out)
	}
}

func collectJustfile(dir string, seen map[string]struct{}, out *[]Task) {
	file := filepath.Join(dir, "justfile")
	fd, err := os.Open(file)
	if err != nil {
		return
	}
	defer fd.Close()

	scanner := bufio.NewScanner(fd)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Contains(line, ":=") {
			continue
		}
		if strings.HasPrefix(line, "set ") || strings.HasPrefix(line, "export ") {
			continue
		}
		if strings.Contains(line, ":") && !strings.HasPrefix(line, "@") {
			name := strings.SplitN(line, ":", 2)[0]
			name = strings.TrimSpace(strings.TrimPrefix(name, "@"))
			if name != "" {
				addTask(Task{
					Name:    "just:" + name,
					Command: "just " + name,
					Source:  "justfile",
				}, seen, out)
			}
		}
	}
}

func collectReadmeCommands(dir string, seen map[string]struct{}, out *[]Task) {
	candidates := []string{
		filepath.Join(dir, "README.md"),
		filepath.Join(dir, "readme.md"),
	}

	for _, file := range candidates {
		fd, err := os.Open(file)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(fd)
		inCodeBlock := false
		shellBlock := false
		requirePrompt := false
		sequence := 1
		pending := ""

		for scanner.Scan() {
			raw := scanner.Text()
			line := strings.TrimSpace(raw)

			if strings.HasPrefix(line, "```") {
				if !inCodeBlock {
					inCodeBlock = true
					lang := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(line, "```")))
					shellBlock = isShellCodeBlock(lang)
					requirePrompt = lang == "console"
				} else {
					inCodeBlock = false
					shellBlock = false
					requirePrompt = false
					pending = ""
				}
				continue
			}
			if !inCodeBlock || !shellBlock {
				continue
			}
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}

			cmd := normalizeReadmeCommand(line, requirePrompt, pending != "")
			if cmd == "" {
				continue
			}
			if strings.HasSuffix(cmd, "\\") {
				trimmed := strings.TrimSpace(strings.TrimSuffix(cmd, "\\"))
				if trimmed != "" {
					pending = pending + trimmed + " "
				}
				continue
			}
			if pending != "" {
				cmd = strings.TrimSpace(pending + cmd)
				pending = ""
			}

			name := fmt.Sprintf("readme:%02d", sequence)
			sequence++
			addTask(Task{
				Name:    name,
				Command: cmd,
				Source:  filepath.Base(file),
			}, seen, out)
		}

		_ = fd.Close()
	}
}

func isShellCodeBlock(lang string) bool {
	switch lang {
	case "", "sh", "bash", "zsh", "shell", "console", "shellscript":
		return true
	default:
		return false
	}
}

func normalizeReadmeCommand(line string, requirePrompt, allowContinuation bool) string {
	line = strings.TrimSpace(line)
	if line == "" {
		return ""
	}
	if strings.HasPrefix(line, "#") {
		return ""
	}
	if strings.HasPrefix(line, "```") {
		return ""
	}

	if strings.HasPrefix(line, "$ ") {
		return strings.TrimSpace(strings.TrimPrefix(line, "$ "))
	}
	if strings.HasPrefix(line, "> ") {
		return strings.TrimSpace(strings.TrimPrefix(line, "> "))
	}
	if allowContinuation {
		return line
	}
	if requirePrompt {
		return ""
	}
	if !looksLikeShellCommand(line) {
		return ""
	}
	return line
}

func looksLikeShellCommand(line string) bool {
	first := strings.Fields(line)
	if len(first) == 0 {
		return false
	}
	token := first[0]
	if token == "" {
		return false
	}
	if strings.HasPrefix(token, "./") || strings.HasPrefix(token, "../") {
		return true
	}
	if strings.ContainsAny(line, "|&;><$`(") {
		return true
	}

	switch token {
	case "go", "npm", "pnpm", "yarn", "bun", "make", "task", "just",
		"docker", "docker-compose", "python", "pip", "uv", "poetry",
		"node", "cargo", "mvn", "gradle", "bash", "sh":
		return true
	default:
		return false
	}
}

func addTask(task Task, seen map[string]struct{}, out *[]Task) {
	if strings.TrimSpace(task.Name) == "" || strings.TrimSpace(task.Command) == "" {
		return
	}
	if _, ok := seen[task.Name]; ok {
		return
	}
	seen[task.Name] = struct{}{}
	*out = append(*out, task)
}
