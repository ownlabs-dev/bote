# Getting started

```sh
go get github.com/ownlabs-dev/bote@latest
```

The module moved from `github.com/danielgtmn/bote` to `github.com/ownlabs-dev/bote`. v0.1.0 stays available under the old path; from v0.2.0 on, require the new one and change the imports. The code is the same.

## Send one mail

```go
ch, err := mail.New(mail.Config{
    Host:     "smtp.example.com",
    Username: "app@example.com",
    Password: bote.Plain(os.Getenv("SMTP_PASSWORD")),
    From:     "Example <app@example.com>",
})
if err != nil { … }

err = ch.Send(ctx, bote.Message{
    To:      []string{"ada@example.com"},
    Subject: "Welcome",
    Text:    "Hello Ada",
    HTML:    "<p>Hello <b>Ada</b></p>",
})
```

`Send` returns once the server accepted the message. `bote.IsPermanent(err)` tells whether trying again could help.

## Send reliably, in the background

Put the outbox in front. It needs an [ablage](https://github.com/ownlabs-dev/ablage) store; usually the one your app uses anyway:

```go
db, _ := sql.Open("sqlite", "app.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_txlock=immediate")
store, _ := sqlstore.New(db, sqlstore.SQLite)

ob, err := outbox.New(outbox.Config{Store: store, Sender: ch})
if err := store.Migrate(ctx); err != nil { … } // creates the table bote_outbox
go ob.Run(ctx)

err = ob.Send(ctx, msg) // stored; goes out within moments, retried if needed
```

Code that sends takes a `bote.Sender`, so in tests you pass `capture.New("mail")` and look at `Messages()`.

## Several channels

```go
gw, err := bote.New(bote.Config{
    Channels: []bote.Channel{mailCh, chatCh}, // the first is the default
    Hooks: bote.Hooks{
        BeforeSend: func(ctx context.Context, m *bote.Message) error {
            m.Text += "\n-- \nExample Inc."
            return nil
        },
    },
})
gw.Send(ctx, bote.Message{Channel: "chat", To: []string{"#ops"}, Text: "deploy done"})
```

## With sesam

[sesam](https://github.com/ownlabs-dev/sesam) asks the app to deliver its mails (reset links, verification) through `Config.SendEmail`:

```go
SendEmail: func(ctx context.Context, e sesam.Email) error {
    return ob.Send(ctx, bote.Message{
        To: []string{e.To}, Subject: e.Subject, Text: e.Text, HTML: e.HTML,
        Tags: map[string]string{"from": "sesam"},
    })
},
```

With `outbox.Config.Box` set, the reset link is stored sealed until it is sent.

## Try it

`examples/basic` sends one mail through the outbox. With [Mailpit](https://mailpit.axllent.org) as the server:

```sh
docker run --rm -p 1025:1025 -p 8025:8025 axllent/mailpit
BOTE_SMTP_SECURITY=none BOTE_SMTP_PORT=1025 go run ./examples/basic ada@example.com
# open http://localhost:8025
```
