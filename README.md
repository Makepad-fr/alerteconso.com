# AlerteConso - Product Recalls
<p align="center"><img src="./logo.png" alt="AlerteConso" width="120" /></p>

![Go](https://img.shields.io/badge/Go-1.24-blue) ![PostgreSQL](https://img.shields.io/badge/PostgreSQL-17-%23336791) ![Docker Compose](https://img.shields.io/badge/Docker-Compose-2496ED) ![License](https://img.shields.io/badge/License-MIT-green)


**AlerteConso** is a fast, responsive interface to explore French **product recalls** (official **RappelConso/DGCCRF** data).  
Filters by **category, risk, zone, brand**, **date range**, and links to **official pages/PDFs**.

- Endpoints: `/` (HTML or JSON by `Accept`), `/recalls` (HTML or JSON by `Accept`), `/recalls/{id}` (JSON), `/healthz`, `/readyz`
- Quickstart: `docker compose up -d --build` → open `http://localhost:9092`

## API

See [docs/api.md](docs/api.md) for the REST API contract, HATEOAS links, query parameters, and examples.

## Database Migrations

Existing databases created before this API contract should apply SQL migrations from [migrations/](migrations/) before deploying the application.

*Not affiliated with DGCCRF.*

## Progressive web app

The home, recall, and public support pages expose `/manifest.webmanifest`. On HTTPS
(or localhost), `/sw.js` provides an offline notice; recall data and API responses
are never cached. Installed apps open `/recalls` in standalone mode.

Mobile browser visits show a dismissible French installation banner on every page
load, reload, or back/forward restoration. Dismissal is not saved. Standalone app
launches and desktop visits do not show it. Browsers exposing `beforeinstallprompt`
can open their native install dialog after the user taps **Installer**. Other
browsers show menu instructions, including Share → Add to Home Screen on iOS.
Browsers control native prompt eligibility and frequency; the website cannot force
that dialog on every visit or reliably detect an installation from another browser.

Validate with `go test ./...`, `go vet ./...`, and `go build ./main.go`. Database
integration tests require `TEST_DATABASE_URL`. For browser acceptance, check mobile
Android and iPhone instructions, dismissal followed by reload, desktop and standalone
suppression, and an offline navigation after the service worker becomes active.
