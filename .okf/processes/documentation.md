---
type: Playbook
title: "Documentation"
description: "Where documentation lives: wiki/ (synced to the GitHub wiki), README, package docs, AGENTS.md and this bundle."
tags: [process, docs]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: wiki-yml
    resource: https://github.com/ownlabs-dev/bote/blob/main/.github/workflows/wiki.yml
    title: "wiki workflow"
  - id: skills-readme
    resource: https://github.com/ownlabs-dev/bote/blob/main/.claude/skills/README.md
    title: ".claude/skills/README.md"
---

# Rules

- User docs in `wiki/`; the Wiki workflow copies them to the GitHub wiki on
  every push to main that touches them.[^wiki-yml] Update them in the same
  PR as the behaviour.
- Maintainer and agent knowledge in `.okf/` (this bundle). Update the
  concepts a change affects in the same PR, with a dated entry in `log.md`.
- Skills in `.claude/skills/` (`okf`, `okf-validate`); `make okf` must
  report no issues before committing bundle changes.[^skills-readme]

[^wiki-yml]: wiki workflow
[^skills-readme]: .claude/skills/README.md
