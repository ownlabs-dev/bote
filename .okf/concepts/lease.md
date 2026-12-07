---
type: Domain Concept
title: "Lease"
description: "How the outbox reserves a message for one worker: next_attempt moves Lease ahead, guarded by the row version."
tags: [concept, outbox, concurrency]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: outbox-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/outbox/outbox.go
    title: "outbox/outbox.go"
---

# Definition

A claim is one `Store.Update` with `attempts + 1`, `next_attempt = now +
Lease`, `version + 1`, on the condition `id`, `version` as read, `state =
pending`. Exactly one worker updates the row; the others see 0 rows and
skip it. If the worker dies, the message is due again after the lease.[^outbox-go]
`Lease` must be longer than `SendTimeout`, so a live worker always records
its outcome before anyone else may take over.

[^outbox-go]: outbox/outbox.go
