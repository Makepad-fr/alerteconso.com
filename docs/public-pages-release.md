# Support and privacy pages

The routes are `/assistance` and `/confidentialite`. The production app registers them and adds homepage footer links only when `publicpages/publisher.json` is complete and `reviewed` is explicitly `true`. Approval with missing required fields fails startup; an unreviewed file leaves the existing website unchanged. This is a technical completeness gate, not a legal-compliance certification.

Preview locally without a database, analytics, or deployment:

```sh
go run ./cmd/preview-public-pages
```

Open http://127.0.0.1:8088/assistance and /confidentialite. The draft banner and `noindex` header cannot be removed by configuration in this preview command.

To preview the pages inside the complete local website instead, start the main server with `ALERTECONSO_PUBLIC_PAGES_PREVIEW=1`. This opt-in is intentionally absent from the production deployment configuration. Draft responses still carry the visible warning, `noindex` and `no-store` headers.

The owner confirmed the publisher and operational policy on 14 September 2026. The reviewed file records:

The publisher is **Makepad SARL**, RCS Bordeaux 853 735 918, 132 quai des Chartrons, 33000 Bordeaux, France. The public contact email is **hello@makepad.fr**.

- Hetzner in Finland hosts the website, API, database and the previously used self-hosted analytics endpoint.
- Google Workspace provides email and GoDaddy provides DNS; possible processing outside the EEA is disclosed.
- Technical logs are limited to 30 days and support correspondence to 12 months after the last exchange.
- Website OpenPanel loading was removed for launch, leaving no website analytics or analytics cookies in the application code.
- The policy explains the categories of support-report data and the sender address revealed by email.

Have the policy reviewed against actual operations and [CNIL transparency guidance](https://www.cnil.fr/fr/conformite-rgpd-information-des-personnes-et-transparence). Do not set `reviewed` merely to unblock a build. Update the policy when practices change.

Run `go test ./...` and inspect both pages on a narrow viewport and in dark mode. The existing **push-to-main workflow deploys production automatically**; no push or deployment was performed while preparing these changes. Use the repository's normal reviewed release process once details are approved.

After production deployment, verify both HTTPS pages return 200 with the reviewed text. Then add `ALERTECONSO_SUPPORT_URL`, `ALERTECONSO_PRIVACY_URL`, and `ALERTECONSO_SUPPORT_EMAIL` to the native app's `Config/AppInfo.plist`, using the published URLs and confirmed email. Do not wire unreviewed or 404 links into the App Store build.
