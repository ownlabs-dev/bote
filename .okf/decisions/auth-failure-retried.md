---
type: Decision
title: "A refused sign-in is retried"
description: "Authentication failures at the SMTP server are temporary, not permanent."
tags: [decision, errors, smtp]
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

# Decision

Only `SendError`s with a 5xx code (and failures building sender or
recipients) are permanent; an AUTH failure is not such an error and stays
temporary. The same goes for a sealed password that cannot be opened.[^mail-go]
The test case "wrong password" pins it.[^mail-test-go]

# Why

A wrong password is a configuration problem an admin fixes, usually while
messages wait. Failing every queued message would lose them; retrying with
backoff delivers them once the password is corrected, and the
[Secret](/concepts/secret.md) picks up the new value without a restart.

[^mail-go]: channels/mail/mail.go
[^mail-test-go]: channels/mail/mail_test.go
