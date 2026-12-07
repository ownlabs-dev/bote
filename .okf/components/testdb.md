---
type: Test Module
title: "internal/testdb"
description: "The stores the tests run on: memory, SQLite, SQLite with one connection, Postgres; the only package importing database drivers."
tags: [component, testing, storage]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: testdb-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/internal/testdb/testdb.go
    title: "internal/testdb/testdb.go"
---

# What it does

`testdb.All()` returns the backends; Postgres skips unless
`BOTE_TEST_POSTGRES` holds a DSN, and each Postgres test runs in its own
schema, dropped afterwards. SQLite uses the settings apps should use (WAL,
busy timeout, `_txlock=immediate`).[^testdb-go] It mirrors ablage's own
`internal/testdb`. It is the only non-example package allowed to import
drivers ([decision](/decisions/no-drivers.md)).

[^testdb-go]: internal/testdb/testdb.go
