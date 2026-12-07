---
type: Decision
title: "Dependencies point inward"
description: "Channels and the outbox import the core; the core imports neither, and channels never import each other."
tags: [decision, architecture]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: agents-md
    resource: https://github.com/ownlabs-dev/bote/blob/main/AGENTS.md
    title: "AGENTS.md"
---

# Decision

The root package imports no bote subpackage. Shared needs of channels go
into the core.[^agents-md]

# Why

Same rule as sesam's plugins: apps import only what they use, and channels
can be added or removed without touching the rest.

[^agents-md]: AGENTS.md
