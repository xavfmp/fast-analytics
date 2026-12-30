<!-- translated-from: README.md 5c15da5b4aaf7ec0f2093203a9422bb7ec30457d -->
# fastanalytics

**[Français](README.md)** · English

Self-hosted, cookieless web analytics: a single Go binary backed by ClickHouse. No cookies, no stored IP addresses. A lightweight alternative to Matomo.

[![AGPL-3.0 license](https://img.shields.io/badge/license-AGPL--3.0-blue)](LICENSE)
[![Docker image](https://img.shields.io/docker/v/xjulie92400/fastanalytics?label=docker&sort=semver)](https://hub.docker.com/r/xjulie92400/fastanalytics)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/dashboard-dark.jpg">
  <img alt="fastanalytics dashboard: visitors, page views, trend, pages, sources and countries" src="docs/screenshots/dashboard-light.jpg">
</picture>

Try it without installing anything: [live demo](https://fastanalytics.xj1.fr/#/public/brEYqN9aAmPZIaP55Swld9Vx8d5A31Nv) (real stats from a production site, read-only, no account needed). A hosted version, **free for up to 5 sites**, is available at [fastanalytics.xj1.fr](https://fastanalytics.xj1.fr).

- **No cookies, no browser storage.** IP addresses are never written to disk; the visitor is a hash that rotates every day.
- **Tracking script under 1 KB** (589 bytes), honoring Do Not Track and Global Privacy Control.
- **Multi-account**: each account manages its own sites; read-only public link per site; API tokens.
- **Modern UI** (Svelte, light/dark theme, mobile) embedded in a single Go binary, with a real-time Live tab.
- **English and French**: interface, API documentation, e-mails and landing page (`/` is English by default and French when the browser asks for it; `/en` and `/fr` force a language, with `hreflang` and a sitemap). The language follows the browser and can be changed from the header.
- **Local geolocation** (city, region, country, ISP) using DB-IP Lite, plus browser/OS/device and bot detection, with no third-party service.
- **Bots tab**: identified robots (Googlebot, Bingbot, GPTBot, ChatGPT-User, Meta AI, Censys, Shodan, SEO crawlers, social previews, tools…) are counted apart, by name and category, with no IP address, and kept out of the visitor statistics. Only robots that run the script or load the pixel are visible.
- Storage: **ClickHouse** for hits (hourly rollups through materialized views), **SQLite** for accounts and sites.

![Live tab: real-time visits, map, current pages and countries](docs/screenshots/live.gif)

![Heat map of visitors by city](docs/screenshots/map-dark.jpg)

There are no sessions and no bounce rate: those metrics require a persistent identifier.

## Why not Plausible, Umami or Matomo?

All three are good projects. fastanalytics targets a narrow niche: a minimal, fast tool with few moving parts.

| | fastanalytics | Plausible CE | Umami | Matomo |
|---|---|---|---|---|
| License | AGPL-3.0 | AGPL-3.0 | MIT | GPL-3.0 |
| Cookies | none | none | none | yes, unless configured |
| Tracking script | **589 bytes** | ~1 KB | ~2 KB | ~20 KB |
| Components to host | one Go binary + ClickHouse (embedded SQLite) | Elixir app + PostgreSQL + ClickHouse | Node app + PostgreSQL | PHP + MySQL/MariaDB |
| Sessions, bounce rate | no, by design | yes | yes | yes |
| Advanced features (funnels, goals, e-commerce…) | no | partly | partly | yes, very complete |

Figures for the other projects are approximate and may change: check their documentation. If you need funnels, goals or e-commerce tracking, Matomo or Plausible are a better fit. If you want a fast, cookieless dashboard that deploys as two containers, this is it.

## Getting started

Requirements: Docker with Compose, and Git.

```bash
git clone https://github.com/xavfmp/fast-analytics.git fastanalytics && cd fastanalytics
docker compose pull && docker compose up -d   # image published on Docker Hub
# or, to build from source:
docker compose up -d --build
```

The image is on Docker Hub: [`xjulie92400/fastanalytics`](https://hub.docker.com/r/xjulie92400/fastanalytics) (tags `latest` and `0.7.0`, one per release). Source code is on [GitHub](https://github.com/xavfmp/fast-analytics).

Open <http://localhost:8080/#/setup> to create the first (admin) account, add a site, then paste this in your page's `<head>`:

```html
<script defer data-domain="example.com" src="http://localhost:8080/a.js"></script>
```

![Creating the first account: administrator's email address and password](docs/screenshots/setup.en.webp)

![Site settings: domain, time zone, script to copy and read-only public link](docs/screenshots/site-settings.en.webp)

For a real deployment, put an HTTPS reverse proxy in front, set `FA_BASE_URL` and `FA_TRUSTED_PROXIES` (see [docs/operations.en.md](docs/operations.en.md)), and change `FA_CH_PASSWORD`.

## Configuration

| Variable | Default | Purpose |
|---|---|---|
| `FA_LISTEN` | `:8080` | Listen address |
| `FA_BASE_URL` | `http://localhost:8080` | Public URL (invitation links, snippet) |
| `FA_DATA_DIR` | `./data` (`/data` in the container) | SQLite and geo databases |
| `FA_CLICKHOUSE_DSN` | required | `clickhouse://user:pass@host:9000/db` |
| `FA_TRUSTED_PROXIES` | empty | CIDR/IPs of proxies whose `X-Forwarded-For` is trusted |
| `FA_REGISTRATION` | `invite` | `invite`, `open` or `closed` |
| `FA_MAX_SITES` | `0` | maximum sites per account (admins are unlimited); `0` = unlimited |
| `FA_LANDING` | `true` | `false` to skip the landing page: `/` opens the app (sign-in) directly and search engines are told not to index it |
| `FA_LEGAL_NAME` | empty | Publisher of the instance: enables the legal notice page (`/legal`, `/fr/legal`, `/en/legal`), linked from the landing page. Complete it with `FA_LEGAL_PUBLISHER` (publication director, default: the publisher), `FA_LEGAL_ADDRESS`, `FA_LEGAL_EMAIL`, `FA_LEGAL_HOST` (hosting provider) and `FA_LEGAL_INDIVIDUAL=true` (private person: states that the identity was given to the host) |
| `FA_DEMO_URL` | empty | Public demo link: shows a "See the demo" button on the landing page |
| `FA_SELF_SITE` | empty | Host name of a site of this instance (e.g. `stats.example.org`): adds the tracking tag to the landing page so it measures its own traffic |
| `FA_RETENTION_MONTHS` | `12` | Retention of raw hits (hourly rollups are kept) |
| `FA_GEO_AUTO_UPDATE` | `true` | Download/refresh the DB-IP Lite databases monthly |

Compose file variables: `FA_CH_PASSWORD`, `FA_PUBLISH` (default `127.0.0.1:8080`). The web interface is available in English and French.

## Development

```bash
docker compose up -d clickhouse            # local ClickHouse on 127.0.0.1:9000
export GOTOOLCHAIN=local
go vet ./... && go test ./...
FA_TEST_CLICKHOUSE_DSN='clickhouse://fa:fa-dev-password@127.0.0.1:9000/fastanalytics' go test -tags integration ./...
npm --prefix web ci && npm --prefix web test && npm --prefix web run build
go run ./cmd/fastanalytics serve           # UI embedded from web/dist
npm --prefix web run dev                   # or Vite with a proxy to :8080
```

See [CONTRIBUTING.md](CONTRIBUTING.md) to contribute.

## License

fastanalytics is released under the [GNU AGPL-3.0](LICENSE). If you offer a modified version as an online service, you must publish its source code.

## Attributions

Country outlines: [Natural Earth](https://www.naturalearthdata.com) (public domain) via [world-atlas](https://github.com/topojson/world-atlas) (ISC), simplified. IP Geolocation by [DB-IP](https://db-ip.com) (CC BY 4.0 license). Device detection: regular expressions from Matomo Device Detector (LGPL-3.0), see `internal/enrich/ua/NOTICE`.
