CREATE TABLE IF NOT EXISTS rollup_hour (
  site_id  UInt32,
  bucket   DateTime('UTC'),
  dim      LowCardinality(String),
  value    String,
  views    SimpleAggregateFunction(sum, UInt64),
  visitors AggregateFunction(uniqCombined64, UInt64)
) ENGINE = AggregatingMergeTree
ORDER BY (site_id, dim, bucket, value)
