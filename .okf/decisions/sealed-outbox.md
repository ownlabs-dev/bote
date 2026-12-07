---
type: Decision
title: "The outbox can seal stored messages"
description: "With Config.Box every payload is sealed with panzerschrank under bote-outbox:<id>."
tags: [decision, security, outbox]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: outbox-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/outbox/outbox.go
    title: "outbox/outbox.go"
  - id: outbox-test-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/outbox/outbox_test.go
    title: "outbox/outbox_test.go"
---

# Decision

Payload = JSON of the message, sealed when `Box` is set, bound to the row
id. Rows record whether they are sealed, so unsealed and sealed rows mix.
Without the key a sealed row stays pending with an error instead of
failing.[^outbox-go] `TestSealed` checks that no column holds the
recipient or body in the clear.[^outbox-test-go]

# Why

Queued mails carry reset links and codes (sesam's reset mail goes through
here); a database dump must not reveal them. Binding to the id stops a
sealed payload being copied into another row.

[^outbox-go]: outbox/outbox.go
[^outbox-test-go]: outbox/outbox_test.go
