---
type: Decision
title: "Releases by hand from main"
description: "A manual workflow tags the next version computed from Conventional Commits; no release branch."
tags: [decision, release, process]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: release-yml
    resource: https://github.com/ownlabs-dev/bote/blob/main/.github/workflows/release.yml
    title: "release workflow"
  - id: c-7927b30
    resource: https://github.com/ownlabs-dev/bote/commit/7927b30
    title: "ci: set up checks, releases, wiki sync and project files"
---

# Decision

`gh workflow run release.yml --ref main` computes the version from the
commits since the last `v*` tag and publishes a GitHub release. Tags `v*`
are protected against update and deletion by a ruleset.[^release-yml]

# Why

Same flow as depot, sesam and panzerschrank. A Go module version is
permanent once the proxy has it, so releases happen on purpose.

[^release-yml]: release workflow
