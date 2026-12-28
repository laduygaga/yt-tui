package player

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

const panePollInterval = 300 * time.Millisecond

// mpv exits with this status when it cannot play the file.
const mpvPlayFailedStatus = 2

// mpv exits with this status on Ctrl+C.
const mpvInterruptedStatus = 4

var ErrPlayFailed = errors.New("player could not play the file")

// process is a running player, either a child process or a tmux pane.
type process interface {
	Kill()
	Wait() error
}

type childProcess struct{ cmd *exec.Cmd }

func startChild(name string, args []string) (process, error) {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return childProcess{cmd}, nil
}

func (c childProcess) Kill() { c.cmd.Process.Kill() }

func (c childProcess) Wait() error { return PlayError(c.cmd.Wait()) }

// PlayError maps mpv's "cannot play" exit status to ErrPlayFailed and ignores
// the one for being interrupted by the user.
func PlayError(err error) error {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		switch exitErr.ExitCode() {
		case mpvPlayFailedStatus:
			return ErrPlayFailed
		case mpvInterruptedStatus:
			return nil
		}
	}
	return err
}

type tmuxPane struct {
	id     string
	pid    int
	exited atomic.Bool
}

// startPane runs the player in a new tmux pane beside the current one.
func startPane(name string, args []string) (process, error) {
	tmuxArgs := []string{"split-window", "-d", "-h", "-l", "60%", "-P", "-F", "#{pane_id} #{pane_pid}"}
	if current := os.Getenv("TMUX_PANE"); current != "" {
		tmuxArgs = append(tmuxArgs, "-t", current)
	}
	tmuxArgs = append(tmuxArgs, "--", name)
	for _, arg := range args {
		// tmux reads a trailing ";" as a command separator.
		if strings.HasSuffix(arg, ";") {
			arg = strings.TrimSuffix(arg, ";") + `\;`
		}
		tmuxArgs = append(tmuxArgs, arg)
	}

	out, err := exec.Command("tmux", tmuxArgs...).Output()
	if err != nil {
		return nil, fmt.Errorf("tmux split-window: %w", err)
	}

	pane := &tmuxPane{}
	if _, err := fmt.Sscan(string(out), &pane.id, &pane.pid); err != nil {
		return nil, fmt.Errorf("unexpected tmux output %q: %w", out, err)
	}
	// Keep the pane after mpv exits so that Wait can read the exit status.
	exec.Command("tmux", "set-option", "-p", "-t", pane.id, "remain-on-exit", "on").Run()
	return pane, nil
}

func (t *tmuxPane) Kill() {
	// SIGKILL, so an old mpv cannot remove the next one's IPC socket on its way out.
	if !t.exited.Load() {
		syscall.Kill(t.pid, syscall.SIGKILL)
	}
	exec.Command("tmux", "kill-pane", "-t", t.id).Run()
}

func (t *tmuxPane) Wait() error {
	defer t.exited.Store(true)
	for {
		out, err := exec.Command("tmux", "display-message", "-p", "-t", t.id, "#{pane_dead}:#{pane_dead_status}").Output()
		dead, status, _ := strings.Cut(strings.TrimSpace(string(out)), ":")
		switch {
		case err == nil && dead == "0":
			time.Sleep(panePollInterval)
		case err == nil && dead == "1":
			exec.Command("tmux", "kill-pane", "-t", t.id).Run()
			if code, _ := strconv.Atoi(status); code == mpvPlayFailedStatus {
				return ErrPlayFailed
			}
			return nil
		default:
			// The user closed the pane.
			return nil
		}
	}
}
