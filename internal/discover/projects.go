package discover

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zhanggavin/pilot/internal/config"
)

type Project struct {
	Name   string
	Path   string
	Source string
}

func DiscoverProjects(cfg config.Config, cwd string, maxDepth int) ([]Project, error) {
	roots := existingRoots(cfg.ProjectRoots)
	if len(roots) == 0 {
		roots = []string{cwd}
	}

	projects := []Project{}
	seen := map[string]struct{}{}

	for _, root := range roots {
		collectFromRoot(root, 0, maxDepth, seen, &projects)
	}

	collectFromZoxide(seen, &projects)
	addProject(cwd, "cwd", seen, &projects)

	slices.SortFunc(projects, func(a, b Project) int {
		return strings.Compare(a.Name+a.Path, b.Name+b.Path)
	})
	return projects, nil
}

func FilterProjects(projects []Project, query string) []Project {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return projects
	}
	out := make([]Project, 0, len(projects))
	for _, p := range projects {
		if strings.Contains(strings.ToLower(p.Name), query) || strings.Contains(strings.ToLower(p.Path), query) {
			out = append(out, p)
		}
	}
	return out
}

func existingRoots(roots []string) []string {
	out := make([]string, 0, len(roots))
	for _, root := range roots {
		expanded, err := expandPath(root)
		if err != nil {
			continue
		}
		info, err := os.Stat(expanded)
		if err != nil || !info.IsDir() {
			continue
		}
		out = append(out, expanded)
	}
	return out
}

func collectFromRoot(dir string, depth, maxDepth int, seen map[string]struct{}, out *[]Project) {
	if depth > maxDepth {
		return
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	if isProjectDir(entries) {
		addProject(dir, "filesystem", seen, out)
		return
	}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if shouldSkipDir(name) {
			continue
		}
		next := filepath.Join(dir, name)
		collectFromRoot(next, depth+1, maxDepth, seen, out)
	}
}

func isProjectDir(entries []os.DirEntry) bool {
	projectMarkers := map[string]struct{}{
		".git":           {},
		"go.mod":         {},
		"package.json":   {},
		"pyproject.toml": {},
		"Cargo.toml":     {},
		"pom.xml":        {},
	}

	for _, e := range entries {
		if _, ok := projectMarkers[e.Name()]; ok {
			return true
		}
	}
	return false
}

func shouldSkipDir(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch name {
	case "node_modules", "vendor", "dist", "build", "target", ".git":
		return true
	default:
		return false
	}
}

func collectFromZoxide(seen map[string]struct{}, out *[]Project) {
	if _, err := exec.LookPath("zoxide"); err != nil {
		return
	}
	cmd := exec.Command("zoxide", "query", "-l")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return
	}
	if err := cmd.Start(); err != nil {
		return
	}
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		path := strings.TrimSpace(scanner.Text())
		if path == "" {
			continue
		}
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(path, ".git")); err == nil {
			addProject(path, "zoxide", seen, out)
		}
	}
	_ = cmd.Wait()
}

func addProject(path, source string, seen map[string]struct{}, out *[]Project) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return
	}
	if _, ok := seen[abs]; ok {
		return
	}
	seen[abs] = struct{}{}
	*out = append(*out, Project{
		Name:   filepath.Base(abs),
		Path:   abs,
		Source: source,
	})
}

func expandPath(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	if path[0] == '~' {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, strings.TrimPrefix(path, "~/"))
	}
	return filepath.Abs(path)
}
