package publicpages

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func reviewedPublisher() Publisher {
	return Publisher{Reviewed: true, Name: "Test publisher", ContactEmail: "support@example.com",
		PostalAddress: "Test address", HostingAndRecipients: "Test hosts", Retention: "Test retention",
		LegalBases: "Test bases", InternationalTransfers: "Test transfers", WebsiteTracking: "Test tracking", UpdatedAt: "2026-09-11"}
}

func TestUnreviewedPagesAreNotPublished(t *testing.T) {
	mux := http.NewServeMux()
	enabled, err := register(mux, Publisher{}, false)
	if err != nil || enabled {
		t.Fatalf("unreviewed pages enabled: %v %v", enabled, err)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest("GET", "/confidentialite", nil))
	if response.Code != 404 {
		t.Fatalf("got %d", response.Code)
	}
}

func TestEmbeddedPublisherIsReadyForPublication(t *testing.T) {
	mux := http.NewServeMux()
	enabled, err := Register(mux, false)
	if err != nil {
		t.Fatal(err)
	}
	if !enabled {
		t.Fatal("reviewed publisher did not enable public pages")
	}
}

func TestIncompleteApprovalFailsClosed(t *testing.T) {
	if _, err := register(http.NewServeMux(), Publisher{Reviewed: true}, false); err == nil {
		t.Fatal("incomplete approval must fail")
	}
	p := reviewedPublisher()
	p.ContactEmail = "support@example.com?bcc=other@example.com"
	if err := p.validate(); err == nil {
		t.Fatal("unsafe email accepted")
	}
}

func TestApprovedPagesAndMethods(t *testing.T) {
	mux := http.NewServeMux()
	if _, err := register(mux, reviewedPublisher(), false); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/assistance", "/confidentialite"} {
		for _, method := range []string{"GET", "HEAD", "POST"} {
			r := httptest.NewRecorder()
			mux.ServeHTTP(r, httptest.NewRequest(method, path, nil))
			if method == "POST" {
				if r.Code != 405 {
					t.Fatal(r.Code)
				}
				continue
			}
			if r.Code != 200 {
				t.Fatal(r.Code)
			}
			if method == "HEAD" && r.Body.Len() != 0 {
				t.Fatal("HEAD response had body")
			}
			if strings.Contains(r.Body.String(), "Brouillon local") {
				t.Fatal("draft warning in approved response")
			}
			if method == "GET" && !strings.Contains(r.Body.String(), "support@example.com") {
				t.Fatal("missing contact")
			}
			if !strings.Contains(r.Header().Get("Content-Security-Policy"), "default-src 'none'") ||
				!strings.Contains(r.Header().Get("Content-Security-Policy"), "img-src 'self'") {
				t.Fatal("missing CSP")
			}
		}
	}
}

func TestDraftIsLabeledAndCannotExecutePublisherHTML(t *testing.T) {
	mux := http.NewServeMux()
	p := Publisher{Name: "<script>alert(1)</script>"}
	if _, err := register(mux, p, true); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRecorder()
	mux.ServeHTTP(r, httptest.NewRequest("GET", "/confidentialite", nil))
	if r.Header().Get("X-Robots-Tag") != "noindex, nofollow" {
		t.Fatal("draft must not be indexed")
	}
	if !strings.Contains(r.Body.String(), "Brouillon local") || !strings.Contains(r.Body.String(), "À compléter") {
		t.Fatal("missing draft notice")
	}
	if strings.Contains(r.Body.String(), "<script>") {
		t.Fatal("publisher HTML not escaped")
	}
}

func TestHomepageLinksPreserveOriginalContent(t *testing.T) {
	original := []byte("<main>Existing content</main><footer>Original footer</footer>")
	updated := string(AddFooterLinks(original))
	if !strings.Contains(updated, "<main>Existing content</main>") || !strings.Contains(updated, "Original footer") || !strings.Contains(updated, `href="/confidentialite"`) {
		t.Fatal(updated)
	}
}

func TestSupportExplainsNotificationDiagnosticLimits(t *testing.T) {
	mux := http.NewServeMux()
	if _, err := register(mux, reviewedPublisher(), false); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRecorder()
	mux.ServeHTTP(r, httptest.NewRequest("GET", "/assistance", nil))
	for _, text := range []string{
		"Envoyer une notification de test", "10 secondes", "mode Concentration",
		"pas l’actualisation en arrière-plan", "ne garantissent pas un suivi continu ou immédiat",
	} {
		if !strings.Contains(r.Body.String(), text) {
			t.Errorf("notification guidance missing %q", text)
		}
	}
}

func TestPWAIsEnabledOnlyOnCanonicalHost(t *testing.T) {
	mux := http.NewServeMux()
	if _, err := Register(mux, true); err != nil {
		t.Fatal(err)
	}
	for _, host := range []string{"alerteconso.com", "loti.makepad.fr"} {
		request := httptest.NewRequest("GET", "https://"+host+"/assistance", nil)
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		enabled := host == "alerteconso.com"
		if strings.Contains(response.Body.String(), "/pwa/register.js") != enabled {
			t.Fatalf("PWA markup on %s", host)
		}
		for _, directive := range []string{"script-src 'self'", "worker-src 'self'", "manifest-src 'self'", "connect-src 'self'"} {
			if strings.Contains(response.Header().Get("Content-Security-Policy"), directive) != enabled {
				t.Fatalf("%s on %s", directive, host)
			}
		}
	}
}
