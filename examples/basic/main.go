// Command basic sends one e-mail through the outbox: the message is stored
// sealed in a SQLite database, a worker hands it to an SMTP server, and the
// program prints what happened.
//
// Try it with Mailpit (a local mail catcher; the web UI shows the mail at
// http://localhost:8025):
//
//	docker run --rm -p 1025:1025 -p 8025:8025 axllent/mailpit
//	BOTE_SMTP_SECURITY=none BOTE_SMTP_PORT=1025 go run ./examples/basic ada@example.com
//
// Or with a real server (STARTTLS on 587 by default):
//
//	BOTE_SMTP_HOST=smtp.example.com BOTE_SMTP_USER=app@example.com \
//	BOTE_SMTP_PASSWORD=… BOTE_FROM="Example <app@example.com>" \
//	go run ./examples/basic you@example.com
//
// The database and the key file go to ./bote-example (BOTE_DATA to change).
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"time"

	"github.com/ownlabs-dev/ablage/sqlstore"
	"github.com/ownlabs-dev/bote"
	"github.com/ownlabs-dev/bote/channels/mail"
	"github.com/ownlabs-dev/bote/outbox"
	"github.com/ownlabs-dev/panzerschrank"
	_ "modernc.org/sqlite"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: basic <recipient address>")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

func run(ctx context.Context, to string) error {
	dir := env("BOTE_DATA", "bote-example")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	// The key for everything sealed: created on first start, kept next to
	// the database (back it up separately).
	box, err := panzerschrank.OpenKeyFile(filepath.Join(dir, panzerschrank.KeyFile))
	if err != nil {
		return err
	}

	db, err := sql.Open("sqlite", filepath.Join(dir, "app.db")+
		"?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_txlock=immediate")
	if err != nil {
		return err
	}
	defer db.Close()
	store, err := sqlstore.New(db, sqlstore.SQLite)
	if err != nil {
		return err
	}

	// An app would keep the SMTP password sealed in its settings table and
	// use bote.Sealed(box, row.Password, "smtp-password"). Here it comes
	// from the environment.
	security := map[string]mail.Security{"starttls": mail.StartTLS, "tls": mail.ImplicitTLS, "none": mail.NoTLS}
	sec, ok := security[env("BOTE_SMTP_SECURITY", "starttls")]
	if !ok {
		return errors.New("BOTE_SMTP_SECURITY must be starttls, tls or none")
	}
	port, _ := strconv.Atoi(env("BOTE_SMTP_PORT", "0"))
	ch, err := mail.New(mail.Config{
		Host:     env("BOTE_SMTP_HOST", "localhost"),
		Port:     port,
		Security: sec,
		Username: os.Getenv("BOTE_SMTP_USER"),
		Password: bote.Plain(os.Getenv("BOTE_SMTP_PASSWORD")),
		From:     env("BOTE_FROM", "bote example <bote@example.com>"),
	})
	if err != nil {
		return err
	}
	gw, err := bote.New(bote.Config{
		Channels: []bote.Channel{ch},
		Hooks: bote.Hooks{AfterSend: func(_ context.Context, m bote.Message, err error) {
			log.Printf("attempt for %s: %v", m.ID, errOrOK(err))
		}},
	})
	if err != nil {
		return err
	}
	ob, err := outbox.New(outbox.Config{
		Store:   store,
		Sender:  gw,
		Box:     box,
		Backoff: func(int) time.Duration { return 5 * time.Second },
	})
	if err != nil {
		return err
	}
	if err := store.Migrate(ctx); err != nil {
		return err
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() { _ = ob.Run(runCtx) }()

	id, err := ob.Enqueue(ctx, bote.Message{
		To:      []string{to},
		Subject: "Hello from bote",
		Text:    "This message went through the outbox.",
		HTML:    "<p>This message went through the <b>outbox</b>.</p>",
		Tags:    map[string]string{"kind": "example"},
	})
	if err != nil {
		return err
	}
	log.Printf("queued %s", id)

	for {
		e, err := ob.Get(ctx, id)
		if err != nil {
			return err
		}
		switch e.State {
		case outbox.Sent:
			fmt.Printf("sent %s after %d attempt(s)\n", id, e.Attempts)
			return nil
		case outbox.Failed:
			return fmt.Errorf("gave up on %s: %s", id, e.LastError)
		}
		select {
		case <-ctx.Done():
			fmt.Printf("stopped; %s is still pending and goes out on the next start\n", id)
			return nil
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func errOrOK(err error) any {
	if err == nil {
		return "ok"
	}
	return err
}
