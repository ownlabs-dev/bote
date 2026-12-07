---
type: Decision
title: "Every sender says whether to try again"
description: "Senders mark errors that retrying cannot fix with bote.Permanent; the outbox relies on it."
tags: [decision, errors, retry]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: errors-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/errors.go
    title: "errors.go"
  - id: agents-md
    resource: https://github.com/ownlabs-dev/bote/blob/main/AGENTS.md
    title: "AGENTS.md"
---

# Decision

Permanent: invalid messages, 5xx replies, unknown channels. Temporary:
everything else, including 4xx, network errors and canceled contexts
(`IsPermanent` never reports a context error as permanent).[^errors-go]

# Why

Only the sender knows its protocol. Without the mark the outbox would
either retry a refused mailbox for a day or give up on a greylisted one.
See [permanent errors](/concepts/permanent-error.md).

[^errors-go]: errors.go
