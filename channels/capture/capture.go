// Package capture is a bote channel that keeps messages in memory instead
// of delivering them: for tests, and for development, where an app should
// show what it would have sent.
//
//	c := capture.New("mail")
//	gw, _ := bote.New(bote.Config{Channels: []bote.Channel{c}})
//	// … the app sends …
//	msgs := c.Messages()
//
// Fail makes the next sends fail, to test retries and error handling.
package capture

import (
	"context"
	"sync"

	"github.com/ownlabs-dev/bote"
)

// Channel records every message it is given. It is safe for concurrent
// use.
type Channel struct {
	name string
	mu   sync.Mutex
	msgs []bote.Message
	fail []error
	wait chan struct{}
}

// New returns a channel with the given name, e.g. "mail" to stand in for
// the mail channel.
func New(name string) *Channel {
	return &Channel{name: name, wait: make(chan struct{})}
}

// Name returns the name given to New.
func (c *Channel) Name() string { return c.name }

// Send checks m like every channel (Message.Validate) and records it, or
// returns the next error queued with Fail (then m is not recorded).
func (c *Channel) Send(ctx context.Context, m bote.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := m.Validate(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.fail) > 0 {
		err := c.fail[0]
		c.fail = c.fail[1:]
		return err
	}
	c.msgs = append(c.msgs, m.Clone())
	close(c.wait)
	c.wait = make(chan struct{})
	return nil
}

// Fail makes the next len(errs) sends return these errors, in order, e.g.
// an ordinary error (worth retrying) and then bote.Permanent(…).
func (c *Channel) Fail(errs ...error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.fail = append(c.fail, errs...)
}

// Messages returns copies of the recorded messages, oldest first.
func (c *Channel) Messages() []bote.Message {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]bote.Message, len(c.msgs))
	for i, m := range c.msgs {
		out[i] = m.Clone()
	}
	return out
}

// Last returns the latest recorded message.
func (c *Channel) Last() (bote.Message, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.msgs) == 0 {
		return bote.Message{}, false
	}
	return c.msgs[len(c.msgs)-1].Clone(), true
}

// Reset forgets the recorded messages and queued errors.
func (c *Channel) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.msgs, c.fail = nil, nil
}

// Wait blocks until at least n messages are recorded, or ctx ends. For
// tests of code that sends in the background, such as the Outbox.
func (c *Channel) Wait(ctx context.Context, n int) error {
	for {
		c.mu.Lock()
		got, ch := len(c.msgs), c.wait
		c.mu.Unlock()
		if got >= n {
			return nil
		}
		select {
		case <-ch:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
