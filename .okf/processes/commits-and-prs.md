---
type: Playbook
title: "Commits and pull requests"
description: "Conventional Commits, pull requests only, merge commits, required checks go, lint and commits."
tags: [process, git]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: commits-yml
    resource: https://github.com/ownlabs-dev/bote/blob/main/.github/workflows/commits.yml
    title: "commits workflow"
  - id: commit-type-sh
    resource: https://github.com/ownlabs-dev/bote/blob/main/scripts/commit-type.sh
    title: "scripts/commit-type.sh"
---

# Rules

- `main` is protected by a ruleset: pull requests only, merge commits
  only, no force push or deletion; required checks `go`, `lint`, `commits`.
- Every commit and PR title follows Conventional Commits; `commits`
  checks both with `scripts/commit-type.sh`.[^commits-yml]
- `feat` gives a minor, `fix`/`perf` a patch, `!` or `BREAKING CHANGE:` a
  major release.[^commit-type-sh]

[^commits-yml]: commits workflow
[^commit-type-sh]: scripts/commit-type.sh
