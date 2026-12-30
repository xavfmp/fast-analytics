<!-- translated-from: docs/operations.md b416a58c66502271918f59c4c2a4880275cc275f -->
# Operations

[Français](operations.md) · **English**

## Backups

Two stores, two backups.

**SQLite** (accounts, sites, sessions): a consistent hot copy with the `sqlite3` tool:

```bash
docker compose exec app sh -c 'wget -qO- http://127.0.0.1:8080/healthz >/dev/null'   # the app is running
docker run --rm -v fastanalytics_fa-data:/data -v "$PWD":/out alpine \
  sh -c 'apk add -q sqlite && sqlite3 /data/meta.db ".backup /out/meta-backup.db"'
```

**ClickHouse** (hits): the `BACKUP` command to a disk declared in the server configuration, or a cold copy of the `ch-data` volume:

```bash
docker compose stop app clickhouse
docker run --rm -v fastanalytics_ch-data:/v -v "$PWD":/out alpine tar czf /out/ch-data.tgz -C /v .
docker compose start clickhouse app
```

To restore, do the reverse (empty volume, `tar xzf`, restart). The hourly rollups (`rollup_hour`) are in the same database: they are backed up with the rest.

## Geographic databases

With `FA_GEO_AUTO_UPDATE=true` the application downloads the DB-IP Lite databases (city, ASN) to `FA_DATA_DIR` and refreshes them every month. Without outbound access: place `dbip-city-lite-YYYY-MM.mmdb` and `dbip-asn-lite-YYYY-MM.mmdb` yourself in the `geo/` folder of the `fa-data` volume (the most recent one is used), set `FA_GEO_AUTO_UPDATE=false` and restart. Without a database, the application still works: the geographic fields simply stay empty.

## Lost password / first administrator

```bash
echo -n 'new password' | docker compose exec -T app fastanalytics reset-password admin@example.org
echo -n 'password' | docker compose exec -T app fastanalytics create-admin admin@example.org
```

The password is read from standard input (10 to 256 characters). An administrator can also reset another account's password from the Administration screen.

![Administration page: invitation link, list of accounts and account creation](screenshots/administration.en.webp)

## Behind a reverse proxy

Without configuration, the IP address used is that of the TCP connection and `X-Forwarded-For` is ignored (it can be forged). Behind a proxy, list its addresses:

```
FA_TRUSTED_PROXIES=172.18.0.0/16,10.0.0.5
FA_BASE_URL=https://stats.example.org
```

The header is only read if the connection comes from a listed proxy; the first untrusted address is then taken, going up the chain from the right (X-Real-IP is the fallback). Pass on `Host` and `X-Forwarded-For`; terminate TLS at the proxy. The IP address is only used to compute the visitor hash and the geolocation, then it is forgotten.

## Landing page

A visitor without a session cookie who opens `/` sees an indexable landing page; with a session cookie, they go straight to the application (which also lives at `/app`). `/robots.txt` and `/sitemap.xml` are generated from `FA_BASE_URL`. Old `/#/…` links (invitations included) are redirected to `/app#/…` by the page.

To offer a free hosted service, set `FA_REGISTRATION=open` and `FA_MAX_SITES=5`: the page then shows “Create an account” and that it is free for up to 5 sites. With `invite` or `closed`, the hosted service is not mentioned.

## Open registration: email confirmation

With `FA_REGISTRATION=open` and SMTP configured, a registration only becomes active after a click on a link sent to the address (valid for 24 h, single use): the account does not exist before that. An address that is already registered just receives a notice, and the response is identical, so as not to reveal who has an account. Common disposable addresses (yopmail, mailinator, guerrillamail, 10minutemail…) are refused, subdomains included: the list is built in (`internal/auth/disposable.go`) and cannot cover everything. Without SMTP, open registration creates the account immediately (disposable addresses are still refused). Registrations by invitation do not require confirmation.

## ClickHouse internal logs

By default ClickHouse writes very large logs to its own `system.*` tables (`text_log`, `trace_log`, `metric_log`…): several hundred MB in a few hours, far more than the analytics data. `clickhouse/logs.xml`, mounted by `docker-compose.yml`, turns them off and only keeps `system.query_log` for 3 days. On an existing installation, delete the tables that are no longer needed in one go after the restart:

```bash
for t in text_log trace_log processors_profile_log metric_log asynchronous_metric_log part_log \
         query_views_log query_thread_log query_metric_log latency_log error_log \
         opentelemetry_span_log session_log asynchronous_insert_log; do
  docker compose exec -T clickhouse sh -c "clickhouse-client --user \$CLICKHOUSE_USER --password \$CLICKHOUSE_PASSWORD -q 'DROP TABLE IF EXISTS system.$t SYNC'"
done
```

## Health

`GET /healthz` returns `{"status":"ok","dropped":0}`; `status` becomes `degraded` (HTTP code 503) if ClickHouse no longer responds; a failed insert is reported in `last_insert_error`; `dropped` counts the hits lost because the buffer was full. The collector never blocks the measured site: during an outage it drops and counts.

## Known limitations

- **Approximate unique visitors**: uniques are HyperLogLog estimates (`uniqCombined64`), with an error of around 1%. The visitor hash changes every day: one person coming on three different days counts as three visitors over a period of several days.
- **Time zones offset by 30 or 45 minutes** (India, Nepal…): rollups are hourly in UTC, so the days of such a site are approximated to the whole hour.
- **Loss on crash**: hits are inserted in batches (1 s or 5,000 rows); an abrupt stop loses at most the last second.
- **Device recognition**: the expressions come from a 2020 snapshot of Device Detector; recent devices may be classified as “unknown”. A browser that blocks the script is not counted.
- **No sessions or bounce rate** (a design choice, to remain cookieless).
- **Retention**: only raw hits expire after `FA_RETENTION_MONTHS`; hourly rollups stay. The value is applied at each startup (an `ALTER TABLE … MODIFY TTL` is run if it changes). Reducing the retention deletes older raw hits in the background.

## Public demo

A read-only demo is made of an ordinary site, a public link and fictitious hits.

1. In a dedicated account (not a real customer's), create a site, for example `demo.example.com`, and note its number (visible in the dashboard URL: `#/site/<number>`).
2. In the site's *Settings*, click “Create a public link”. This link, of the form `https://your-domain/#/public/<token>`, is the demo: it opens without an account.
3. Fill the site with data:

   ```bash
   script/demo-seed.sh <number>
   ```

   The script generates about 60 days of fictitious hits (pages, sources, countries, devices, events) computed from the current time. It **first erases all the data of the site given**: never run it on a real site.
4. The data goes stale (the “Live” view empties within minutes, the curve stops yesterday). Run the script again regularly, for example every hour with cron:

   ```cron
   7 * * * * cd /opt/fastanalytics && script/demo-seed.sh <number> >/dev/null 2>&1
   ```

To show a “See the demo” button on the landing page, put the public link in `.env`: `FA_DEMO_URL=https://your-domain/#/public/<token>`, then restart the application.

To measure visits to the landing page with the instance itself, create a site whose domain is that of the instance, then set `FA_SELF_SITE=your-domain` in `.env` and restart the application. The landing page then includes the tracking tag; without this variable, no tag is added.

The fictitious hits stay attached to that single site: they do not appear in any other account. To remove the demo, delete the site from its settings.
