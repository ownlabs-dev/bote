---
type: Domain Concept
title: "At-least-once delivery"
description: "The outbox may send a message twice but never loses one; the stable message id lets receivers recognize duplicates."
tags: [concept, outbox, delivery]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: outbox-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/outbox/outbox.go
    title: "outbox/outbox.go"
  - id: mail-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/channels/mail/mail.go
    title: "channels/mail/mail.go"
---

# Definition

A message is marked sent only after the sender accepted it. If the process
stops in between, or a lease ran out during a slow send, the message goes
out again.[^outbox-go] The outbox sets `Message.ID` to its row id, and the
mail channel derives the Message-ID from it, so both copies carry the same
Message-ID.[^mail-go] Exactly-once would need the receiving server's
cooperation, which SMTP does not offer.

[^outbox-go]: outbox/outbox.go
[^mail-go]: channels/mail/mail.go
