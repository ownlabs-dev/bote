---
type: Decision
title: "SMTP through go-mail, not our own"
description: "The mail channel uses github.com/wneessen/go-mail for the SMTP conversation and MIME; bote adds the interface, outbox and secrets."
tags: [decision, smtp, dependencies]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: c-dfb3de0
    resource: https://github.com/ownlabs-dev/bote/commit/dfb3de0
    title: "feat: message gateway with mail channel, outbox and sealed credentials"
  - id: mail-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/channels/mail/mail.go
    title: "channels/mail/mail.go"
---

# Decision

`channels/mail` builds a go-mail `Msg` and sends it with a go-mail
`Client`; it writes no SMTP or MIME code.[^mail-go]

# Why

SMTP with STARTTLS, the AUTH mechanisms, MIME multipart, encodings and the
reply codes are a lot of well-solved detail. go-mail is MIT licensed,
maintained and has few dependencies. bote's own value is the `Sender`
interface, the outbox and the secrets, not the wire protocol.[^c-dfb3de0]
This differs from depot, which implements S3 and SFTP itself to keep its
dependencies at `golang.org/x/crypto`.

[^c-dfb3de0]: feat: message gateway with mail channel, outbox and sealed credentials
[^mail-go]: channels/mail/mail.go
