// Package migrations embeds the ClickHouse DDL files.
package migrations

import "embed"

//go:embed clickhouse/*.sql
var ClickHouse embed.FS
