CREATE MATERIALIZED VIEW IF NOT EXISTS mv_rollup_total TO rollup_hour AS
SELECT site_id, toStartOfHour(ts) AS bucket, 'total' AS dim, '' AS value,
       count() AS views, uniqCombined64State(visitor) AS visitors
FROM hits WHERE kind = 'pageview'
GROUP BY site_id, bucket, dim, value;

CREATE MATERIALIZED VIEW IF NOT EXISTS mv_rollup_path TO rollup_hour AS
SELECT site_id, toStartOfHour(ts) AS bucket, 'path' AS dim, path AS value,
       count() AS views, uniqCombined64State(visitor) AS visitors
FROM hits WHERE kind = 'pageview'
GROUP BY site_id, bucket, dim, value;

CREATE MATERIALIZED VIEW IF NOT EXISTS mv_rollup_referrer TO rollup_hour AS
SELECT site_id, toStartOfHour(ts) AS bucket, 'referrer' AS dim, referrer_host AS value,
       count() AS views, uniqCombined64State(visitor) AS visitors
FROM hits WHERE kind = 'pageview'
GROUP BY site_id, bucket, dim, value;

CREATE MATERIALIZED VIEW IF NOT EXISTS mv_rollup_country TO rollup_hour AS
SELECT site_id, toStartOfHour(ts) AS bucket, 'country' AS dim, country AS value,
       count() AS views, uniqCombined64State(visitor) AS visitors
FROM hits WHERE kind = 'pageview'
GROUP BY site_id, bucket, dim, value;

CREATE MATERIALIZED VIEW IF NOT EXISTS mv_rollup_region TO rollup_hour AS
SELECT site_id, toStartOfHour(ts) AS bucket, 'region' AS dim, region AS value,
       count() AS views, uniqCombined64State(visitor) AS visitors
FROM hits WHERE kind = 'pageview'
GROUP BY site_id, bucket, dim, value;

CREATE MATERIALIZED VIEW IF NOT EXISTS mv_rollup_city TO rollup_hour AS
SELECT site_id, toStartOfHour(ts) AS bucket, 'city' AS dim, city AS value,
       count() AS views, uniqCombined64State(visitor) AS visitors
FROM hits WHERE kind = 'pageview'
GROUP BY site_id, bucket, dim, value;

CREATE MATERIALIZED VIEW IF NOT EXISTS mv_rollup_asn TO rollup_hour AS
SELECT site_id, toStartOfHour(ts) AS bucket, 'asn' AS dim, toString(asn) AS value,
       count() AS views, uniqCombined64State(visitor) AS visitors
FROM hits WHERE kind = 'pageview'
GROUP BY site_id, bucket, dim, value;

CREATE MATERIALIZED VIEW IF NOT EXISTS mv_rollup_browser TO rollup_hour AS
SELECT site_id, toStartOfHour(ts) AS bucket, 'browser' AS dim, browser AS value,
       count() AS views, uniqCombined64State(visitor) AS visitors
FROM hits WHERE kind = 'pageview'
GROUP BY site_id, bucket, dim, value;

CREATE MATERIALIZED VIEW IF NOT EXISTS mv_rollup_os TO rollup_hour AS
SELECT site_id, toStartOfHour(ts) AS bucket, 'os' AS dim, os AS value,
       count() AS views, uniqCombined64State(visitor) AS visitors
FROM hits WHERE kind = 'pageview'
GROUP BY site_id, bucket, dim, value;

CREATE MATERIALIZED VIEW IF NOT EXISTS mv_rollup_device_type TO rollup_hour AS
SELECT site_id, toStartOfHour(ts) AS bucket, 'device_type' AS dim, device_type AS value,
       count() AS views, uniqCombined64State(visitor) AS visitors
FROM hits WHERE kind = 'pageview'
GROUP BY site_id, bucket, dim, value;

CREATE MATERIALIZED VIEW IF NOT EXISTS mv_rollup_utm_source TO rollup_hour AS
SELECT site_id, toStartOfHour(ts) AS bucket, 'utm_source' AS dim, utm_source AS value,
       count() AS views, uniqCombined64State(visitor) AS visitors
FROM hits WHERE kind = 'pageview'
GROUP BY site_id, bucket, dim, value;

CREATE MATERIALIZED VIEW IF NOT EXISTS mv_rollup_utm_medium TO rollup_hour AS
SELECT site_id, toStartOfHour(ts) AS bucket, 'utm_medium' AS dim, utm_medium AS value,
       count() AS views, uniqCombined64State(visitor) AS visitors
FROM hits WHERE kind = 'pageview'
GROUP BY site_id, bucket, dim, value;

CREATE MATERIALIZED VIEW IF NOT EXISTS mv_rollup_utm_campaign TO rollup_hour AS
SELECT site_id, toStartOfHour(ts) AS bucket, 'utm_campaign' AS dim, utm_campaign AS value,
       count() AS views, uniqCombined64State(visitor) AS visitors
FROM hits WHERE kind = 'pageview'
GROUP BY site_id, bucket, dim, value
