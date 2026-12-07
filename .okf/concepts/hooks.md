---
type: Domain Concept
title: "Hooks"
description: "BeforeSend and AfterSend callbacks around every send through a Gateway."
tags: [concept, extension]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: gateway-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/gateway.go
    title: "gateway.go"
---

# Definition

`Hooks{BeforeSend func(ctx, *Message) error, AfterSend func(ctx, Message, error)}`
from `Config.Hooks` and `Gateway.AddHooks`, run in the order added.
`BeforeSend` may change the (cloned) message or refuse it; its error is
returned as is, and `AfterSend` is not called then. `AfterSend` sees the
channel's result.[^gateway-go] Modelled on sesam's hooks.

Uses: footers, redirecting all mail in a test system, block lists,
logging and counting.

[^gateway-go]: gateway.go
