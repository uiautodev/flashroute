package update

import (
	"os"
	"os/exec"
	"path/filepath"
)

// restartProcess starts a fresh process and exits the current one. An in-place
// execve would reuse the process image, and macOS keeps menu bar status items
// bound to the process that created them: a relaunched desktop app would come
// back without its tray icon.
func restartProcess(exe string) error {
	cmd, err := restartCommand(exe, os.Args[1:], os.Environ())
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	os.Exit(0)
	return nil
}

// restartCommand builds the relaunch command. It is separate from
// restartProcess so tests can run it without terminating the test binary.
func restartCommand(exe string, args, env []string) (*exec.Cmd, error) {
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	cmd := exec.Command(exe, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(env, restartMarker)
	return cmd, nil
}
