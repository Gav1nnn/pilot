package doctor

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/zhanggavin/pilot/internal/config"
)

type CheckResult struct {
	Name   string
	OK     bool
	Detail string
}

func Run(cfg config.Config, cwd string) ([]CheckResult, bool) {
	results := []CheckResult{}
	allOK := true

	for _, command := range cfg.Doctor.Commands {
		_, err := exec.LookPath(command)
		ok := err == nil
		allOK = allOK && ok
		detail := "found"
		if !ok {
			detail = "missing"
		}
		results = append(results, CheckResult{
			Name:   "command:" + command,
			OK:     ok,
			Detail: detail,
		})
	}

	for _, env := range cfg.Doctor.Env {
		value := os.Getenv(env)
		ok := value != ""
		allOK = allOK && ok
		detail := "set"
		if !ok {
			detail = "empty or not set"
		}
		results = append(results, CheckResult{
			Name:   "env:" + env,
			OK:     ok,
			Detail: detail,
		})
	}

	for _, file := range cfg.Doctor.Files {
		path := file
		if !filepath.IsAbs(path) {
			path = filepath.Join(cwd, file)
		}
		_, err := os.Stat(path)
		ok := err == nil
		allOK = allOK && ok
		detail := "exists"
		if !ok {
			detail = "missing"
		}
		results = append(results, CheckResult{
			Name:   "file:" + file,
			OK:     ok,
			Detail: detail,
		})
	}

	goVersionResult, hasCheck := goVersionCheck(cfg, cwd)
	if hasCheck {
		results = append(results, goVersionResult)
		allOK = allOK && goVersionResult.OK
	}

	return results, allOK
}

func goVersionCheck(cfg config.Config, cwd string) (CheckResult, bool) {
	required, ok := detectRequiredGoVersion(cfg, cwd)
	if !ok {
		return CheckResult{}, false
	}

	installed, err := detectInstalledGoVersion()
	if err != nil {
		return CheckResult{
			Name:   "go:version",
			OK:     false,
			Detail: fmt.Sprintf("required >= %s, installed: unknown (%v)", required, err),
		}, true
	}

	ok = compareVersions(installed, required) >= 0
	detail := fmt.Sprintf("installed %s >= required %s", installed, required)
	if !ok {
		detail = fmt.Sprintf("installed %s < required %s", installed, required)
	}
	return CheckResult{
		Name:   "go:version",
		OK:     ok,
		Detail: detail,
	}, true
}

func detectRequiredGoVersion(cfg config.Config, cwd string) (string, bool) {
	if cfg.Doctor.GoMinVersion != "" {
		return normalizeVersion(cfg.Doctor.GoMinVersion), true
	}
	return readGoVersionFromMod(filepath.Join(cwd, "go.mod"))
}

func readGoVersionFromMod(path string) (string, bool) {
	fd, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer fd.Close()

	goLine := regexp.MustCompile(`^go\s+([0-9]+(?:\.[0-9]+){1,2})\s*$`)
	scanner := bufio.NewScanner(fd)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		matches := goLine.FindStringSubmatch(line)
		if len(matches) == 2 {
			return normalizeVersion(matches[1]), true
		}
	}
	return "", false
}

func detectInstalledGoVersion() (string, error) {
	out, err := exec.Command("go", "version").CombinedOutput()
	if err != nil {
		return "", err
	}
	re := regexp.MustCompile(`go([0-9]+(?:\.[0-9]+){1,2})`)
	matches := re.FindStringSubmatch(string(out))
	if len(matches) != 2 {
		return "", fmt.Errorf("unexpected go version output: %s", strings.TrimSpace(string(out)))
	}
	return normalizeVersion(matches[1]), nil
}

func compareVersions(a, b string) int {
	pa, okA := parseVersion(normalizeVersion(a))
	pb, okB := parseVersion(normalizeVersion(b))
	if !okA || !okB {
		return strings.Compare(a, b)
	}
	for i := 0; i < len(pa); i++ {
		if pa[i] < pb[i] {
			return -1
		}
		if pa[i] > pb[i] {
			return 1
		}
	}
	return 0
}

func normalizeVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "go")
	return v
}

func parseVersion(v string) ([3]int, bool) {
	parts := strings.Split(v, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return [3]int{}, false
	}
	out := [3]int{}
	for i := 0; i < len(parts); i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil {
			return [3]int{}, false
		}
		out[i] = n
	}
	return out, true
}
