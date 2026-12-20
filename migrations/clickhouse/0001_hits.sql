CREATE TABLE IF NOT EXISTS hits (
  site_id        UInt32,
  ts             DateTime('UTC'),
  visitor        UInt64,
  kind           LowCardinality(String),
  path           String,
  referrer_host  LowCardinality(String),
  referrer_path  String,
  utm_source     LowCardinality(String),
  utm_medium     LowCardinality(String),
  utm_campaign   String,
  country        LowCardinality(String),
  region         LowCardinality(String),
  city           LowCardinality(String),
  asn            UInt32,
  as_org         LowCardinality(String),
  browser        LowCardinality(String),
  browser_ver    LowCardinality(String),
  os             LowCardinality(String),
  os_ver         LowCardinality(String),
  device_type    LowCardinality(String),
  screen_class   LowCardinality(String),
  event_name     LowCardinality(String),
  props          String
) ENGINE = MergeTree
PARTITION BY toYYYYMM(ts)
ORDER BY (site_id, ts)
TTL ts + INTERVAL {{retention_months}} MONTH
