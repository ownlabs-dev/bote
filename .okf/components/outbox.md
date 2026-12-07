---
type: Go Package
title: "Outbox (outbox)"
description: "A queue of messages in the table bote_outbox on an ablage store, sent in the background with retries, leases and optional sealing."
resource: https://github.com/ownlabs-dev/bote/tree/main/outbox
tags: [component, outbox, storage]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: outbox-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/outbox/outbox.go
    title: "outbox/outbox.go"
  - id: outbox-test-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/outbox/outbox_test.go
    title: "outbox/outbox_test.go"
---

# Shape

One ablage repository on table `bote_outbox` (constant `outbox.Table`),
index on `(state, next_attempt)`. Columns: `id`, `channel`, `state`
(`pending`, `sent`, `failed`), `payload`, `sealed`, `attempts`,
`next_attempt`, `last_error`, `sent_at`, `version`, `created_at`,
`updated_at`.[^outbox-go] The table [only grows](/decisions/outbox-table-only-grows.md).

# API

| | |
|---|---|
| `Send`, `Enqueue`, `EnqueueTx`, `Notify` | store a message (validated first with the sender's `Validate`); `EnqueueTx` inside the app's transaction |
| `Run`, `Process` | the worker loop, or one batch for apps with their own scheduler |
| `Get`, `Message`, `List` | entries without contents; the stored message (opened if sealed) |
| `Retry`, `Cancel`, `Cleanup` | failed → pending; remove pending; delete old sent/failed rows |

# How an attempt runs

See [lease](/concepts/lease.md) and [at-least-once delivery](/concepts/at-least-once.md):
claim with a version check, send with `SendTimeout`, record the outcome
with a version check ([decision](/decisions/version-checked-outcomes.md)).
A canceled run does not count the attempt. With `Config.Box`, payloads are
sealed ([decision](/decisions/sealed-outbox.md)).

# Defaults

`MaxAttempts` 10, `Backoff` 30 s doubled up to 6 h with ±20 % jitter,
`SendTimeout` 1 min, `Lease` 5 min (must exceed `SendTimeout`),
`BatchSize` 20, `PollInterval` 5 s, `KeepSent` 7 days, `KeepFailed` 30 days;
`Run` calls `Cleanup` every 10 minutes.[^outbox-go]

Tests run on every store of [testdb](/components/testdb.md), including
concurrent workers and expired leases.[^outbox-test-go]

[^outbox-go]: outbox/outbox.go
[^outbox-test-go]: outbox/outbox_test.go
