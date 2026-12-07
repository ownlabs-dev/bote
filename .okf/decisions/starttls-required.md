---
type: Decision
title: "TLS by default, never a silent fallback"
description: "The mail channel defaults to mandatory STARTTLS; NoTLS cannot be combined with a username."
tags: [decision, security, smtp]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: mail-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/channels/mail/mail.go
    title: "channels/mail/mail.go"
---

# Decision

`StartTLS` (default) uses go-mail's `TLSMandatory`; `ImplicitTLS` speaks
TLS from the start; `NoTLS` exists for local servers and test catchers and
`New` refuses it together with a `Username`. TLS 1.2 minimum with the
default config.[^mail-go]

# Why

Opportunistic STARTTLS can be stripped by anyone on the path, which would
expose the password and every message. Failing loudly is safer.

[^mail-go]: channels/mail/mail.go
