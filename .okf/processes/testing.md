---
type: Playbook
title: "Testing"
description: "What make test, make test-services and CI run, and the end-to-end check with Mailpit."
tags: [process, testing]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: makefile
    resource: https://github.com/ownlabs-dev/bote/blob/main/Makefile
    title: "Makefile"
  - id: ci-yml
    resource: https://github.com/ownlabs-dev/bote/blob/main/.github/workflows/ci.yml
    title: "CI workflow"
  - id: test-services-sh
    resource: https://github.com/ownlabs-dev/bote/blob/main/scripts/test-services.sh
    title: "scripts/test-services.sh"
---

# Steps

1. `make test`: vet and `go test -race` on memory and SQLite; Postgres and
   Mailpit tests skip.[^makefile]
2. `make test-services`: starts Postgres 18 and Mailpit in Docker
   (`scripts/test-services.sh`, env `BOTE_TEST_POSTGRES`,
   `BOTE_TEST_MAILPIT`) and runs everything.[^test-services-sh]
3. For changes to how apps use bote: run [examples/basic](/components/example-basic.md)
   against Mailpit and check the mail arrived.

CI job `go` runs the services, fails if any test skips, checks gofmt, `go
mod tidy` and the [dependency list](/decisions/dependency-policy.md).[^ci-yml]
New outbox behaviour runs on every store of [testdb](/components/testdb.md);
new channel behaviour gets a test against [smtptest](/components/smtptest.md).

[^makefile]: Makefile
[^ci-yml]: CI workflow
[^test-services-sh]: scripts/test-services.sh
