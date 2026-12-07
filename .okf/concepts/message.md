---
type: Domain Concept
title: "Message"
description: "What the app wants delivered: recipients, subject, text and HTML, attachments, headers, tags, an optional channel and id."
tags: [concept, message]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: bote-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/bote.go
    title: "bote.go"
---

# Fields

`ID` (the outbox sets it to its own id; mail turns it into the
Message-ID), `Channel` (gateway routing; empty = default), `From`, `To`,
`Cc`, `Bcc`, `ReplyTo`, `Subject`, `Text`, `HTML`, `Attachments`
(`ContentID` makes them inline), `Headers`, `Tags` (for the app and hooks,
never sent).[^bote-go]

# Validation

`Message.Validate`: at least one recipient, a subject or content, no line
break or NUL in any header-bound field, header names without `:` or space,
attachments named. Failures are `ErrInvalidMessage` and
[permanent](/concepts/permanent-error.md). Channels add their own rules
through `Validator`.

New fields are additive: the outbox stores messages as JSON and old
payloads must keep opening ([decision](/decisions/outbox-table-only-grows.md)).

[^bote-go]: bote.go
