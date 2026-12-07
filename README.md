<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/bote-logo-light.svg">
  <source media="(prefers-color-scheme: light)" srcset="docs/images/bote-logo-dark.svg">
  <img src="docs/images/bote-logo-dark.svg" alt="bote" height="56">
</picture>

# bote

Sends messages from your Go app: through interchangeable channels behind
one small interface, with an outbox in your own database that retries until
the message is out, and credentials that stay sealed.

```go
smtp, err := mail.New(mail.Config{
	Host:     "smtp.example.com",                                    // STARTTLS on 587
	Username: "app@example.com",
	Password: bote.Sealed(box, settings.SMTPPassword, "smtp-password"), // panzerschrank
	From:     "Example <app@example.com>",
})
gw, err := bote.New(bote.Config{Channels: []bote.Channel{smtp}})
ob, err := outbox.New(outbox.Config{Store: store, Sender: gw}) // ablage store
err = store.Migrate(ctx)
go ob.Run(ctx)

err = ob.Send(ctx, bote.Message{
	To:      []string{"ada@example.com"},
	Subject: "Reset your password",
	Text:    "…",
})
```

## What you get

- **One interface, `bote.Sender`.** A channel, the gateway in front of
  several channels, and the outbox all implement it. Tests swap in
  `capture.New("mail")` and read what would have been sent.
- **An outbox in your database.** Messages are stored with
  [ablage](https://github.com/ownlabs-dev/ablage) (SQLite, Postgres, or
  memory) and sent in the background, with growing pauses between attempts.
  Queue a message in the same transaction as your own data, so it goes out
  only if that commits. Several workers, also in several processes, share
  the queue without sending a message twice.
- **Errors that say whether to try again.** A mailbox the server refuses
  (5xx) fails at once; a busy or unreachable server (4xx, network) is
  retried. Your own channels mark errors with `bote.Permanent`.
- **Credentials that stay sealed.** Channel passwords are `bote.Secret`s:
  plain from the environment, or sealed with
  [panzerschrank](https://github.com/ownlabs-dev/panzerschrank) and opened
  only when connecting. With `outbox.Config.Box`, stored messages are sealed
  too, so reset links cannot be read from a database dump. Secrets never
  show up in errors, logs or `%v`.
- **Hooks** before and after every send: add a footer, redirect all mail in
  a test system, refuse a blocked address, count deliveries.

## Channels

| Package | Sends | Notes |
|---|---|---|
| `channels/mail` | e-mail over SMTP | [go-mail](https://github.com/wneessen/go-mail) underneath; STARTTLS (default), implicit TLS; text + HTML, attachments, inline images |
| `channels/capture` | nothing, keeps messages in memory | for tests and development; can be told to fail |

A channel is any type with `Name() string` and `Send(ctx, bote.Message) error`.
See [Writing Channels](https://github.com/ownlabs-dev/bote/wiki/Writing-Channels).

## Not included

Templates, newsletters and bulk sending, bounce processing, tracking.
bote delivers what your app wrote.

## Install

```sh
go get github.com/ownlabs-dev/bote@latest
```

The module moved from `github.com/danielgtmn/bote` to `github.com/ownlabs-dev/bote`. v0.1.0 stays available under the old path; from v0.2.0 on, require the new one and change the imports. The code is the same.

## Documentation

The [wiki](https://github.com/ownlabs-dev/bote/wiki): getting started,
channels, the outbox, credentials, writing channels, security. The API with
examples is on [pkg.go.dev](https://pkg.go.dev/github.com/ownlabs-dev/bote).

## Development

```sh
make test            # vet and tests with the race detector
make test-services   # the same with Postgres and Mailpit running (Docker)
make lint            # shellcheck, script tests, actionlint
make okf             # check the knowledge bundle in .okf/ (needs uv)
```

See [AGENTS.md](AGENTS.md) and [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[Apache-2.0](LICENSE).
