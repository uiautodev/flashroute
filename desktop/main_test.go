package main

import (
	"net"
	"testing"
	"time"

	"github.com/uiautodev/flashroute/internal/update"
)

func TestTrayTextLocalized(t *testing.T) {
	zh := trayText("zh")
	if zh.open != "打开 FlashRoute" || zh.checkUpdates != "检查更新…" || zh.quit != "退出 FlashRoute" {
		t.Fatalf("zh labels = %+v", zh)
	}
	en := trayText("en")
	if en.open != "Open FlashRoute" || en.checkUpdates != "Check for Updates…" || en.quit != "Quit FlashRoute" {
		t.Fatalf("en labels = %+v", en)
	}
}

func TestRevealOnActivate(t *testing.T) {
	cases := []struct {
		name      string
		visible   bool
		minimised bool
		want      bool
	}{
		{"hidden window", false, false, true},
		{"minimised window", false, true, true},
		{"visible window", true, false, false},
	}
	for _, c := range cases {
		if got := revealOnActivate(c.visible, c.minimised); got != c.want {
			t.Errorf("%s: revealOnActivate(%v, %v) = %v, want %v", c.name, c.visible, c.minimised, got, c.want)
		}
	}
}

// TestListenDesktopWaitsForRestartedInstance covers an in-app update where the
// new process starts before the old one has released the gateway port. The
// gateway endpoint must keep its port instead of drifting to the next one.
func TestListenDesktopWaitsForRestartedInstance(t *testing.T) {
	blocker, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := blocker.Addr().(*net.TCPAddr).Port
	t.Setenv(update.RestartEnv, "1")
	go func() {
		time.Sleep(100 * time.Millisecond)
		blocker.Close()
	}()
	ln, err := listenDesktop(port)
	if err != nil {
		t.Fatalf("listenDesktop(%d): %v", port, err)
	}
	defer ln.Close()
	if got := ln.Addr().(*net.TCPAddr).Port; got != port {
		t.Fatalf("listened on %d, want the saved port %d", got, port)
	}
}
