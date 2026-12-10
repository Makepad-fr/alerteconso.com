// Package telemetry relays a bounded, fixed vocabulary of voluntary iOS analytics.
// Provider credentials remain server-side; this is not an authoritative audit log.
package telemetry

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

type Config struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}
type Event struct {
	Name         string `json:"name"`
	Installation string `json:"installation"`
	Screen       string `json:"screen,omitempty"`
	Outcome      string `json:"outcome,omitempty"`
	Count        int    `json:"count,omitempty"`
	DurationMS   int    `json:"duration_ms,omitempty"`
	Version      string `json:"app_version"`
	Build        string `json:"app_build"`
	OS           string `json:"os_version"`
	Device       string `json:"device"`
	Environment  string `json:"environment"`
}

var uuid = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
var version = regexp.MustCompile(`^[0-9]{1,4}(\.[0-9]{1,4}){0,3}$`)
var build = regexp.MustCompile(`^[0-9]{1,12}$`)

func in(s string, values ...string) bool {
	for _, v := range values {
		if s == v {
			return true
		}
	}
	return false
}
func (e Event) valid() bool {
	return in(e.Name, "screen_view", "app_opened", "app_backgrounded", "verification_started", "verification_completed", "verification_unavailable", "scan_started", "search_submitted", "filter_changed", "recalls_loaded", "favorite_added", "favorite_removed", "notifications_changed", "outbound_opened") &&
		uuid.MatchString(e.Installation) && version.MatchString(e.Version) && build.MatchString(e.Build) && version.MatchString(e.OS) && in(e.Device, "iPhone", "iPad") && in(e.Environment, "production", "verification") &&
		in(e.Screen, "", "check", "explore", "favorites", "detail", "help", "settings") && (e.Name != "screen_view" || e.Screen != "") &&
		in(e.Outcome, "", "recalled", "no_match", "needs_lot", "unavailable", "success", "cancelled", "denied", "enabled", "disabled", "category", "risk", "location", "market", "official", "product_source", "support", "privacy") &&
		e.Count >= 0 && e.Count <= 10000 && e.DurationMS >= 0 && e.DurationMS <= 120000
}
func (e Event) properties() map[string]any {
	p := map[string]any{"platform": "ios", "__deviceId": strings.ToLower(e.Installation), "__ip": "127.0.0.1", "integration_version": 1, "app_version": e.Version, "app_build": e.Build, "environment": e.Environment, "__os": "iOS", "__osVersion": e.OS, "__browser": "Loti", "__brand": "Apple", "__model": e.Device, "__device": "mobile"}
	if e.Device == "iPad" {
		p["__device"] = "tablet"
	}
	if e.Screen != "" {
		p["screen"] = e.Screen
		p["__path"] = "https://ios.alerteconso.com/" + e.Screen
	}
	if e.Outcome != "" {
		p["outcome"] = e.Outcome
	}
	p["count"] = e.Count
	p["duration_ms"] = e.DurationMS
	return p
}

type quota struct {
	mu            sync.Mutex
	minute        int64
	total         int
	installations map[string]int
}

func (q *quota) admit(id string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	minute := time.Now().Unix() / 60
	if q.minute != minute {
		q.minute = minute
		q.total = 0
		q.installations = map[string]int{}
	}
	if q.total >= 600 || (id != "" && q.installations[id] >= 120) {
		return false
	}
	if id != "" {
		q.installations[id]++
	} else {
		q.total++
	}
	return true
}
func New(config Config, client *http.Client, endpoint string) (http.Handler, error) {
	if config.ClientID == "" || config.ClientSecret == "" {
		return nil, fmt.Errorf("telemetry credentials must be complete")
	}
	if endpoint == "" {
		endpoint = "https://analytics.makepad.fr/api/track"
	}
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	q := &quota{}
	slots := make(chan struct{}, 8)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != "POST" {
			w.Header().Set("Allow", "POST")
			http.Error(w, "Method not allowed", 405)
			return
		}
		if !q.admit("") {
			http.Error(w, "Rate limited", 429)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "Busy", 503)
			return
		}
		if strings.Split(r.Header.Get("Content-Type"), ";")[0] != "application/json" {
			http.Error(w, "JSON required", 415)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 2048)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var e Event
		if err := decoder.Decode(&e); err != nil || !e.valid() {
			http.Error(w, "Invalid event", 400)
			return
		}
		var extra any
		if decoder.Decode(&extra) != io.EOF {
			http.Error(w, "Invalid event", 400)
			return
		}
		e.Installation = strings.ToLower(e.Installation)
		if !q.admit(e.Installation) {
			http.Error(w, "Rate limited", 429)
			return
		}
		body, _ := json.Marshal(map[string]any{"type": "track", "payload": map[string]any{"name": e.Name, "profileId": e.Installation, "properties": e.properties()}})
		req, err := http.NewRequestWithContext(r.Context(), "POST", endpoint, bytes.NewReader(body))
		if err != nil {
			http.Error(w, "Unavailable", 503)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("openpanel-client-id", config.ClientID)
		req.Header.Set("openpanel-client-secret", config.ClientSecret)
		req.Header.Set("openpanel-sdk-name", "loti-ios-relay")
		req.Header.Set("openpanel-sdk-version", "1")
		req.Header.Set("User-Agent", "Loti/"+e.Version+" ("+e.Device+"; CPU "+e.Device+" OS "+strings.ReplaceAll(e.OS, ".", "_")+" like Mac OS X)")
		response, err := client.Do(req)
		if err != nil {
			http.Error(w, "Unavailable", 502)
			return
		}
		defer response.Body.Close()
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			http.Error(w, "Unavailable", 502)
			return
		}
		w.WriteHeader(204)
	}), nil
}
