package workflow

import (
	"path/filepath"

	"github.com/zhanggavin/pilot/internal/config"
	"github.com/zhanggavin/pilot/internal/runner"
	"github.com/zhanggavin/pilot/internal/session"
)

func StartSession(cfg config.Config, dir, name string) error {
	if cfg.Session.Command != "" {
		return runner.RunInDir(cfg.Session.Command, dir)
	}
	sessionName := name
	if sessionName == "" {
		sessionName = filepath.Base(dir)
	}
	return session.Start(sessionName, dir)
}
