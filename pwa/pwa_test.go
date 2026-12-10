package pwa

import (
	"bytes"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestManifestAndIcons(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux)
	get := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: %d", path, w.Code)
		}
		return w
	}
	var manifest struct {
		StartURL, Scope, Display string
		Icons                    []struct {
			Src   string
			Sizes string
		}
	}
	if err := json.Unmarshal(get("/manifest.webmanifest").Body.Bytes(), &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Scope != "/" || manifest.Display != "standalone" {
		t.Fatalf("invalid manifest: %+v", manifest)
	}
	for i, size := range []int{192, 512} {
		cfg, err := png.DecodeConfig(bytes.NewReader(get(manifest.Icons[i].Src).Body.Bytes()))
		if err != nil || cfg.Width != size || cfg.Height != size {
			t.Fatalf("icon %d: %+v %v", size, cfg, err)
		}
	}
	for _, path := range []string{"/sw.js", "/pwa/register.js", "/pwa/offline.html", "/pwa/apple-touch-icon.png"} {
		get(path)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("POST", path, nil))
		if w.Code != 405 {
			t.Fatalf("POST %s: %d", path, w.Code)
		}
		w = httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("HEAD", path, nil))
		if w.Code != 200 || w.Body.Len() != 0 {
			t.Fatalf("HEAD %s", path)
		}
	}
}
