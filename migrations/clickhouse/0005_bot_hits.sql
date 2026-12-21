CREATE TABLE IF NOT EXISTS bot_hits (
  site_id    UInt32,
  ts         DateTime('UTC'),
  bot        LowCardinality(String),
  category   LowCardinality(String),
  path       String,
  country    LowCardinality(String),
  asn        UInt32,
  as_org     LowCardinality(String),
  user_agent String
) ENGINE = MergeTree
PARTITION BY toYYYYMM(ts)
ORDER BY (site_id, ts)
TTL ts + INTERVAL {{retention_months}} MONTH
