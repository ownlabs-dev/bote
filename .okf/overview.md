---
type: Project
title: "bote"
description: "Message gateway for Go apps: one Sender interface for channels, a gateway and an outbox in the app's database, with sealed credentials."
resource: https://github.com/ownlabs-dev/bote
tags: [overview, messaging, go]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-07T12:00:00Z }
stale_after: 2027-03-01
sources:
  - id: readme-md
    resource: https://github.com/ownlabs-dev/bote/blob/main/README.md
    title: "README"
  - id: agents-md
    resource: https://github.com/ownlabs-dev/bote/blob/main/AGENTS.md
    title: "AGENTS.md"
  - id: c-dfb3de0
    resource: https://github.com/ownlabs-dev/bote/commit/dfb3de0
    title: "feat: message gateway with mail channel, outbox and sealed credentials"
  - id: release-v0-1-0
    resource: https://github.com/ownlabs-dev/bote/releases/tag/v0.1.0
    title: "Release v0.1.0"
---

# Overview

bote sends messages from a Go app through interchangeable channels. Its own
value lies in three places: one small interface, `bote.Sender`, implemented
by channels, the gateway and the outbox; the outbox, a retrying queue in the
app's database through [ablage](https://github.com/ownlabs-dev/ablage); and
credentials as `bote.Secret`, optionally sealed with
[panzerschrank](https://github.com/ownlabs-dev/panzerschrank).[^readme-md]
The SMTP conversation is borrowed from go-mail; bote never speaks SMTP
itself.[^agents-md]

It is a sibling of [sesam](https://github.com/ownlabs-dev/sesam), whose
`Config.SendEmail` is a natural place for the outbox, and of
[depot](https://github.com/ownlabs-dev/depot); the repository is laid out
like both.

# Facts

| | |
|---|---|
| Module | `github.com/ownlabs-dev/bote` (Go 1.26) |
| License | Apache-2.0 |
| Status | early, API may change; first version merged in PR #1 |
| Latest release | v0.1.0 (tag on merge commit `f9a300b`)[^release-v0-1-0] |
| Channels | `mail` (SMTP via go-mail), `capture` (memory, tests) |
| Stores for the outbox | SQLite, Postgres, memory (via ablage) |

# Map of the bundle

- Parts of the code: [components](/components/), starting with the [core](/components/core.md).
- Vocabulary: [concepts](/concepts/), e.g. [Sender](/concepts/sender.md), [permanent errors](/concepts/permanent-error.md).
- Why things are the way they are: [decisions](/decisions/).
- How work is done: [processes](/processes/).
- What comes next: [initiatives](/initiatives/).

# Quick start

    ch, _ := mail.New(mail.Config{Host: "smtp.example.com", Username: "app@example.com",
        Password: bote.Sealed(box, sealedPw, "smtp-password"), From: "Example <app@example.com>"})
    gw, _ := bote.New(bote.Config{Channels: []bote.Channel{ch}})
    ob, _ := outbox.New(outbox.Config{Store: store, Sender: gw})
    _ = store.Migrate(ctx)
    go ob.Run(ctx)
    _ = ob.Send(ctx, bote.Message{To: []string{"ada@example.com"}, Subject: "Hi", Text: "…"})

[^readme-md]: README
[^agents-md]: AGENTS.md
[^release-v0-1-0]: Release v0.1.0
