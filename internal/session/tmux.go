package session

import (
	"fmt"
	"os"
	"os/exec"
)

func Start(name, dir string) error {
	if _, err := exec.LookPath("tmux"); err != nil {
		return fmt.Errorf("tmux not found in PATH")
	}
	if os.Getenv("TMUX") != "" {
		return switchInsideTmux(name, dir)
	}
	cmd := exec.Command("tmux", "new-session", "-A", "-s", name, "-c", dir)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func switchInsideTmux(name, dir string) error {
	has := exec.Command("tmux", "has-session", "-t", name)
	if err := has.Run(); err != nil {
		create := exec.Command("tmux", "new-session", "-d", "-s", name, "-c", dir)
		create.Stdin = os.Stdin
		create.Stdout = os.Stdout
		create.Stderr = os.Stderr
		if err := create.Run(); err != nil {
			return err
		}
	}
	switchCmd := exec.Command("tmux", "switch-client", "-t", name)
	switchCmd.Stdin = os.Stdin
	switchCmd.Stdout = os.Stdout
	switchCmd.Stderr = os.Stderr
	return switchCmd.Run()
}
