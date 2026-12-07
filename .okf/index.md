---
okf_version: "0.2"
---

# bote knowledge bundle

Knowledge about bote for maintainers and coding agents: what the parts are,
why they are built this way, and how work is done. User documentation lives
in [`wiki/`](https://github.com/ownlabs-dev/bote/tree/main/wiki); rules for
agents in [AGENTS.md](https://github.com/ownlabs-dev/bote/blob/main/AGENTS.md).

# Start here

* [bote](overview.md) - Message gateway for Go apps: one Sender interface for channels, a gateway and an outbox in the app's database, with sealed credentials.

# Sections

* [Components](components/) - the core, the mail and capture channels, the outbox, test helpers, the example
* [Concepts](concepts/) - message, sender, permanent errors, secrets, hooks, lease, at-least-once delivery
* [Decisions](decisions/) - why things are the way they are, with the commits that made them
* [Processes](processes/) - testing, releasing, commits and pull requests, documentation
* [Initiatives](initiatives/) - roadmap, sesam integration
