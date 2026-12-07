---
type: Decision
title: "Credentials are revealed per send"
description: "Channels take a bote.Secret and call Reveal when connecting, never keeping the plain value."
tags: [decision, security, credentials]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: secret-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/secret.go
    title: "secret.go"
  - id: mail-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/channels/mail/mail.go
    title: "channels/mail/mail.go"
---

# Decision

`mail.Config.Password` is a `bote.Secret`; the channel reveals it in
`client()` for each send.[^mail-go] Secrets print as `[secret]`.[^secret-go]

# Why

The plain password lives only as long as one connection. Passwords edited
in the app's settings (stored sealed with panzerschrank) take effect at
once, without rebuilding the channel. It is the same key handling as the
apps that already use panzerschrank.

[^secret-go]: secret.go
[^mail-go]: channels/mail/mail.go
