// Package bote sends messages from a Go app through interchangeable
// channels: e-mail over SMTP (bote/channels/mail), a capture channel for
// tests (bote/channels/capture), or your own. Everything that sends
// implements one small interface, Sender, so the app does not care whether a
// message goes out at once, through a Gateway with several channels, or
// through the Outbox (bote/outbox), which stores it in the app's database
// (github.com/ownlabs-dev/ablage) and retries until it is delivered.
//
// Credentials for channels are Secrets: plain values for development, or
// sealed with github.com/ownlabs-dev/panzerschrank so the database or the
// configuration only ever holds ciphertext (see Sealed).
//
//	smtp, err := mail.New(mail.Config{
//		Host:     "smtp.example.com",
//		Username: "app@example.com",
//		Password: bote.Sealed(box, row.PasswordSealed, "smtp-password"),
//		From:     "Example <app@example.com>",
//	})
//	gw, err := bote.New(bote.Config{Channels: []bote.Channel{smtp}})
//	ob, err := outbox.New(outbox.Config{Store: store, Sender: gw})
//	go ob.Run(ctx)
//	err = ob.Send(ctx, bote.Message{To: []string{"ada@example.com"}, Subject: "Hi", Text: "…"})
package bote

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Message is what the app wants delivered. Which fields a channel uses
// depends on the channel: mail uses all of them, a text-message channel
// would use To and Text only.
type Message struct {
	// ID identifies the message, e.g. for the mail Message-ID header, so a
	// message sent twice (after a retry) can be recognized as the same.
	// The Outbox sets it to its own id; empty means the channel makes one.
	ID string
	// Channel selects the channel in a Gateway; empty means the Gateway's
	// default.
	Channel string

	// From is the sender, e.g. "Example <app@example.com>". Empty means
	// the channel's default.
	From    string
	To      []string
	Cc      []string
	Bcc     []string
	ReplyTo string

	Subject string
	// Text is the plain text body. Mail sends it as the text part next to
	// HTML; other channels may use only this.
	Text string
	// HTML is the HTML body; may be empty.
	HTML        string
	Attachments []Attachment
	// Headers are further headers, e.g. "List-Unsubscribe". Channels that
	// have no headers ignore them.
	Headers map[string]string
	// Tags are for the app and for hooks (e.g. "kind": "password-reset");
	// channels do not send them.
	Tags map[string]string
}

// Attachment is a file sent with a message.
type Attachment struct {
	Name        string // file name shown to the recipient
	ContentType string // empty: detected from the name
	Data        []byte
	// ContentID makes it an inline part referenced from HTML as
	// "cid:<ContentID>", e.g. a logo.
	ContentID string
}

// Recipients returns To, Cc and Bcc together.
func (m Message) Recipients() []string {
	out := make([]string, 0, len(m.To)+len(m.Cc)+len(m.Bcc))
	out = append(out, m.To...)
	out = append(out, m.Cc...)
	return append(out, m.Bcc...)
}

// Validate checks what every channel needs: at least one recipient, a
// subject or a body, and no line breaks in fields that become headers (they
// would let a recipient address or subject inject more headers). Channels
// check their own rules on top, e.g. that addresses are e-mail addresses.
func (m Message) Validate() error {
	if len(m.Recipients()) == 0 {
		return invalid("the message has no recipient")
	}
	if m.Subject == "" && m.Text == "" && m.HTML == "" {
		return invalid("the message has no subject and no content")
	}
	for _, r := range m.Recipients() {
		if strings.TrimSpace(r) == "" {
			return invalid("a recipient is empty")
		}
	}
	single := map[string]string{"ID": m.ID, "Channel": m.Channel, "From": m.From, "ReplyTo": m.ReplyTo, "Subject": m.Subject}
	for name, v := range single {
		if hasLineBreak(v) {
			return invalid(name + " contains a line break")
		}
	}
	for _, r := range m.Recipients() {
		if hasLineBreak(r) {
			return invalid("a recipient contains a line break")
		}
	}
	for k, v := range m.Headers {
		if k == "" || hasLineBreak(k) || strings.ContainsAny(k, ": ") || hasLineBreak(v) {
			return invalid(fmt.Sprintf("header %q is not valid", k))
		}
	}
	for _, a := range m.Attachments {
		if a.Name == "" && a.ContentID == "" {
			return invalid("an attachment has no name")
		}
		if hasLineBreak(a.Name) || hasLineBreak(a.ContentType) || hasLineBreak(a.ContentID) {
			return invalid("an attachment name contains a line break")
		}
	}
	return nil
}

func hasLineBreak(s string) bool { return strings.ContainsAny(s, "\r\n\x00") }

// Sender delivers messages. Channels, the Gateway and the Outbox all
// implement it, so code that sends does not need to know which one it has.
//
// Send returns nil once the message is handed over: to the mail server for
// a channel, to the database for the Outbox. An error that will not go away
// by trying again (an address the server refuses, an invalid message) is
// wrapped with Permanent; anything else is worth another try.
type Sender interface {
	Send(ctx context.Context, m Message) error
}

// SenderFunc turns a function into a Sender.
type SenderFunc func(ctx context.Context, m Message) error

// Send calls f.
func (f SenderFunc) Send(ctx context.Context, m Message) error { return f(ctx, m) }

// Channel is a Sender with a name, one way of delivering messages, e.g.
// "mail". Channels live in bote/channels; apps can write their own.
type Channel interface {
	Sender
	// Name is unique among the channels of a Gateway, e.g. "mail".
	Name() string
}

// Validator is implemented by Senders that can check a message before it
// is sent. The Outbox calls it when a message is queued, so a message that
// can never be delivered is refused at once instead of being retried.
type Validator interface {
	Validate(m Message) error
}

// ValidateFor checks m with s's Validate if s implements Validator, and
// with Message.Validate otherwise.
func ValidateFor(s Sender, m Message) error {
	if v, ok := s.(Validator); ok {
		return v.Validate(m)
	}
	return m.Validate()
}

// ErrInvalidMessage means a message cannot be sent as it is: no recipient,
// an address the channel does not accept, a header with a line break. It is
// permanent (see IsPermanent).
var ErrInvalidMessage = errors.New("bote: invalid message")

func invalid(why string) error {
	return Permanent(fmt.Errorf("%w: %s", ErrInvalidMessage, why))
}

// Invalid returns an error for a message a channel cannot send, matching
// ErrInvalidMessage and permanent. For channels' Validate methods.
func Invalid(why string) error { return invalid(why) }
