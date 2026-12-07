# Credentials

Channels take their passwords and tokens as a `bote.Secret`:

```go
type Secret interface {
    Reveal(ctx context.Context) (string, error)
}
```

Channels call `Reveal` each time they connect. The plain value is not kept in the channel, and a value that changes (edited in your app's settings) is used from the next message on, without a restart.

| | |
|---|---|
| `bote.Plain(s)` | a fixed value, e.g. from an environment variable |
| `bote.Sealed(box, sealed, name)` | a value sealed with [panzerschrank](https://github.com/ownlabs-dev/panzerschrank) (`box.SealString(pw, name)`), opened on every `Reveal` |
| `bote.SecretFunc(f)` | anything else, e.g. read the current sealed value from your settings table and open it |

All of them print as `[secret]` with `%v`, `%+v`, `%#v` and `%s`; `mail.Config` prints without the password.

## Sealed passwords in your settings

```go
box, err := panzerschrank.OpenKeyFile(filepath.Join(dataDir, panzerschrank.KeyFile))

// saving the form
row.SMTPPassword = box.SealString(form.Password, "smtp-password:"+row.ID)

// building the channel
mail.New(mail.Config{
    …,
    Password: bote.SecretFunc(func(ctx context.Context) (string, error) {
        row, err := settings.Get(ctx, accountID)
        if err != nil {
            return "", err
        }
        return box.OpenString(row.SMTPPassword, "smtp-password:"+row.ID)
    }),
})
```

The name binds the sealed value to its row: copied into another row, it does not open.

## Sealed messages in the outbox

With `outbox.Config{Box: box}` every stored message (recipients, subject, body, attachments) is sealed under `"bote-outbox:" + id`. Only the id, channel name, state, attempt count, times and the last error stay readable. Use it whenever messages carry anything that must not leak from a database copy: reset and sign-in links, one-time codes, personal data.

- Messages stored before you set `Box` keep working.
- A sealed message needs the same key to be sent. Started without the key, the outbox leaves sealed messages pending (with an error in `last_error`) instead of losing them.
- Back up the key file separately from the database. See panzerschrank's wiki.
