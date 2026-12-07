---
type: Go Package
title: "Mail channel (channels/mail)"
description: "SMTP delivery on top of go-mail: builds the mail, reveals the password per send, sorts errors into permanent and temporary."
resource: https://github.com/ownlabs-dev/bote/tree/main/channels/mail
tags: [component, channel, smtp]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: mail-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/channels/mail/mail.go
    title: "channels/mail/mail.go"
  - id: mail-test-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/channels/mail/mail_test.go
    title: "channels/mail/mail_test.go"
---

# What it does

- `mail.New(Config)` checks the configuration without connecting. Ports
  default to 587 (`StartTLS`) or 465 (`ImplicitTLS`); `NoTLS` with a
  `Username` is refused ([STARTTLS required](/decisions/starttls-required.md)).
- `Validate` adds mail rules to `Message.Validate`: a sender (message or
  `Config.From`), parseable addresses, no reserved headers in
  `Message.Headers`, a message id without `<`, `>` or spaces.
- `Send` opens one connection per message through go-mail
  (`DialAndSendWithContext`), with SMTP AUTH auto-discovery when a username
  is set, and closes it again.[^mail-go]
- `Message.ID` becomes `Message-ID: <id@sender-domain>`, so a retried message
  keeps its Message-ID.
- `Config` prints without the password (`String`, `GoString`).

# Error classification

`classify` marks go-mail `SendError`s with a 5xx code, and errors building
sender or recipients, as [permanent](/concepts/permanent-error.md). 4xx,
network errors and a refused sign-in stay temporary
([auth failures are retried](/decisions/auth-failure-retried.md)).[^mail-go]
Tests cover each case against [smtptest](/components/smtptest.md).[^mail-test-go]

[^mail-go]: channels/mail/mail.go
[^mail-test-go]: channels/mail/mail_test.go
