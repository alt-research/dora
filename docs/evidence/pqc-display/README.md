# PQC display evidence and database scope correction

The original qualification receipt remains unchanged. Its retained-network
137-row count refers to unused `explorer.sqlite`, not the configured running
`explorer-v2.sqlite`. The active database has144 distinct transactions and144
rows, verified in a read-only Linux transaction and in a clean closed backup.
Both databases and their Pebble data remain in the complete backup inventories.

See the [full data audit](../../reviews/pq8288-devnet-data-audit/REPORT.zh-CN.md)
and [database correction](../../reviews/pq8288-devnet-data-audit/active-database-correction.json).
