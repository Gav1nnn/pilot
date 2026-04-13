package bootstrap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zhanggavin/pilot/internal/config"
	"github.com/zhanggavin/pilot/internal/discover"
	"github.com/zhanggavin/pilot/internal/runner"
	"github.com/zhanggavin/pilot/internal/workflow"
)

type Options struct {
	TaskOverride    string
	DryRun          bool
	ServicesOnly    bool
	DisableServices bool
	SessionOverride *bool
}

type Plan struct {
	ProjectDir       string     `json:"project_dir"`
	ProjectKind      string     `json:"project_kind"`
	PackageManager   string     `json:"package_manager,omitempty"`
	InstallCommand   string     `json:"install_command,omitempty"`
	MainTask         TaskRef    `json:"main_task"`
	SetupCommands    []string   `json:"setup_commands,omitempty"`
	ServiceCommands  []string   `json:"service_commands,omitempty"`
	EnvChecks        []EnvCheck `json:"env_checks,omitempty"`
	RequiredCommands []string   `json:"required_commands,omitempty"`
	SessionEnabled   bool       `json:"session_enabled"`
	SessionName      string     `json:"session_name,omitempty"`
	Warnings         []string   `json:"warnings,omitempty"`
}

type TaskRef struct {
	Name    string `json:"name"`
	Command string `json:"command"`
	Source  string `json:"source"`
}

type EnvCheck struct {
	File    string `json:"file"`
	Example string `json:"example,omitempty"`
	Exists  bool   `json:"exists"`
}

type StepResult struct {
	Name    string `json:"name"`
	Command string `json:"command,omitempty"`
	OK      bool   `json:"ok"`
	Detail  string `json:"detail"`
}

type Result struct {
	Plan    Plan         `json:"plan"`
	Steps   []StepResult `json:"steps"`
	Success bool         `json:"success"`
}

func BuildPlan(dir string, cfg config.Config, opts Options) (Plan, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return Plan{}, err
	}

	plan := Plan{
		ProjectDir:       absDir,
		ProjectKind:      detectProjectKind(absDir),
		SetupCommands:    append([]string{}, cfg.Setup.Commands...),
		SessionEnabled:   resolveSessionEnabled(cfg, opts.SessionOverride),
		SessionName:      filepath.Base(absDir),
		RequiredCommands: []string{},
	}

	tasks, err := discover.DiscoverTasks(absDir, cfg)
	if err != nil {
		return Plan{}, err
	}

	pm := detectPackageManager(absDir)
	plan.PackageManager = pm
	plan.InstallCommand = detectInstallCommand(absDir, pm)

	mainTask, _, installCmd, warnings, taskErr := selectMainTask(absDir, cfg, tasks, opts.TaskOverride)
	if taskErr == nil {
		plan.MainTask = mainTask
		plan.InstallCommand = installCmd
		plan.Warnings = append(plan.Warnings, warnings...)
	} else if !opts.ServicesOnly {
		return Plan{}, taskErr
	} else {
		plan.Warnings = append(plan.Warnings, "services-only mode: skipping main task resolution")
	}

	plan.EnvChecks = collectEnvChecks(absDir, cfg)
	if shouldUseServices(cfg, opts.DisableServices) {
		serviceCmds, serviceWarnings, svcErr := buildServiceCommands(absDir, cfg)
		if svcErr != nil {
			return Plan{}, svcErr
		}
		plan.ServiceCommands = serviceCmds
		plan.Warnings = append(plan.Warnings, serviceWarnings...)
	}

	upServicesMode := strings.TrimSpace(strings.ToLower(cfg.Up.Services))
	if upServicesMode == "required" && !opts.DisableServices && len(plan.ServiceCommands) == 0 {
		return Plan{}, errors.New("services are required but no service command was discovered")
	}

	plan.RequiredCommands = requiredCommands(cfg, plan)
	return plan, nil
}

func Execute(plan Plan, cfg config.Config, opts Options, stderr io.Writer) (Result, error) {
	result := Result{
		Plan:  plan,
		Steps: []StepResult{},
	}

	logStage(stderr, "check", "checking required commands")
	for _, cmdName := range plan.RequiredCommands {
		ok := hasCommand(cmdName)
		step := StepResult{
			Name:   "command:" + cmdName,
			OK:     ok,
			Detail: "found",
		}
		if !ok {
			step.Detail = "missing"
		}
		result.Steps = append(result.Steps, step)
		if !ok {
			result.Success = false
			return result, fmt.Errorf("required command not found: %s", cmdName)
		}
	}

	logStage(stderr, "env", "checking environment files")
	for _, env := range plan.EnvChecks {
		if env.Exists {
			result.Steps = append(result.Steps, StepResult{
				Name:   "env:" + env.File,
				OK:     true,
				Detail: "exists",
			})
			continue
		}
		detail := "missing"
		if env.Example != "" {
			detail = "missing, try copying from " + env.Example
		}
		result.Steps = append(result.Steps, StepResult{
			Name:   "env:" + env.File,
			OK:     false,
			Detail: detail,
		})
		result.Success = false
		return result, fmt.Errorf("required environment file is missing: %s", env.File)
	}

	logStage(stderr, "setup", "running setup commands")
	for _, command := range plan.SetupCommands {
		step, err := executeCommandStep("setup", command, plan.ProjectDir, opts.DryRun)
		result.Steps = append(result.Steps, step)
		if err != nil {
			result.Success = false
			return result, err
		}
	}

	if len(plan.ServiceCommands) > 0 {
		logStage(stderr, "services", "starting service dependencies")
		for _, command := range plan.ServiceCommands {
			step, err := executeCommandStep("service", command, plan.ProjectDir, opts.DryRun)
			result.Steps = append(result.Steps, step)
			if err != nil {
				result.Success = false
				return result, err
			}
		}
	}

	if opts.ServicesOnly {
		result.Success = true
		return result, nil
	}

	if shouldRunInstall(cfg, plan.InstallCommand) {
		logStage(stderr, "install", "installing project dependencies")
		step, err := executeCommandStep("install", plan.InstallCommand, plan.ProjectDir, opts.DryRun)
		result.Steps = append(result.Steps, step)
		if err != nil {
			result.Success = false
			return result, err
		}
	}

	logStage(stderr, "task", "running main task")
	taskStep, err := executeCommandStep("task:"+plan.MainTask.Name, plan.MainTask.Command, plan.ProjectDir, opts.DryRun)
	result.Steps = append(result.Steps, taskStep)
	if err != nil {
		result.Success = false
		return result, err
	}

	if plan.SessionEnabled {
		logStage(stderr, "session", "starting session")
		if opts.DryRun {
			result.Steps = append(result.Steps, StepResult{
				Name:    "session",
				Command: "session",
				OK:      true,
				Detail:  "dry-run",
			})
		} else if err := workflow.StartSession(cfg, plan.ProjectDir, plan.SessionName); err != nil {
			result.Steps = append(result.Steps, StepResult{
				Name:   "session",
				OK:     false,
				Detail: err.Error(),
			})
			result.Success = false
			return result, err
		} else {
			result.Steps = append(result.Steps, StepResult{
				Name:   "session",
				OK:     true,
				Detail: "started",
			})
		}
	}

	result.Success = true
	return result, nil
}

func (r Result) JSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

func logStage(out io.Writer, stage, detail string) {
	if out == nil {
		return
	}
	fmt.Fprintf(out, "[%s] %s\n", stage, detail)
}

func executeCommandStep(name, command, dir string, dryRun bool) (StepResult, error) {
	step := StepResult{
		Name:    name,
		Command: command,
		OK:      true,
		Detail:  "ok",
	}
	if strings.TrimSpace(command) == "" {
		return step, nil
	}
	if dryRun {
		step.Detail = "dry-run"
		return step, nil
	}
	if err := runner.RunInDir(command, dir); err != nil {
		step.OK = false
		step.Detail = err.Error()
		return step, fmt.Errorf("%s failed: %w", name, err)
	}
	return step, nil
}

func shouldRunInstall(cfg config.Config, command string) bool {
	if strings.TrimSpace(command) == "" {
		return false
	}
	if cfg.Up.Install == nil {
		return true
	}
	return *cfg.Up.Install
}

func shouldUseServices(cfg config.Config, disabled bool) bool {
	if disabled {
		return false
	}
	mode := strings.TrimSpace(strings.ToLower(cfg.Up.Services))
	return mode != "off"
}

func resolveSessionEnabled(cfg config.Config, override *bool) bool {
	if override != nil {
		return *override
	}
	switch strings.TrimSpace(strings.ToLower(cfg.Up.Session)) {
	case "on":
		return true
	case "off":
		return false
	default:
		return config.SessionEnabled(cfg)
	}
}

func detectProjectKind(dir string) string {
	goProject := fileExists(filepath.Join(dir, "go.mod"))
	nodeProject := fileExists(filepath.Join(dir, "package.json"))
	switch {
	case goProject && nodeProject:
		return "mixed"
	case goProject:
		return "go"
	case nodeProject:
		return "node"
	default:
		return "unknown"
	}
}

func selectMainTask(dir string, cfg config.Config, tasks []discover.Task, override string) (TaskRef, string, string, []string, error) {
	if strings.TrimSpace(override) != "" {
		return taskFromOverride(override, tasks), detectPackageManager(dir), detectInstallCommand(dir, detectPackageManager(dir)), nil, nil
	}
	if strings.TrimSpace(cfg.Up.Task) != "" {
		return taskFromOverride(cfg.Up.Task, tasks), detectPackageManager(dir), detectInstallCommand(dir, detectPackageManager(dir)), nil, nil
	}

	pm := detectPackageManager(dir)
	install := detectInstallCommand(dir, pm)

	if pm != "" {
		script, ok := detectNodeScript(dir)
		if ok {
			return TaskRef{
				Name:    "script:" + script,
				Command: scriptRunCommand(pm, script),
				Source:  "package.json",
			}, pm, install, nil, nil
		}
	}

	if task, ok := pickByName(tasks, []string{
		"dev", "run", "start",
		"npm:dev", "npm:start", "npm:serve",
		"just:dev", "just:run", "just:start",
	}); ok {
		return TaskRef{Name: task.Name, Command: task.Command, Source: task.Source}, pm, install, nil, nil
	}

	if fallback, ok := goFallbackTask(dir); ok {
		return fallback, pm, install, []string{"using go fallback command because no declared dev task was found"}, nil
	}

	if len(tasks) == 1 {
		task := tasks[0]
		return TaskRef{Name: task.Name, Command: task.Command, Source: task.Source}, pm, install, []string{"using single discovered task"}, nil
	}

	return TaskRef{}, pm, install, nil, errors.New("unable to determine a main startup task; set up.task or use --task")
}

func taskFromOverride(value string, tasks []discover.Task) TaskRef {
	v := strings.TrimSpace(value)
	for _, task := range tasks {
		if task.Name == v {
			return TaskRef{Name: task.Name, Command: task.Command, Source: task.Source}
		}
	}
	return TaskRef{
		Name:    "custom",
		Command: v,
		Source:  "override",
	}
}

func pickByName(tasks []discover.Task, names []string) (discover.Task, bool) {
	for _, name := range names {
		for _, task := range tasks {
			if task.Name == name {
				return task, true
			}
		}
	}
	return discover.Task{}, false
}

func goFallbackTask(dir string) (TaskRef, bool) {
	cmdDir := filepath.Join(dir, "cmd")
	entries, err := os.ReadDir(cmdDir)
	if err == nil {
		dirs := []string{}
		for _, entry := range entries {
			if entry.IsDir() {
				dirs = append(dirs, entry.Name())
			}
		}
		if len(dirs) == 1 {
			return TaskRef{
				Name:    "go:cmd",
				Command: "go run ./cmd/" + dirs[0],
				Source:  "fallback",
			}, true
		}
	}
	if fileExists(filepath.Join(dir, "go.mod")) {
		return TaskRef{
			Name:    "go:run",
			Command: "go run .",
			Source:  "fallback",
		}, true
	}
	return TaskRef{}, false
}

func detectPackageManager(dir string) string {
	switch {
	case fileExists(filepath.Join(dir, "pnpm-lock.yaml")):
		return "pnpm"
	case fileExists(filepath.Join(dir, "yarn.lock")):
		return "yarn"
	case fileExists(filepath.Join(dir, "package-lock.json")):
		return "npm"
	case fileExists(filepath.Join(dir, "package.json")):
		return "npm"
	default:
		return ""
	}
}

func detectInstallCommand(dir, pm string) string {
	switch pm {
	case "pnpm":
		return "pnpm install"
	case "yarn":
		return "yarn install"
	case "npm":
		return "npm install"
	}
	if fileExists(filepath.Join(dir, "go.mod")) {
		return "go mod download"
	}
	return ""
}

func detectNodeScript(dir string) (string, bool) {
	raw, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return "", false
	}
	var parsed struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", false
	}
	for _, name := range []string{"dev", "start", "serve"} {
		if value := strings.TrimSpace(parsed.Scripts[name]); value != "" {
			return name, true
		}
	}
	return "", false
}

func scriptRunCommand(pm, script string) string {
	switch pm {
	case "yarn":
		return "yarn run " + script
	case "pnpm":
		return "pnpm run " + script
	default:
		return "npm run " + script
	}
}

func buildServiceCommands(dir string, cfg config.Config) ([]string, []string, error) {
	commands := []string{}
	warnings := []string{}

	if cfg.Services.ComposeFile != "" {
		composePath := cfg.Services.ComposeFile
		if !filepath.IsAbs(composePath) {
			composePath = filepath.Join(dir, composePath)
		}
		if fileExists(composePath) {
			command := composeCommand(composePath, cfg.Services.ComposeServices)
			commands = append(commands, command)
		} else {
			warnings = append(warnings, "configured compose_file not found: "+cfg.Services.ComposeFile)
		}
	} else {
		if composePath := detectComposeFile(dir); composePath != "" {
			command := composeCommand(composePath, cfg.Services.ComposeServices)
			commands = append(commands, command)
		}
	}

	commands = append(commands, cfg.Services.Commands...)

	return commands, warnings, nil
}

func detectComposeFile(dir string) string {
	for _, name := range []string{
		"compose.yaml",
		"compose.yml",
		"docker-compose.yaml",
		"docker-compose.yml",
	} {
		path := filepath.Join(dir, name)
		if fileExists(path) {
			return path
		}
	}
	return ""
}

func composeCommand(composePath string, services []string) string {
	switch {
	case hasCommand("docker"):
		base := "docker compose"
		return composeWithServices(base, composePath, services)
	case hasCommand("docker-compose"):
		base := "docker-compose"
		return composeWithServices(base, composePath, services)
	default:
		return composeWithServices("docker compose", composePath, services)
	}
}

func composeWithServices(base, composePath string, services []string) string {
	parts := []string{base, "-f", shellQuote(composePath), "up", "-d"}
	if len(services) > 0 {
		parts = append(parts, services...)
	}
	return strings.Join(parts, " ")
}

func shellQuote(v string) string {
	if v == "" {
		return "''"
	}
	if !strings.ContainsAny(v, " \t\n'\"\\") {
		return v
	}
	return "'" + strings.ReplaceAll(v, "'", "'\"'\"'") + "'"
}

func collectEnvChecks(dir string, cfg config.Config) []EnvCheck {
	required := append([]string{}, cfg.Env.Files...)
	checks := []EnvCheck{}

	if len(required) == 0 && fileExists(filepath.Join(dir, ".env.example")) {
		required = append(required, ".env")
	}
	required = uniqueStrings(required)

	for _, file := range required {
		path := file
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, file)
		}
		example := detectEnvExample(dir, file, cfg.Env.Examples)
		checks = append(checks, EnvCheck{
			File:    file,
			Example: example,
			Exists:  fileExists(path),
		})
	}
	return checks
}

func detectEnvExample(dir, file string, configured []string) string {
	for _, candidate := range configured {
		path := candidate
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, candidate)
		}
		if fileExists(path) {
			return candidate
		}
	}

	defaultCandidates := []string{
		file + ".example",
		".env.example",
	}
	for _, candidate := range defaultCandidates {
		path := candidate
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, candidate)
		}
		if fileExists(path) {
			return candidate
		}
	}

	return ""
}

func requiredCommands(cfg config.Config, plan Plan) []string {
	commands := append([]string{}, cfg.Doctor.Commands...)
	addCommandNames(&commands, plan.SetupCommands)
	addCommandNames(&commands, plan.ServiceCommands)
	addCommandNames(&commands, []string{plan.InstallCommand, plan.MainTask.Command})

	if plan.SessionEnabled {
		if cfg.Session.Command == "" {
			commands = append(commands, "tmux")
		} else {
			addCommandNames(&commands, []string{cfg.Session.Command})
		}
	}

	out := []string{}
	for _, name := range uniqueStrings(commands) {
		if name == "" {
			continue
		}
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

func addCommandNames(out *[]string, commands []string) {
	for _, command := range commands {
		name := leadingCommand(command)
		if name != "" {
			*out = append(*out, name)
		}
	}
}

func leadingCommand(command string) string {
	fields := strings.Fields(strings.TrimSpace(command))
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func hasCommand(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

func uniqueStrings(values []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		v := strings.TrimSpace(value)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}
