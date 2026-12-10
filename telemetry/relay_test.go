package telemetry

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const validJSON = `{"name":"screen_view","installation":"12345678-1234-4234-8234-123456789abc","screen":"explore","app_version":"1.0.1","app_build":"5","os_version":"27.2","device":"iPad","environment":"verification"}`

func TestRelayForwardsOnlyValidatedFields(t *testing.T) {
	var got map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" || r.Header.Get("X-Forwarded-For") != "" {
			t.Error("forwarded private headers")
		}
		if r.Header.Get("openpanel-client-secret") != "private" {
			t.Error("missing server credential")
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		w.WriteHeader(200)
	}))
	defer server.Close()
	h, err := New(Config{"write-id", "private"}, server.Client(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/api/ios/telemetry", strings.NewReader(validJSON))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Cookie", "secret=yes")
	r.Header.Set("X-Forwarded-For", "17.1.2.3")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 204 {
		t.Fatal(w.Code)
	}
	props := got["payload"].(map[string]any)["properties"].(map[string]any)
	if props["__ip"] != "127.0.0.1" || props["__device"] != "tablet" || props["__path"] != "https://ios.alerteconso.com/explore" {
		t.Fatal(props)
	}
	if props["__deviceId"] != "12345678-1234-4234-8234-123456789abc" {
		t.Fatal("anonymous identity missing")
	}
}
func TestRejectsPrivateOrUnboundedInput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("invalid data reached provider") }))
	defer server.Close()
	cases := []string{strings.Replace(validJSON, "\"explore\"", "\"secret query\"", 1), strings.Replace(validJSON, "\"screen_view\"", "\"barcode_123456\"", 1), strings.TrimSuffix(validJSON, "}") + `,"barcode":"1234567890123"}`, validJSON + `{}`, strings.Replace(validJSON, "\"iPad\"", "\"Kaan's iPad\"", 1), strings.TrimSuffix(validJSON, "}") + `,"duration_ms":-1}`, strings.TrimSuffix(validJSON, "}") + `,"count":10001}`, strings.Repeat("x", 4096)}
	for i, body := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			h, _ := New(Config{"id", "secret"}, server.Client(), server.URL)
			r := httptest.NewRequest("POST", "/", strings.NewReader(body))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 400 {
				t.Fatal(w.Code)
			}
		})
	}
}
func TestProviderFailureAndPerIdentityLimit(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(503) }))
	defer server.Close()
	h, _ := New(Config{"id", "secret"}, server.Client(), server.URL)
	for i := 0; i < 121; i++ {
		r := httptest.NewRequest("POST", "/", strings.NewReader(validJSON))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		want := 502
		if i == 120 {
			want = 429
		}
		if w.Code != want {
			t.Fatalf("request %d got %d", i, w.Code)
		}
	}
	if calls != 120 {
		t.Fatal(calls)
	}
}
func TestConfigurationAndMethods(t *testing.T) {
	if _, err := New(Config{}, nil, ""); err == nil {
		t.Fatal("missing credentials accepted")
	}
	h, _ := New(Config{"id", "secret"}, nil, "")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
	r := httptest.NewRequest("POST", "/", strings.NewReader(validJSON))
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 415 {
		t.Fatal(w.Code)
	}
}
