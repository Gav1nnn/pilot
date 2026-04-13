package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const localConfigName = ".pilot.yaml"

type Config struct {
	ProjectRoots []string          `yaml:"project_roots"`
	Session      SessionConfig     `yaml:"session"`
	Tasks        map[string]string `yaml:"tasks"`
	Doctor       DoctorConfig      `yaml:"doctor"`
	Setup        SetupConfig       `yaml:"setup"`
	Services     ServicesConfig    `yaml:"services"`
	Up           UpConfig          `yaml:"up"`
	Env          EnvConfig         `yaml:"env"`
}

type SessionConfig struct {
	Enabled *bool  `yaml:"enabled"`
	Command string `yaml:"command"`
}

type DoctorConfig struct {
	Commands     []string `yaml:"commands"`
	Env          []string `yaml:"env"`
	Files        []string `yaml:"files"`
	GoMinVersion string   `yaml:"go_min_version"`
}

type SetupConfig struct {
	Commands []string `yaml:"commands"`
}

type ServicesConfig struct {
	ComposeFile     string   `yaml:"compose_file"`
	ComposeServices []string `yaml:"compose_services"`
	Commands        []string `yaml:"commands"`
}

type UpConfig struct {
	Task     string `yaml:"task"`
	Install  *bool  `yaml:"install"`
	Services string `yaml:"services"`
	Session  string `yaml:"session"`
}

type EnvConfig struct {
	Files    []string `yaml:"files"`
	Examples []string `yaml:"examples"`
}

func Default() Config {
	return Config{
		ProjectRoots: []string{"~/code", "~/workspace", "~/src"},
		Session: SessionConfig{
			Enabled: boolPtr(false),
		},
		Tasks: map[string]string{},
		Doctor: DoctorConfig{
			Commands: []string{"git"},
		},
	}
}

func Load(cwd, explicitPath string) (Config, string, error) {
	cfg := Default()
	sources := []string{}

	globalPath, err := globalConfigPath()
	if err != nil {
		return cfg, "", err
	}
	if fileExists(globalPath) {
		globalCfg, err := readConfig(globalPath)
		if err != nil {
			return cfg, "", fmt.Errorf("read global config: %w", err)
		}
		cfg = merge(cfg, globalCfg)
		sources = append(sources, globalPath)
	}

	if explicitPath != "" {
		absPath, err := absPathFrom(cwd, explicitPath)
		if err != nil {
			return cfg, strings.Join(sources, ","), err
		}
		if !fileExists(absPath) {
			return cfg, strings.Join(sources, ","), fmt.Errorf("config file not found: %s", absPath)
		}
		localCfg, err := readConfig(absPath)
		if err != nil {
			return cfg, strings.Join(sources, ","), fmt.Errorf("read config %s: %w", absPath, err)
		}
		cfg = merge(cfg, localCfg)
		sources = append(sources, absPath)
		return normalize(cfg), strings.Join(sources, ","), nil
	}

	localPath, err := findNearestLocalConfig(cwd)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return cfg, strings.Join(sources, ","), err
	}
	if err == nil {
		localCfg, readErr := readConfig(localPath)
		if readErr != nil {
			return cfg, strings.Join(sources, ","), fmt.Errorf("read local config %s: %w", localPath, readErr)
		}
		cfg = merge(cfg, localCfg)
		sources = append(sources, localPath)
	}

	return normalize(cfg), strings.Join(sources, ","), nil
}

func LocalConfigPath(cwd string) string {
	return filepath.Join(cwd, localConfigName)
}

func ExampleLocalConfig() []byte {
	return []byte(`project_roots:
  - ~/code
  - ~/workspace

session:
  enabled: true
  command: "tmux new -As my-project"

tasks:
  dev: "go run ./cmd/pilot"
  test: "go test ./..."

up:
  task: "dev"
  services: "auto"
  session: "inherit"

services:
  compose_file: "docker-compose.yml"
  compose_services:
    - db

env:
  files:
    - .env
  examples:
    - .env.example

doctor:
  commands:
    - git
    - go
    - tmux
  env:
    - GOPATH
  files:
    - go.mod
  go_min_version: "1.25"
`)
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

func absPathFrom(base, path string) (string, error) {
	if path == "" {
		return "", nil
	}
	if filepath.IsAbs(path) || strings.HasPrefix(path, "~") {
		return expandPath(path)
	}
	return filepath.Abs(filepath.Join(base, path))
}

func globalConfigPath() (string, error) {
	configRoot, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configRoot, "pilot", "config.yaml"), nil
}

func readConfig(path string) (Config, error) {
	var cfg Config
	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func merge(base, override Config) Config {
	out := base

	if len(override.ProjectRoots) > 0 {
		out.ProjectRoots = append([]string{}, override.ProjectRoots...)
	}
	if override.Session.Command != "" {
		out.Session.Command = override.Session.Command
	}
	if override.Session.Enabled != nil {
		value := *override.Session.Enabled
		out.Session.Enabled = &value
	}

	if out.Tasks == nil {
		out.Tasks = map[string]string{}
	}
	for k, v := range override.Tasks {
		out.Tasks[k] = v
	}

	out.Doctor.Commands = mergeUnique(out.Doctor.Commands, override.Doctor.Commands)
	out.Doctor.Env = mergeUnique(out.Doctor.Env, override.Doctor.Env)
	out.Doctor.Files = mergeUnique(out.Doctor.Files, override.Doctor.Files)
	if strings.TrimSpace(override.Doctor.GoMinVersion) != "" {
		out.Doctor.GoMinVersion = strings.TrimSpace(override.Doctor.GoMinVersion)
	}

	out.Setup.Commands = mergeUnique(out.Setup.Commands, override.Setup.Commands)
	if strings.TrimSpace(override.Services.ComposeFile) != "" {
		out.Services.ComposeFile = strings.TrimSpace(override.Services.ComposeFile)
	}
	out.Services.ComposeServices = mergeUnique(out.Services.ComposeServices, override.Services.ComposeServices)
	out.Services.Commands = mergeUnique(out.Services.Commands, override.Services.Commands)

	if strings.TrimSpace(override.Up.Task) != "" {
		out.Up.Task = strings.TrimSpace(override.Up.Task)
	}
	if override.Up.Install != nil {
		value := *override.Up.Install
		out.Up.Install = &value
	}
	if strings.TrimSpace(override.Up.Services) != "" {
		out.Up.Services = strings.TrimSpace(override.Up.Services)
	}
	if strings.TrimSpace(override.Up.Session) != "" {
		out.Up.Session = strings.TrimSpace(override.Up.Session)
	}

	out.Env.Files = mergeUnique(out.Env.Files, override.Env.Files)
	out.Env.Examples = mergeUnique(out.Env.Examples, override.Env.Examples)

	return out
}

func normalize(cfg Config) Config {
	cfg.ProjectRoots = uniqueStrings(cfg.ProjectRoots)
	cfg.Doctor.Commands = uniqueStrings(cfg.Doctor.Commands)
	cfg.Doctor.Env = uniqueStrings(cfg.Doctor.Env)
	cfg.Doctor.Files = uniqueStrings(cfg.Doctor.Files)
	cfg.Doctor.GoMinVersion = strings.TrimSpace(cfg.Doctor.GoMinVersion)
	cfg.Setup.Commands = uniqueStrings(cfg.Setup.Commands)
	cfg.Services.ComposeFile = strings.TrimSpace(cfg.Services.ComposeFile)
	cfg.Services.ComposeServices = uniqueStrings(cfg.Services.ComposeServices)
	cfg.Services.Commands = uniqueStrings(cfg.Services.Commands)
	cfg.Up.Task = strings.TrimSpace(cfg.Up.Task)
	cfg.Up.Services = strings.ToLower(strings.TrimSpace(cfg.Up.Services))
	cfg.Up.Session = strings.ToLower(strings.TrimSpace(cfg.Up.Session))
	cfg.Env.Files = uniqueStrings(cfg.Env.Files)
	cfg.Env.Examples = uniqueStrings(cfg.Env.Examples)
	if cfg.Session.Enabled == nil {
		cfg.Session.Enabled = boolPtr(false)
	}
	return cfg
}

func boolPtr(v bool) *bool {
	return &v
}

func SessionEnabled(cfg Config) bool {
	if cfg.Session.Enabled == nil {
		return false
	}
	return *cfg.Session.Enabled
}

func mergeUnique(base, extra []string) []string {
	out := append([]string{}, base...)
	for _, v := range extra {
		if v == "" {
			continue
		}
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

func uniqueStrings(values []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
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

func findNearestLocalConfig(start string) (string, error) {
	current := start
	for {
		candidate := filepath.Join(current, localConfigName)
		if fileExists(candidate) {
			return candidate, nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", os.ErrNotExist
		}
		current = parent
	}
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}
