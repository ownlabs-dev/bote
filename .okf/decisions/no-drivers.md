---
type: Decision
title: "No database drivers outside tests and the example"
description: "Apps bring their driver and pass an ablage.Store; only internal/testdb and examples import drivers, and CI checks it."
tags: [decision, dependencies, storage]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: ci-yml
    resource: https://github.com/ownlabs-dev/bote/blob/main/.github/workflows/ci.yml
    title: "CI workflow"
---

# Decision

The CI step "Allowed dependencies" fails if a package other than
`internal/testdb` or `examples/…` imports pgx or modernc sqlite.[^ci-yml]

# Why

Same rule as sesam: the app decides on its database and driver; bote must
not pull a second SQLite into its build.

[^ci-yml]: CI workflow
