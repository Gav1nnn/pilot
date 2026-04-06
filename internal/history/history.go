package history

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type Entry struct {
	Count    int       `json:"count"`
	LastUsed time.Time `json:"last_used"`
}

type Store struct {
	Projects map[string]Entry `json:"projects"`
	Tasks    map[string]Entry `json:"tasks"`
}

func Load() (Store, error) {
	path, err := historyPath()
	if err != nil {
		return Store{}, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return emptyStore(), nil
		}
		return Store{}, err
	}
	var store Store
	if err := json.Unmarshal(raw, &store); err != nil {
		return Store{}, err
	}
	normalize(&store)
	return store, nil
}

func Save(store Store) error {
	path, err := historyPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	normalize(&store)
	raw, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

func RecordProject(path string) error {
	store, err := Load()
	if err != nil {
		return err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	entry := store.Projects[abs]
	entry.Count++
	entry.LastUsed = time.Now()
	store.Projects[abs] = entry
	return Save(store)
}

func RecordTask(cwd, name string) error {
	store, err := Load()
	if err != nil {
		return err
	}
	abs, err := filepath.Abs(cwd)
	if err != nil {
		return err
	}
	key := taskKey(abs, name)
	entry := store.Tasks[key]
	entry.Count++
	entry.LastUsed = time.Now()
	store.Tasks[key] = entry
	return Save(store)
}

func (s Store) ProjectUsage(path string) (Entry, bool) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return Entry{}, false
	}
	entry, ok := s.Projects[abs]
	return entry, ok
}

func (s Store) TaskUsage(cwd, name string) (Entry, bool) {
	abs, err := filepath.Abs(cwd)
	if err != nil {
		return Entry{}, false
	}
	entry, ok := s.Tasks[taskKey(abs, name)]
	return entry, ok
}

func normalize(store *Store) {
	if store.Projects == nil {
		store.Projects = map[string]Entry{}
	}
	if store.Tasks == nil {
		store.Tasks = map[string]Entry{}
	}
}

func emptyStore() Store {
	return Store{
		Projects: map[string]Entry{},
		Tasks:    map[string]Entry{},
	}
}

func historyPath() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "pilot", "history.json"), nil
}

func taskKey(cwd, name string) string {
	return cwd + "::" + name
}
