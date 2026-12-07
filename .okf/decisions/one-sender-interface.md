---
type: Decision
title: "One Sender interface for channels, gateway and outbox"
description: "Everything that sends implements bote.Sender, so callers never depend on how a message goes out."
tags: [decision, interface, design]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: bote-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/bote.go
    title: "bote.go"
  - id: c-dfb3de0
    resource: https://github.com/ownlabs-dev/bote/commit/dfb3de0
    title: "feat: message gateway with mail channel, outbox and sealed credentials"
---

# Decision

Channel, Gateway and Outbox all implement `Send(ctx, Message) error` and
`Validate(Message) error`.[^bote-go]

# Why

App code (and sesam's `Config.SendEmail`) takes a `Sender`; tests pass a
capture channel, production the outbox in front of a gateway. Layers stack
without adapters, and a new channel works behind the outbox at once.

[^bote-go]: bote.go
