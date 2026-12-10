// Package pwa serves the installable app assets from the application binary.
package pwa

import (
	"embed"
	"net/http"
)

//go:embed assets/*
var assets embed.FS

func Register(mux *http.ServeMux) {
	for route, asset := range map[string]string{
		"/manifest.webmanifest":     "manifest.webmanifest",
		"/sw.js":                    "sw.js",
		"/pwa/register.js":          "register.js",
		"/pwa/icon-192.png":         "icon-192.png",
		"/pwa/icon-512.png":         "icon-512.png",
		"/pwa/apple-touch-icon.png": "apple-touch-icon.png",
		"/pwa/offline.html":         "offline.html",
	} {
		data, err := assets.ReadFile("assets/" + asset)
		if err != nil {
			panic(err)
		}
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				w.Header().Set("Allow", "GET, HEAD")
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			w.Header().Set("Cache-Control", "no-cache")
			switch asset {
			case "manifest.webmanifest":
				w.Header().Set("Content-Type", "application/manifest+json")
			case "sw.js", "register.js":
				w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			case "offline.html":
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
			default:
				w.Header().Set("Content-Type", "image/png")
			}
			if r.Method != http.MethodHead {
				_, _ = w.Write(data)
			}
		})
	}
}
