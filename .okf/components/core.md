---
type: Go Package
title: "Core package (bote)"
description: "The root package: Message, Sender, Channel, Validator, Gateway with hooks, Permanent errors and Secrets."
tags: [component, core]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: bote-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/bote.go
    title: "bote.go"
  - id: gateway-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/gateway.go
    title: "gateway.go"
  - id: errors-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/errors.go
    title: "errors.go"
  - id: secret-go
    resource: https://github.com/ownlabs-dev/bote/blob/main/secret.go
    title: "secret.go"
---

# What it holds

| File | Contents |
|---|---|
| `bote.go` | [Message](/concepts/message.md) and `Attachment`, `Message.Validate`, [Sender](/concepts/sender.md), `SenderFunc`, `Channel`, `Validator`, `ValidateFor`, `ErrInvalidMessage`, `Invalid` |
| `gateway.go` | `Config`, `New`, the `Gateway` (routing by `Message.Channel`, default channel), [Hooks](/concepts/hooks.md), `ErrUnknownChannel`, `Message.Clone` |
| `errors.go` | `Permanent`, `IsPermanent`, see [permanent errors](/concepts/permanent-error.md) |
| `secret.go` | [Secret](/concepts/secret.md): `Plain`, `Sealed`, `SecretFunc`, `Reveal` |

The core imports panzerschrank (for `Sealed`) and nothing of bote's own
subpackages ([dependencies point inward](/decisions/dependencies-inward.md)).[^secret-go]

# Gateway

`Send` clones the message (hooks may change it without touching the
caller's copy), runs `BeforeSend` hooks, routes, validates with the
channel's `Validate`, sends, then runs `AfterSend` with the result. An
unknown channel is a permanent `ErrUnknownChannel`.[^gateway-go]

[^gateway-go]: gateway.go
[^secret-go]: secret.go
