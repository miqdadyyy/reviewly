package runner

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Aincrads/go-project-template/internal/pkg/config"
)

const (
	pidFilePath       = "/tmp/reviewly-cli.pid"
	processStopTimout = 15 * time.Second
)

var ErrNotRunning = errors.New("reviewly cli is not running")

func StartBackground(args []string, cfg config.Config) (int, string, error) {
	running, stalePID, err := inspectPIDFile()
	if err != nil {
		return 0, "", err
	}
	if running {
		return 0, "", fmt.Errorf("reviewly cli is already running with pid %d", stalePID)
	}
	if stalePID != 0 {
		_ = os.Remove(pidFilePath)
	}

	logPath := resolveBackgroundLogPath(cfg)
	logFile, err := openBackgroundLogFile(logPath)
	if err != nil {
		return 0, "", err
	}
	defer logFile.Close()

	executablePath, err := os.Executable()
	if err != nil {
		return 0, "", err
	}

	childArgs := appendForegroundFlag(args)
	cmd := exec.Command(executablePath, childArgs...)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.Stdin = nil
	cmd.Env = os.Environ()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	workingDirectory, err := os.Getwd()
	if err != nil {
		return 0, "", err
	}
	cmd.Dir = workingDirectory

	if err := cmd.Start(); err != nil {
		return 0, "", err
	}

	if err := os.WriteFile(pidFilePath, []byte(strconv.Itoa(cmd.Process.Pid)), 0o644); err != nil {
		_ = cmd.Process.Kill()
		return 0, "", err
	}

	return cmd.Process.Pid, logPath, nil
}

func StopBackground() error {
	pid, err := readPID()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotRunning
		}
		return err
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		_ = os.Remove(pidFilePath)
		return fmt.Errorf("failed to find process %d: %w", pid, err)
	}

	if err := process.Signal(syscall.Signal(0)); err != nil {
		_ = os.Remove(pidFilePath)
		return ErrNotRunning
	}

	if err := process.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("failed to stop process %d: %w", pid, err)
	}

	if err := waitForProcessExit(pid, processStopTimout); err != nil {
		return err
	}

	if err := os.Remove(pidFilePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	return nil
}

func RestartBackground(args []string, cfg config.Config) (int, string, error) {
	if err := StopBackground(); err != nil && !errors.Is(err, ErrNotRunning) {
		return 0, "", err
	}
	return StartBackground(args, cfg)
}

func appendForegroundFlag(args []string) []string {
	for _, arg := range args {
		if arg == "--foreground" {
			return args
		}
	}

	result := make([]string, 0, len(args)+1)
	result = append(result, args...)
	result = append(result, "--foreground")
	return result
}

func resolveBackgroundLogPath(cfg config.Config) string {
	if !cfg.Log.File.Enable || strings.TrimSpace(cfg.Log.File.StdOut) == "" {
		return os.DevNull
	}

	return fmt.Sprintf(cfg.Log.File.StdOut, "app")
}

func openBackgroundLogFile(logPath string) (*os.File, error) {
	if logPath == os.DevNull {
		return os.OpenFile(os.DevNull, os.O_WRONLY, 0o644)
	}

	logDirectory := filepath.Dir(logPath)
	if logDirectory != "." {
		if err := os.MkdirAll(logDirectory, 0o755); err != nil {
			return nil, err
		}
	}

	return os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
}

func inspectPIDFile() (bool, int, error) {
	pid, err := readPID()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, 0, nil
		}
		return false, 0, err
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		return false, pid, nil
	}

	if err := process.Signal(syscall.Signal(0)); err != nil {
		return false, pid, nil
	}

	return true, pid, nil
}

func readPID() (int, error) {
	contents, err := os.ReadFile(pidFilePath)
	if err != nil {
		return 0, err
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(contents)))
	if err != nil {
		return 0, fmt.Errorf("invalid pid file %s: %w", pidFilePath, err)
	}

	return pid, nil
}

func waitForProcessExit(pid int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		process, err := os.FindProcess(pid)
		if err != nil {
			return nil
		}

		if err := process.Signal(syscall.Signal(0)); err != nil {
			return nil
		}

		time.Sleep(250 * time.Millisecond)
	}

	return fmt.Errorf("process %d did not exit within %s", pid, timeout)
}
