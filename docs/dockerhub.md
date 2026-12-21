# Docker Hub: short description and overview

## Short description (100 characters maximum)

```
Cookie-free, self-hosted web analytics: one Go binary + ClickHouse. No IP stored. Matomo alternative.
```

## Full description (paste into "Overview")

````markdown
# fastanalytics

Cookie-free, self-hosted web analytics. A lightweight alternative to Matomo and Google Analytics: no cookie, no consent banner, no IP address ever written to disk.

- **Website and live instance:** https://fastanalytics.xj1.fr
- **Source code, docs and issues:** https://github.com/xavfmp/fast-analytics
- **License:** AGPL-3.0

## Why

- No cookie and no browser storage; the visitor is a hash that changes every day.
- A collection script under 1 KB that honours Do Not Track and Global Privacy Control.
- Real-time dashboard with a world map, pages, sources (UTM), countries, regions, cities, browsers, devices, and a Robots tab that counts crawlers apart from your visitors.
- Several sites and accounts, password, two-factor or passkey sign-in, a documented API, read-only public links.
- Interface, API docs and e-mails in English and French.
- One Go binary with the UI embedded; ClickHouse stores the visits, SQLite the accounts.

## Quick start

Create a folder with these two files.

`docker-compose.yml`

```yaml
services:
  app:
    image: xjulie92400/fastanalytics:latest   # or pin a version, e.g. :0.7.0
    restart: unless-stopped
    depends_on:
      clickhouse:
        condition: service_healthy
    environment:
      FA_LISTEN: ":8080"
      FA_BASE_URL: ${FA_BASE_URL:-http://localhost:8080}
      FA_DATA_DIR: /data
      FA_CLICKHOUSE_DSN: clickhouse://fa:${FA_CH_PASSWORD}@clickhouse:9000/fastanalytics
      FA_TRUSTED_PROXIES: ${FA_TRUSTED_PROXIES:-}
      FA_REGISTRATION: ${FA_REGISTRATION:-invite}
      FA_LANDING: ${FA_LANDING:-true}
      FA_RETENTION_MONTHS: ${FA_RETENTION_MONTHS:-12}
      FA_GEO_AUTO_UPDATE: ${FA_GEO_AUTO_UPDATE:-true}
      FA_SMTP_HOST: ${FA_SMTP_HOST:-}
      FA_SMTP_PORT: ${FA_SMTP_PORT:-587}
      FA_SMTP_USER: ${FA_SMTP_USER:-}
      FA_SMTP_PASSWORD: ${FA_SMTP_PASSWORD:-}
      FA_SMTP_FROM: ${FA_SMTP_FROM:-}
    ports:
      - "${FA_PUBLISH:-127.0.0.1:8080}:8080"
    volumes:
      - fa-data:/data

  clickhouse:
    image: clickhouse/clickhouse-server:25.3
    restart: unless-stopped
    environment:
      CLICKHOUSE_DB: fastanalytics
      CLICKHOUSE_USER: fa
      CLICKHOUSE_PASSWORD: ${FA_CH_PASSWORD}
      CLICKHOUSE_DEFAULT_ACCESS_MANAGEMENT: "1"
    configs:
      - source: ch-logs
        target: /etc/clickhouse-server/config.d/logs.xml
    volumes:
      - ch-data:/var/lib/clickhouse
    ulimits:
      nofile: { soft: 262144, hard: 262144 }
    healthcheck:
      test: ["CMD", "wget", "-q", "--spider", "http://127.0.0.1:8123/ping"]
      interval: 5s
      timeout: 3s
      retries: 20

volumes:
  fa-data:
  ch-data:

# Keeps ClickHouse from filling the disk with its own internal logs
configs:
  ch-logs:
    content: |
      <clickhouse>
          <text_log remove="1"/>
          <trace_log remove="1"/>
          <processors_profile_log remove="1"/>
          <metric_log remove="1"/>
          <asynchronous_metric_log remove="1"/>
          <part_log remove="1"/>
          <query_views_log remove="1"/>
          <query_thread_log remove="1"/>
          <query_metric_log remove="1"/>
          <latency_log remove="1"/>
          <error_log remove="1"/>
          <opentelemetry_span_log remove="1"/>
          <zookeeper_log remove="1"/>
          <session_log remove="1"/>
          <transactions_info_log remove="1"/>
          <blob_storage_log remove="1"/>
          <backup_log remove="1"/>
          <crash_log remove="1"/>
          <asynchronous_insert_log remove="1"/>
          <s3queue_log remove="1"/>
          <query_log>
              <database>system</database>
              <table>query_log</table>
              <ttl>event_date + INTERVAL 3 DAY DELETE</ttl>
              <flush_interval_milliseconds>7500</flush_interval_milliseconds>
          </query_log>
      </clickhouse>
```

`.env`

```env
# Required: password of the ClickHouse database (use a long random value)
FA_CH_PASSWORD=change-me-to-a-long-random-password

# Public URL of your instance (used in e-mailed links and in the tracking snippet)
FA_BASE_URL=https://stats.example.org

# Address published on the host. Keep it on localhost behind a reverse proxy
FA_PUBLISH=127.0.0.1:8080

# IP/CIDR of your reverse proxy, so X-Forwarded-For is trusted
FA_TRUSTED_PROXIES=127.0.0.1

# invite (default), open or closed
FA_REGISTRATION=invite

# false: "/" opens the sign-in page instead of the landing page
FA_LANDING=true

# Months of raw visits kept (hourly totals are kept)
FA_RETENTION_MONTHS=12

# Optional: e-mail for password reset and invitations
#FA_SMTP_HOST=smtp.example.org
#FA_SMTP_PORT=587
#FA_SMTP_USER=
#FA_SMTP_PASSWORD=
#FA_SMTP_FROM=fastanalytics <stats@example.org>
```

Then:

```bash
docker compose up -d
```

Open `http://localhost:8080/#/setup` (or your `FA_BASE_URL`) to create the first account, add a site, and paste the snippet in the `<head>` of your pages:

```html
<script defer data-domain="example.com" src="https://stats.example.org/a.js"></script>
```

Put an HTTPS reverse proxy (Caddy, nginx, Traefik) in front of the app for a real deployment.

## Configuration

All settings are environment variables. The most useful ones:

| Variable | Default | Role |
|---|---|---|
| `FA_CLICKHOUSE_DSN` | required | `clickhouse://user:password@host:9000/database` |
| `FA_BASE_URL` | `http://localhost:8080` | Public URL |
| `FA_TRUSTED_PROXIES` | empty | Proxies whose `X-Forwarded-For` is trusted |
| `FA_REGISTRATION` | `invite` | `invite`, `open` or `closed` |
| `FA_LANDING` | `true` | `false` to open the sign-in page at `/` |
| `FA_MAX_SITES` | `0` | Sites per account (0 = unlimited) |
| `FA_RETENTION_MONTHS` | `12` | Retention of raw visits |
| `FA_LEGAL_NAME` | empty | Enables a legal notice page (`FA_LEGAL_EMAIL`, `FA_LEGAL_HOST`, …) |

The full list is in the [README](https://github.com/xavfmp/fast-analytics#configuration).

## Tags

- `latest`: the newest release
- `x.y.z`: one tag per release (recommended for production)

Back up the `fa-data` volume (SQLite: accounts and sites) and the `ch-data` volume (visits). See [docs/operations.md](https://github.com/xavfmp/fast-analytics/blob/main/docs/operations.md).

## Support

Questions and bugs: https://github.com/xavfmp/fast-analytics/issues
````
