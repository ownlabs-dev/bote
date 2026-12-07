---
type: Domain Concept
title: "Permanent errors"
description: "Errors marked with bote.Permanent mean retrying will not help; everything else is worth another try."
tags: [concept, errors, retry]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: errors-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/errors.go
    title: "errors.go"
---

# Definition

`bote.Permanent(err)` wraps an error; `bote.IsPermanent(err)` finds the
mark through wrapping. Errors from a canceled or expired context are never
permanent.[^errors-go]

# Who decides

Each sender, since only it knows its protocol: the mail channel marks 5xx
replies and invalid messages ([mail channel](/components/mail-channel.md));
`Message.Validate` and the gateway's unknown channel are permanent too. The
[outbox](/components/outbox.md) fails a message at once on a permanent error and
retries everything else up to `MaxAttempts`
([decision](/decisions/senders-classify-errors.md)).

[^errors-go]: errors.go
