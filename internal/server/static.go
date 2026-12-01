package server

import (
	"bytes"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/uiautodev/flashroute/frontend"
)

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api" || r.URL.Path == "/v1" || strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/v1/") {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	sub, err := fs.Sub(frontend.BuildFS, "build")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "frontend assets unavailable")
		return
	}
	file := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if file == "" || file == "." {
		file = "index.html"
	}
	if strings.HasPrefix(file, "../") {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	data, err := fs.ReadFile(sub, file)
	if err != nil {
		if path.Ext(file) != "" {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		file = "index.html"
		data, err = fs.ReadFile(sub, file)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "frontend is not built")
			return
		}
	}
	if ct := mime.TypeByExtension(path.Ext(file)); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	// Only the webview can load /wails/runtime.js: the Wails asset server tags
	// its requests with x-wails-window-id, while a normal browser opening the
	// desktop gateway port would get a 404 and a console error.
	if file == "index.html" && s.opts.Desktop && r.Header.Get("x-wails-window-id") != "" {
		data = withDesktopRuntime(data)
	}
	if file == "index.html" {
		w.Header().Set("Cache-Control", "no-cache")
	} else if strings.HasPrefix(file, "_app/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	_, _ = w.Write(data)
}

// desktopRuntimeScript loads the Wails v3 frontend runtime. Its Browser bridge
// is the only way to open a URL in the system browser: window.open is a no-op
// in the desktop webview, and the Wails v2 window.runtime object no longer
// exists.
const desktopRuntimeScript = `<script type="module" src="/wails/runtime.js"></script>`

// withDesktopRuntime injects the Wails runtime into the SvelteKit shell. The
// script is a module, so it runs before the app's own module entry point.
func withDesktopRuntime(html []byte) []byte {
	const head = "</head>"
	if i := bytes.Index(html, []byte(head)); i >= 0 {
		out := make([]byte, 0, len(html)+len(desktopRuntimeScript))
		out = append(out, html[:i]...)
		out = append(out, desktopRuntimeScript...)
		out = append(out, html[i:]...)
		return out
	}
	return append(html, desktopRuntimeScript...)
}
