---
type: Decision
title: "The outbox table only grows"
description: "Columns of bote_outbox are never renamed or dropped; stored payloads of older versions keep opening."
tags: [decision, storage, compatibility]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: agents-md
    resource: https://github.com/ownlabs-dev/bote/blob/main/AGENTS.md
    title: "AGENTS.md"
---

# Decision

Migrations only add (ablage's `Migrate` never drops). New `Message` fields
are additive; the seal name `"bote-outbox:" + id` is fixed.[^agents-md]

# Why

Messages may wait in the queue across an upgrade; an update must never make
them unreadable or lose them.

[^agents-md]: AGENTS.md
