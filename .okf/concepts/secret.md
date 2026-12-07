---
type: Domain Concept
title: "Secret"
description: "A credential a channel reveals when it connects: plain, sealed with panzerschrank, or computed by a function."
tags: [concept, security, credentials]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: secret-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/secret.go
    title: "secret.go"
---

# Definition

    type Secret interface { Reveal(ctx context.Context) (string, error) }

`Plain(s)`, `Sealed(box, sealed, name)` (opens with panzerschrank on every
reveal; the name binds the value to its row) and `SecretFunc(f)`. All
print as `[secret]` with every fmt verb.[^secret-go]
See [reveal late](/decisions/secrets-revealed-late.md).

[^secret-go]: secret.go
