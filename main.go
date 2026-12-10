package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Makepad-fr/rappelconsommation/internal"
	"github.com/Makepad-fr/rappelconsommation/publicpages"
	"github.com/Makepad-fr/rappelconsommation/pwa"
	"github.com/Makepad-fr/rappelconsommation/telemetry"
)

//go:embed index.html
var indexHTML []byte

//go:embed logo.png
var logoPNG []byte

//go:embed loti-holding-product.png
var lotiHoldingProductPNG []byte

//go:embed loti-app-icon.png
var lotiAppIconPNG []byte

//go:embed loti-scanning.png
var lotiScanningPNG []byte

//go:embed openpanel.js
var openpanelJS []byte

func main() {
	if path := strings.TrimSpace(os.Getenv("LOTI_TELEMETRY_CONFIG_FILE")); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			log.Fatal("cannot read Loti telemetry configuration")
		}
		var config telemetry.Config
		if json.Unmarshal(raw, &config) != nil {
			log.Fatal("invalid Loti telemetry configuration")
		}
		handler, err := telemetry.New(config, nil, "")
		if err != nil {
			log.Fatal(err)
		}
		http.Handle("/api/ios/telemetry", handler)
	}

	pagesPreview := strings.TrimSpace(os.Getenv("ALERTECONSO_PUBLIC_PAGES_PREVIEW")) == "1"
	pagesEnabled, err := publicpages.Register(http.DefaultServeMux, pagesPreview)
	if err != nil {
		log.Fatal(err)
	}
	if pagesEnabled {
		indexHTML = publicpages.AddFooterLinks(indexHTML)
	}
	dbURL, err := readSecretBackedEnv("DATABASE_URL")
	if err != nil {
		log.Fatal(err)
	}
	internal.InitDB(dbURL)

	// ✅ Defer DB close
	defer func() {
		if internal.DB != nil {
			internal.DB.Close()
			fmt.Println("🔌 PostgreSQL connection closed")
		}
	}()
	// Start background cron job every 5 min
	go startRecallUpdater()

	// Pick listen port from env (default 8080)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	pwa.Register(http.DefaultServeMux)
	http.HandleFunc("/recalls/categories", internal.CategoriesHandler)
	http.HandleFunc("/recalls/risks", internal.RisksHandler)
	http.HandleFunc("/recalls/zones", internal.ZonesHandler)
	http.HandleFunc("/recalls/brands", internal.BrandsHandler)
	http.HandleFunc("/recalls/filters", internal.FiltersHandler)
	http.HandleFunc("/recalls/", internal.RecallDetailHandler)
	http.HandleFunc("/recalls", internal.RecallsHandler)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Add("Vary", "Accept")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if !internal.PrefersHTML(r) {
			internal.RootHandler(w, r)
			return
		}
		// If filters/search are submitted to '/', redirect to '/recalls' keeping the query string
		if r.URL.RawQuery != "" {
			http.Redirect(w, r, "/recalls?"+r.URL.RawQuery, http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(indexHTML)
	})
	// serve embedded logo (referenced as href="/logo.png" or "logo.png")
	http.HandleFunc("/logo.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(logoPNG)
	})
	http.HandleFunc("/loti-holding-product.png", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("Content-Type", "image/png")
		if r.Method == http.MethodGet {
			_, _ = w.Write(lotiHoldingProductPNG)
		}
	})
	servePNG := func(path string, asset []byte) {
		http.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				w.Header().Set("Allow", "GET, HEAD")
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			w.Header().Set("Content-Type", "image/png")
			if r.Method == http.MethodGet {
				_, _ = w.Write(asset)
			}
		})
	}
	servePNG("/loti-app-icon.png", lotiAppIconPNG)
	servePNG("/loti-scanning.png", lotiScanningPNG)
	http.HandleFunc("/openpanel.js", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		_, _ = w.Write(openpanelJS)
	})
	http.HandleFunc("/healthz", internal.HealthzHandler)
	http.HandleFunc("/readyz", internal.ReadyzHandler)
	fmt.Printf("Listening on http://0.0.0.0:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func readSecretBackedEnv(name string) (string, error) {
	if filePath := strings.TrimSpace(os.Getenv(name + "_FILE")); filePath != "" {
		value, err := os.ReadFile(filePath)
		if err != nil {
			return "", fmt.Errorf("❌ failed to read %s: %w", name+"_FILE", err)
		}

		trimmed := strings.TrimSpace(string(value))
		if trimmed == "" {
			return "", fmt.Errorf("❌ %s points to an empty file", name+"_FILE")
		}

		return trimmed, nil
	}

	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return "", fmt.Errorf("❌ %s or %s_FILE must be set", name, name)
	}

	return value, nil
}

func startRecallUpdater() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	// Run immediately once on startup
	upsertRecalls()

	for range ticker.C {
		upsertRecalls()
	}
}

func upsertRecalls() {
	fmt.Println("🔁 Fetching recalls from data.gouv.fr...")

	recalls, err := internal.FetchRecalls()
	if err != nil {
		log.Println("❌ Failed to fetch recalls:", err)
		return
	}

	count := 0
	for _, r := range recalls {
		if err := internal.UpsertRecall(r); err != nil {
			log.Printf("❌ Failed to upsert recall %d: %v\n", r.ID, err)
			continue
		}
		count++
	}

	fmt.Printf("✅ Upserted %d recalls at %s\n", count, time.Now().Format(time.RFC822))
}
