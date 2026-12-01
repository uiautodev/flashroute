package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/uiautodev/flashroute/internal/gateway"
	"github.com/uiautodev/flashroute/internal/store"
)

func staticTestHandler(t *testing.T, desktop bool) http.Handler {
	t.Helper()
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	return New(st, gateway.New(st), Options{Version: "test", Desktop: desktop}).Handler()
}

func getPath(t *testing.T, h http.Handler, path string, webview bool) (int, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if webview {
		req.Header.Set("x-wails-window-id", "1")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func TestStaticInjectsWailsRuntimeInDesktopWebview(t *testing.T) {
	h := staticTestHandler(t, true)
	for _, path := range []string{"/", "/settings"} {
		code, body := getPath(t, h, path, true)
		if code != http.StatusOK {
			t.Fatalf("%s: status %d", path, code)
		}
		if strings.Count(body, desktopRuntimeScript) != 1 {
			t.Fatalf("%s: expected the Wails runtime script once", path)
		}
	}
}

func TestStaticOmitsWailsRuntimeOutsideWebview(t *testing.T) {
	// The desktop gateway port is also served to normal browsers, and the
	// server build has no /wails/runtime.js at all.
	for _, desktop := range []bool{false, true} {
		h := staticTestHandler(t, desktop)
		code, body := getPath(t, h, "/", false)
		if code != http.StatusOK {
			t.Fatalf("desktop=%v: status %d", desktop, code)
		}
		if strings.Contains(body, desktopRuntimeScript) {
			t.Fatalf("desktop=%v: browser requests must not load the Wails runtime", desktop)
		}
	}
}

func TestWithDesktopRuntimeWithoutHead(t *testing.T) {
	got := string(withDesktopRuntime([]byte("<html><body></body></html>")))
	if !strings.HasSuffix(got, desktopRuntimeScript) {
		t.Fatalf("expected script appended, got %q", got)
	}
}
