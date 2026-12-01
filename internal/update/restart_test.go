package update

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

const restartHelperEnv = "FLASHROUTE_RESTART_TEST_HELPER"

// TestRestartCommandRunsFreshProcess doubles as the helper process: the
// relaunched copy of the test binary only succeeds when RestartEnv is set.
func TestRestartCommandRunsFreshProcess(t *testing.T) {
	if os.Getenv(restartHelperEnv) == "1" {
		if os.Getenv(RestartEnv) != "1" {
			os.Exit(3)
		}
		os.Exit(0)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), restartHelperEnv+"=1")
	cmd, err := restartCommand(exe, []string{"-test.run=TestRestartCommandRunsFreshProcess$"}, env)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("relaunched process failed: %v\n%s", err, out.String())
	}
	if !strings.Contains(strings.Join(cmd.Env, "\n"), RestartEnv+"=1") {
		t.Fatalf("relaunch environment lacks %s=1: %v", RestartEnv, cmd.Env)
	}
}
