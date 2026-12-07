---
type: Decision
title: "A short list of allowed dependencies"
description: "Direct dependencies: ablage, panzerschrank, go-mail, golang.org/x; pgx and modernc sqlite for tests and the example. CI enforces it."
tags: [decision, dependencies]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: ci-yml
    resource: https://github.com/ownlabs-dev/bote/blob/main/.github/workflows/ci.yml
    title: "CI workflow"
  - id: agents-md
    resource: https://github.com/ownlabs-dev/bote/blob/main/AGENTS.md
    title: "AGENTS.md"
---

# Decision

CI lists the direct requirements of go.mod and fails on anything outside
the allowed set; a new one needs a reason in AGENTS.md first.[^ci-yml]
No GPL/AGPL; actions pinned to commit SHAs.[^agents-md]

# Why

bote sits in every app that sends mail; each dependency is a supply-chain
and upgrade cost for all of them.

[^ci-yml]: CI workflow
[^agents-md]: AGENTS.md
