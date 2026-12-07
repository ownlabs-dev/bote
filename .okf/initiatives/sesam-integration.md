---
type: Initiative
title: "Sending sesam's mail through bote"
description: "Apps using sesam pass the outbox as Config.SendEmail, so reset links are queued, retried and sealed."
tags: [initiative, sesam]
status: draft
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: getting-started-md
    resource: https://github.com/ownlabs-dev/bote/blob/main/wiki/Getting-Started.md
    title: "wiki/Getting-Started.md"
---

# Plan

sesam never sends mail itself; it calls the app's `Config.SendEmail`.
Wiring that to `outbox.Send` (example in the wiki[^getting-started-md])
gives sesam's mails retries and, with `Box`, sealed storage. Not yet done
in an app.

[^getting-started-md]: wiki/Getting-Started.md
