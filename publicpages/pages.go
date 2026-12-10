// Package publicpages serves owner-approved support and privacy information.
// Unreviewed material is available only through the separate local preview tool.
package publicpages

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/mail"
	"strings"
	"time"
)

//go:embed publisher.json
var publisherJSON []byte

//go:embed page.html
var pageHTML string

type Publisher struct {
	Reviewed               bool   `json:"reviewed"`
	Name                   string `json:"publisher"`
	ContactEmail           string `json:"contact_email"`
	PostalAddress          string `json:"postal_address"`
	HostingAndRecipients   string `json:"hosting_and_recipients"`
	Retention              string `json:"retention"`
	LegalBases             string `json:"legal_bases"`
	InternationalTransfers string `json:"international_transfers"`
	WebsiteTracking        string `json:"website_tracking"`
	UpdatedAt              string `json:"updated_at"`
}

func (p Publisher) validate() error {
	for name, value := range map[string]string{
		"publisher": p.Name, "postal_address": p.PostalAddress,
		"hosting_and_recipients": p.HostingAndRecipients, "retention": p.Retention,
		"legal_bases": p.LegalBases, "international_transfers": p.InternationalTransfers,
		"website_tracking": p.WebsiteTracking,
	} {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("public pages: missing %s", name)
		}
	}
	address, err := mail.ParseAddress(p.ContactEmail)
	if err != nil || address.Address != p.ContactEmail || strings.ContainsAny(p.ContactEmail, "?&#%\r\n") {
		return fmt.Errorf("public pages: contact_email must be one plain email address")
	}
	if _, err := time.Parse("2006-01-02", p.UpdatedAt); err != nil {
		return fmt.Errorf("public pages: updated_at must be YYYY-MM-DD")
	}
	return nil
}

// Register leaves production routes absent until the publisher reviews the file.
// Preview mode always adds a prominent draft warning and noindex headers.
func Register(mux *http.ServeMux, preview bool) (bool, error) {
	var publisher Publisher
	if err := json.Unmarshal(publisherJSON, &publisher); err != nil {
		return false, err
	}
	return register(mux, publisher, preview)
}

func register(mux *http.ServeMux, publisher Publisher, preview bool) (bool, error) {
	if !preview {
		if !publisher.Reviewed {
			return false, nil
		}
		if err := publisher.validate(); err != nil {
			return false, err
		}
	}
	tmpl, err := template.New("page").Funcs(template.FuncMap{
		"confirmed": func(value string) string {
			if strings.TrimSpace(value) == "" {
				return "À compléter et confirmer par l’éditeur avant publication."
			}
			return value
		},
	}).Parse(pageHTML)
	if err != nil {
		return false, err
	}
	for _, path := range []string{"/assistance", "/confidentialite"} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				w.Header().Set("Allow", "GET, HEAD")
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
				return
			}
			var rendered bytes.Buffer
			data := struct {
				Publisher
				Privacy, Draft, PWA bool
			}{publisher, path == "/confidentialite", preview, r.Host == "alerteconso.com"}
			if err := tmpl.Execute(&rendered, data); err != nil {
				http.Error(w, "page unavailable", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Referrer-Policy", "no-referrer")
			policy := "default-src 'none'; img-src 'self'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
			if data.PWA {
				policy += "; script-src 'self'; worker-src 'self'; manifest-src 'self'; connect-src 'self'"
			}
			w.Header().Set("Content-Security-Policy", policy)
			if preview {
				w.Header().Set("X-Robots-Tag", "noindex, nofollow")
				w.Header().Set("Cache-Control", "no-store")
			}
			if r.Method == http.MethodGet {
				_, _ = w.Write(rendered.Bytes())
			}
		})
	}
	return true, nil
}

// AddFooterLinks alters only the existing footer, without re-templating the home page.
func AddFooterLinks(home []byte) []byte {
	return bytes.Replace(home, []byte("</footer>"), []byte(`<nav class="shell footer-nav footer-extra" aria-label="Assistance et confidentialité"><a href="/assistance">Assistance</a><a href="/confidentialite">Confidentialité</a></nav></footer>`), 1)
}
