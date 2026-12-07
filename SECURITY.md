# Security policy

bote sends messages on behalf of apps, holding the credentials of their mail accounts and storing messages (password reset links, among others) until they are delivered, so security reports are welcome and taken seriously.

## Reporting a vulnerability

**Please do not open a public issue.** Report it privately instead:

1. Go to [Security → Report a vulnerability](https://github.com/ownlabs-dev/bote/security/advisories/new).
2. Describe what is affected, how to reproduce it (ideally a Go test), and what an attacker gains. Add the version from your `go.mod` and the channel. Never include real credentials or message contents.

You get an answer within a week. Once a fix is released, the advisory is published, and you are credited unless you prefer not to be.

## Supported versions

bote is before 1.0. Fixes go into `main` and into the next release, which is cut promptly for security fixes. Only the **latest release** receives fixes.

## Scope

In scope: the packages in this repository, for example header injection through message fields, credentials leaking into errors or logs, a connection that falls back to unencrypted without being told to, stored messages readable although `outbox.Config.Box` is set, or a message sent to recipients other than those given.

Out of scope: vulnerabilities in Go, go-mail, ablage or panzerschrank (report them upstream), the mail servers and providers themselves, attackers who control the app's process, its configuration or its key file, and what happens to a message after the server accepted it.
