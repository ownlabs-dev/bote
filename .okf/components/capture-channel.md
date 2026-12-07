---
type: Go Package
title: "Capture channel (channels/capture)"
description: "Keeps messages in memory for tests and development; can be told to fail and waited on."
resource: https://github.com/ownlabs-dev/bote/tree/main/channels/capture
tags: [component, channel, testing]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: capture-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/channels/capture/capture.go
    title: "channels/capture/capture.go"
---

# What it does

`capture.New(name)` records every valid message (`Messages`, `Last`,
`Reset`). `Fail(errs...)` makes the next sends return those errors in
order; `Wait(ctx, n)` blocks until n messages are recorded, for code that
sends in the background like the [outbox](/components/outbox.md).[^capture-go]
It checks `Message.Validate` only, not the mail channel's rules.

[^capture-go]: channels/capture/capture.go
