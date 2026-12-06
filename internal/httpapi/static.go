package httpapi

import (
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
)

func staticFiles(assets fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestPath := r.URL.Path
		if assets == nil || reservedPath(requestPath) || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
			writeError(w, r, http.StatusNotFound, "NOT_FOUND", "The requested resource was not found.")
			return
		}
		name := "index.html"
		cache := "no-cache"
		switch {
		case strings.HasPrefix(requestPath, "/assets/"):
			name = strings.TrimPrefix(requestPath, "/")
			cache = "public, max-age=31536000, immutable"
		case requestPath == "/favicon.svg":
			name = "favicon.svg"
		case requestPath == "/":
		default:
			w.Header().Add("Vary", "Accept")
			if path.Ext(requestPath) != "" || !acceptsHTML(r.Header.Get("Accept")) {
				writeError(w, r, http.StatusNotFound, "NOT_FOUND", "The requested resource was not found.")
				return
			}
		}
		if !serveFile(w, r, assets, name, cache) {
			writeError(w, r, http.StatusNotFound, "NOT_FOUND", "The requested resource was not found.")
		}
	}
}

func serveFile(w http.ResponseWriter, r *http.Request, assets fs.FS, name, cache string) bool {
	file, err := assets.Open(name)
	if err != nil {
		return false
	}
	defer file.Close()
	stat, err := file.Stat()
	content, seekable := file.(io.ReadSeeker)
	if err != nil || !stat.Mode().IsRegular() || !seekable {
		return false
	}
	w.Header().Set("Cache-Control", cache)
	http.ServeContent(w, r, name, stat.ModTime(), content)
	return true
}

func reservedPath(p string) bool {
	for _, prefix := range []string{"/api", "/ws", "/health", "/ready", "/assets"} {
		if p == prefix || (prefix != "/assets" && strings.HasPrefix(p, prefix+"/")) {
			return true
		}
	}
	return false
}

func acceptsHTML(value string) bool {
	for _, entry := range strings.Split(value, ",") {
		mediaType, params, err := mime.ParseMediaType(strings.TrimSpace(entry))
		if err != nil || mediaType != "text/html" {
			continue
		}
		if q, found := params["q"]; found {
			weight, err := strconv.ParseFloat(q, 64)
			if err != nil || !(weight > 0 && weight <= 1) {
				continue
			}
		}
		return true
	}
	return false
}
