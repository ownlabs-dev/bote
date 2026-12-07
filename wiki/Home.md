# bote

bote sends messages from a Go app. Three parts:

- **`bote`**, the core: `Message`, the `Sender` interface every channel implements, the `Gateway` that routes messages to channels by name with hooks around every send, `Permanent` errors, and `Secret`s for credentials.
- **Channels** under `channels/`: `mail` (SMTP through [go-mail](https://github.com/wneessen/go-mail)) and `capture` (keeps messages in memory, for tests). Your own channels are a type with two methods.
- **The outbox** (`outbox/`): a queue in your database through [ablage](https://github.com/ownlabs-dev/ablage), sent in the background with retries.

```
app ──Send──▶ Outbox ──(table bote_outbox)──▶ Run ──Send──▶ Gateway ──▶ mail channel ──▶ SMTP server
                                                              │ hooks
                                                              └──▶ other channels
```

Every arrow labelled `Send` is a `bote.Sender`, so each part can be left out: send straight through a channel, or through the gateway, or queue through the outbox.

Start with [[Getting Started|Getting-Started]].
