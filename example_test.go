package bote_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/ownlabs-dev/ablage/memstore"
	"github.com/ownlabs-dev/bote"
	"github.com/ownlabs-dev/bote/channels/capture"
	"github.com/ownlabs-dev/bote/outbox"
)

func Example() {
	ctx := context.Background()

	// In an app: mail.New(mail.Config{…}). capture keeps the messages.
	ch := capture.New("mail")
	gw, err := bote.New(bote.Config{
		Channels: []bote.Channel{ch},
		Hooks: bote.Hooks{BeforeSend: func(_ context.Context, m *bote.Message) error {
			m.Text += "\n\nExample Inc."
			return nil
		}},
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	// In an app: the ablage store of its database.
	store := memstore.New()
	ob, err := outbox.New(outbox.Config{Store: store, Sender: gw})
	if err != nil {
		fmt.Println(err)
		return
	}
	if err := store.Migrate(ctx); err != nil {
		fmt.Println(err)
		return
	}

	err = ob.Send(ctx, bote.Message{
		To:      []string{"ada@example.com"},
		Subject: "Welcome",
		Text:    "Hello Ada",
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	// In an app: go ob.Run(ctx).
	if _, err := ob.Process(ctx); err != nil {
		fmt.Println(err)
		return
	}

	m, _ := ch.Last()
	fmt.Println(m.To[0], "|", m.Subject)
	fmt.Println(m.Text)
	// Output:
	// ada@example.com | Welcome
	// Hello Ada
	//
	// Example Inc.
}

func ExamplePermanent() {
	ch := capture.New("mail")
	ch.Fail(bote.Permanent(errors.New("550 mailbox unknown")), errors.New("421 try later"))

	for range 2 {
		err := ch.Send(context.Background(), bote.Message{To: []string{"x@example.com"}, Text: "hi"})
		fmt.Println(err, "| permanent:", bote.IsPermanent(err))
	}
	// Output:
	// 550 mailbox unknown | permanent: true
	// 421 try later | permanent: false
}
