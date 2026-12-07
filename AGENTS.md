# AGENTS.md

Guidance for AI coding agents (and people) working on bote. User
documentation lives in [`wiki/`](wiki/) and is copied to the GitHub wiki by
a workflow: edit it there. The package docs are shown on pkg.go.dev.

## What this is

bote sends messages from a Go app through interchangeable channels. Its own
value is in three places, and the rest is borrowed:

- **One small interface, `bote.Sender`**, implemented by every channel, by
  the `Gateway` (routes by `Message.Channel`, hooks around every send) and
  by the `Outbox`. Code that sends does not know which one it has.
- **The outbox** (`outbox/`): messages stored in the app's database through
  [ablage](https://github.com/ownlabs-dev/ablage) (`~/Development/ablage`
  locally), sent in the background with retries and leases, optionally
  sealed.
- **Credentials as `bote.Secret`**, plain or sealed with
  [panzerschrank](https://github.com/ownlabs-dev/panzerschrank)
  (`~/Development/panzerschrank`), revealed on every connect.

The SMTP conversation is [go-mail](https://github.com/wneessen/go-mail):
bote never speaks SMTP itself, and a channel for another service should
likewise use that service's protocol through a small, well-kept library or
plain `net/http`.

Its sibling packages: [sesam](https://github.com/ownlabs-dev/sesam)
(authentication; its `Config.SendEmail` is a natural place for
`outbox.Send`), [depot](https://github.com/ownlabs-dev/depot) (blobs).

## Layout

```
*.go (root)            package bote: Message, Sender, Channel, Validator, Gateway and Hooks,
                       Permanent/IsPermanent, Secret (Plain, Sealed, SecretFunc)
channels/mail/         SMTP via go-mail: STARTTLS/implicit TLS, AUTH, 4xx vs 5xx
channels/capture/      keeps messages in memory: tests and development
outbox/                the queue on ablage: Enqueue(Tx), Run/Process, Retry, Cancel, Cleanup
internal/smtptest/     a small SMTP server for tests (STARTTLS, AUTH, chosen replies)
internal/testdb/       memory, SQLite and Postgres stores for tests (the only driver imports)
examples/basic/        outbox + mail channel on SQLite, try it against Mailpit
wiki/                  documentation (synced to the GitHub wiki)
.okf/                  knowledge bundle for maintainers and agents: parts, decisions, processes
.claude/skills/        skills shipped with the repo: okf (the bundle), okf-validate
scripts/               commit-type.sh (Conventional Commits check) and its test,
                       test-services.sh (Postgres and Mailpit for the tests)
```

Later: more channels under `channels/` (webhook, chat services, text
messages), templates, see wiki/Roadmap.md.

## Rules that are easy to break

- **Dependencies point inward.** Channels and the outbox import the core;
  the core imports no channel and not the outbox. Channels never import
  each other. Something two channels need goes into the core.
- **Every sender says whether to try again.** An error that retrying will
  not fix (an invalid message, a 5xx reply, an address the server refuses)
  is wrapped with `bote.Permanent`; everything else (unreachable, 4xx, a
  wrong password an admin may fix, a canceled context) is not. The outbox
  depends on this to not retry forever or give up too early.
- **Invalid messages fail before I/O.** Channels implement `bote.Validator`
  and call their `Validate` first in `Send`; the outbox calls it on
  `Enqueue`, so a message that can never go out is never stored. No line
  breaks in anything that becomes a header.
- **No credentials in errors, logs or `%v`.** Secrets print as `[secret]`;
  config types with secrets redact them in `String()`/`GoString()`. A
  `Secret` is revealed when connecting, never stored in plain form in a
  struct that lives longer.
- **The outbox writes no SQL.** It uses an ablage repository and
  `Store.Update`/`Delete` with conditions. What ablage lacks is added to
  ablage (its own PR and release), never worked around here.
- **The outbox table only grows.** `bote_outbox` columns are never renamed
  or dropped; stored payloads (JSON of `bote.Message`, optionally sealed
  under `"bote-outbox:" + id`) of older versions must keep opening. New
  `Message` fields are additive.
- **Delivery is at least once, never "maybe zero".** A claim moves
  `next_attempt` behind the lease and counts the attempt; every outcome is
  written with a version check, so a worker whose lease ran out cannot
  overwrite the outcome of the one that took over.
- **No database drivers in non-test code** (examples aside). Apps bring
  their own and pass an `ablage.Store`. CI checks this.
- **New dependencies** need a good reason; prefer the standard library.
  Allowed today: ablage, panzerschrank, go-mail (and for tests and the
  example: pgx, modernc sqlite). CI checks the list. Pin GitHub Actions to
  commit SHAs with a version comment. No GPL/AGPL: bote is Apache-2.0.

## Commands

```sh
make test            # go vet + go test -race (memory and SQLite; Postgres and Mailpit tests skip)
make test-services   # the same with Postgres and Mailpit in Docker (what CI runs)
make lint            # shellcheck, script tests, actionlint
make okf             # check the knowledge bundle in .okf/ (needs uv)
go run ./examples/basic you@example.com   # see the comment at the top of the file
```

`BOTE_TEST_POSTGRES` (a DSN) and `BOTE_TEST_MAILPIT` (`host:port,http://…`)
switch on the service tests; `scripts/test-services.sh start` prints both.

## Knowledge bundle (`.okf/`)

`.okf/` holds what the code does not say: why things are built this way
(`decisions/`), how the parts fit (`components/`, `concepts/`), how work is
done (`processes/`) and what comes next (`initiatives/`). It uses the Open
Knowledge Format: one markdown file per concept with YAML frontmatter
(`type` required, `sources` pointing at the commits and files a claim comes
from).

- **Before a task**, read `.okf/index.md` and follow the links that matter.
  A past `stale_after`, `status: draft` or no `verified` entry means: check
  against the code before relying on it.
- **When a change affects a concept** (a decision, a component, a process),
  update that file in the same PR: body, `generated: { by, at }`, `sources`,
  links, and a dated entry in `.okf/log.md`. New decisions get a new file in
  `decisions/`.
- **The repository is public:** only what can be backed by public commits,
  pull requests, issues or files goes in. No private notes, no internal
  tooling or memory references.
- **Skills:** `.claude/skills/okf` (write, update, read) and
  `.claude/skills/okf-validate`; other agents can follow their `SKILL.md`.
  Run `make okf` before committing bundle changes; it must report no issues.

## Done means tested

New channel behaviour gets a test against `internal/smtptest` (or the
channel's equivalent) and, where it matters, against Mailpit. New outbox
behaviour runs on every store in `testdb.All()`. For changes that affect
how an app uses bote, run `examples/basic` against Mailpit and check the
mail arrived. If something could not be tested end to end, say so
explicitly.

## Git, pull requests, releases

- `main` is protected: pull requests only, merged with a **merge commit**.
  Required checks: `go`, `lint`, `commits`. CI skips jobs whose files did
  not change.
- **Conventional Commits** for every commit on `main` and every PR title
  (`feat:`, `fix:`, `perf:`, `docs:`, `chore:`, `ci:`, `refactor:`,
  `test:`, `build:`, optional scope and `!`). The `commits` check enforces it.
- **Releases are made by hand from `main`:** run the Release workflow
  (`gh workflow run release.yml --ref main`). It tags the next version
  computed from the commits (`fix:` patch, `feat:` minor, `!` major) and
  publishes a GitHub release. Apps then `go get github.com/ownlabs-dev/bote@vX.Y.Z`.
  There is no release branch. A pushed version is permanent (the Go module
  proxy keeps it), so release on purpose, not on every merge.
- Update the wiki (and README where it covers the same) in the same PR as
  the behaviour it describes.
