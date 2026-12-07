---
type: Domain Concept
title: "Sender and Channel"
description: "The one interface everything that sends implements; a Channel is a Sender with a name."
tags: [concept, interface]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: bote-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/bote.go
    title: "bote.go"
---

# Definition

    type Sender interface { Send(ctx context.Context, m Message) error }
    type Channel interface { Sender; Name() string }
    type Validator interface { Validate(m Message) error }

`Send` returns nil once the message is handed over: to the server for a
channel, to the database for the outbox.[^bote-go] Channels, the
`Gateway` and the `Outbox` all implement `Sender` (and `Validator`), so
they stack in any order the app needs ([decision](/decisions/one-sender-interface.md)).
Writing a channel: wiki page Writing-Channels.

[^bote-go]: bote.go
