---
type: Example App
title: "examples/basic"
description: "Runnable program: one mail through the sealed outbox on SQLite to an SMTP server such as Mailpit."
tags: [component, example]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: main-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/examples/basic/main.go
    title: "examples/basic/main.go"
---

# What it does

Creates `./bote-example` (or `BOTE_DATA`) with a panzerschrank key file and
a SQLite database, builds the mail channel from `BOTE_SMTP_*` variables, a
gateway with an `AfterSend` log hook and a sealed outbox (5 s backoff),
queues one message to the address given and waits until it is sent or
failed.[^main-go]

    docker run --rm -p 1025:1025 -p 8025:8025 axllent/mailpit
    BOTE_SMTP_SECURITY=none BOTE_SMTP_PORT=1025 go run ./examples/basic ada@example.com

Used for the end-to-end check in [testing](/processes/testing.md).

[^main-go]: examples/basic/main.go
