---
type: Decision
title: "Outcomes are written with a version check"
description: "Claiming and recording an outcome both update the row only if its version is unchanged."
tags: [decision, outbox, concurrency]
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

# Decision

`claim` and `deliver` update with `Eq("version", …)` and increment it.[^outbox-go]
`TestLeaseExpires` lets a hung worker finish after another took over and
checks the outcome is not overwritten.[^outbox-test-go]

# Why

Plain conditional updates work on every ablage store (memory, SQLite,
Postgres) without row locks or `SELECT … FOR UPDATE`, which ablage does not
offer, and several processes can share one queue. See [lease](/concepts/lease.md).

[^outbox-go]: outbox/outbox.go
[^outbox-test-go]: outbox/outbox_test.go
