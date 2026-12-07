---
type: Test Module
title: "internal/smtptest"
description: "A small SMTP server for tests: STARTTLS or implicit TLS with a generated certificate, AUTH PLAIN/LOGIN, configurable replies."
tags: [component, testing, smtp]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: smtptest-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/internal/smtptest/smtptest.go
    title: "internal/smtptest/smtptest.go"
---

# What it does

`smtptest.Start(t, Options{...})` listens on 127.0.0.1 and stops with the
test. It offers STARTTLS or speaks TLS at once (certificate generated per
test, trusted via `Server.RootCAs`), requires AUTH when `Username` is set
(only after TLS), and lets a test choose replies per recipient
(`RcptReply`) or after the data (`DataReply`). `Mails()` returns what was
accepted, with the signed-in user.[^smtptest-go]

[^smtptest-go]: internal/smtptest/smtptest.go
