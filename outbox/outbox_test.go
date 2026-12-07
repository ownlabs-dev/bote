package outbox_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ownlabs-dev/ablage"
	"github.com/ownlabs-dev/bote"
	"github.com/ownlabs-dev/bote/channels/capture"
	"github.com/ownlabs-dev/bote/internal/testdb"
	"github.com/ownlabs-dev/bote/outbox"
	"github.com/ownlabs-dev/panzerschrank"
)

var ctx = context.Background()

func msg(to string) bote.Message {
	return bote.Message{To: []string{to}, Subject: "Reset", Text: "https://app.example.com/reset?token=SECRET-" + to}
}

// clock is a settable time for the tests.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) Add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

type env struct {
	store ablage.Store
	ch    *capture.Channel
	ob    *outbox.Outbox
	clock *clock
}

func setup(t *testing.T, open func(*testing.T) ablage.Store, change func(*outbox.Config)) env {
	t.Helper()
	e := env{store: open(t), ch: capture.New("mail"), clock: &clock{t: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}}
	cfg := outbox.Config{
		Store:   e.store,
		Sender:  e.ch,
		Backoff: func(int) time.Duration { return time.Minute },
		Now:     e.clock.Now,
	}
	if change != nil {
		change(&cfg)
	}
	var err error
	if e.ob, err = outbox.New(cfg); err != nil {
		t.Fatal(err)
	}
	if err := e.store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	return e
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func process(t *testing.T, ob *outbox.Outbox, want int) {
	t.Helper()
	n, err := ob.Process(ctx)
	must(t, err)
	if n != want {
		t.Fatalf("Process claimed %d, want %d", n, want)
	}
}

func each(t *testing.T, f func(t *testing.T, open func(*testing.T) ablage.Store)) {
	for _, b := range testdb.All() {
		t.Run(b.Name, func(t *testing.T) { f(t, b.Open) })
	}
}

func TestSendAndDeliver(t *testing.T) {
	each(t, func(t *testing.T, open func(*testing.T) ablage.Store) {
		e := setup(t, open, nil)
		id, err := e.ob.Enqueue(ctx, msg("ada@example.com"))
		must(t, err)
		if len(e.ch.Messages()) != 0 {
			t.Fatal("Enqueue sent at once")
		}
		got, err := e.ob.Get(ctx, id)
		must(t, err)
		if got.State != outbox.Pending || got.Channel != "" {
			t.Fatalf("entry %+v", got)
		}

		process(t, e.ob, 1)
		sent := e.ch.Messages()
		if len(sent) != 1 || sent[0].ID != id || sent[0].To[0] != "ada@example.com" {
			t.Fatalf("sent %+v", sent)
		}
		got, err = e.ob.Get(ctx, id)
		must(t, err)
		if got.State != outbox.Sent || got.Attempts != 1 || got.SentAt == nil {
			t.Fatalf("entry after send %+v", got)
		}
		process(t, e.ob, 0)
	})
}

func TestRetryThenSucceed(t *testing.T) {
	each(t, func(t *testing.T, open func(*testing.T) ablage.Store) {
		e := setup(t, open, nil)
		id, err := e.ob.Enqueue(ctx, msg("ada@example.com"))
		must(t, err)
		e.ch.Fail(errors.New("server busy"))

		process(t, e.ob, 1)
		got, _ := e.ob.Get(ctx, id)
		if got.State != outbox.Pending || got.Attempts != 1 || got.LastError != "server busy" {
			t.Fatalf("after failure %+v", got)
		}
		if !got.NextAttempt.Equal(e.clock.Now().Add(time.Minute)) {
			t.Fatalf("next attempt %s, want in a minute", got.NextAttempt)
		}
		process(t, e.ob, 0) // not due yet

		e.clock.Add(time.Minute)
		process(t, e.ob, 1)
		got, _ = e.ob.Get(ctx, id)
		if got.State != outbox.Sent || got.Attempts != 2 || got.LastError != "" {
			t.Fatalf("after retry %+v", got)
		}
	})
}

func TestPermanentFailsAtOnce(t *testing.T) {
	each(t, func(t *testing.T, open func(*testing.T) ablage.Store) {
		var failed []outbox.Entry
		e := setup(t, open, func(c *outbox.Config) {
			c.OnFailed = func(_ context.Context, en outbox.Entry, _ error) { failed = append(failed, en) }
		})
		id, err := e.ob.Enqueue(ctx, msg("ada@example.com"))
		must(t, err)
		e.ch.Fail(bote.Permanent(errors.New("550 no such user")))
		process(t, e.ob, 1)
		got, _ := e.ob.Get(ctx, id)
		if got.State != outbox.Failed || got.Attempts != 1 {
			t.Fatalf("%+v", got)
		}
		if len(failed) != 1 || failed[0].ID != id || failed[0].State != outbox.Failed {
			t.Fatalf("OnFailed got %+v", failed)
		}

		// Retry puts it back.
		must(t, e.ob.Retry(ctx, id))
		process(t, e.ob, 1)
		got, _ = e.ob.Get(ctx, id)
		if got.State != outbox.Sent {
			t.Fatalf("after Retry %+v", got)
		}
		if err := e.ob.Retry(ctx, id); !errors.Is(err, ablage.ErrNotFound) {
			t.Fatalf("Retry of a sent message: %v", err)
		}
	})
}

func TestMaxAttempts(t *testing.T) {
	each(t, func(t *testing.T, open func(*testing.T) ablage.Store) {
		e := setup(t, open, func(c *outbox.Config) { c.MaxAttempts = 3 })
		id, err := e.ob.Enqueue(ctx, msg("ada@example.com"))
		must(t, err)
		e.ch.Fail(errors.New("a"), errors.New("b"), errors.New("c"), errors.New("d"))
		for range 3 {
			process(t, e.ob, 1)
			e.clock.Add(time.Minute)
		}
		got, _ := e.ob.Get(ctx, id)
		if got.State != outbox.Failed || got.Attempts != 3 || got.LastError != "c" {
			t.Fatalf("%+v", got)
		}
		process(t, e.ob, 0)
	})
}

func TestInvalidMessageIsRefused(t *testing.T) {
	e := setup(t, testdb.All()[0].Open, nil)
	_, err := e.ob.Enqueue(ctx, bote.Message{Subject: "no recipient"})
	if !errors.Is(err, bote.ErrInvalidMessage) || !bote.IsPermanent(err) {
		t.Fatalf("%v", err)
	}
	list, err := e.ob.List(ctx, outbox.ListOptions{})
	must(t, err)
	if len(list) != 0 {
		t.Fatal("an invalid message was stored")
	}
}

func TestEnqueueTxRollsBack(t *testing.T) {
	each(t, func(t *testing.T, open func(*testing.T) ablage.Store) {
		e := setup(t, open, nil)
		boom := errors.New("order failed")
		err := e.store.Tx(ctx, func(tx ablage.Store) error {
			if _, err := e.ob.EnqueueTx(ctx, tx, msg("ada@example.com")); err != nil {
				return err
			}
			return boom
		})
		if !errors.Is(err, boom) {
			t.Fatal(err)
		}
		must(t, e.store.Tx(ctx, func(tx ablage.Store) error {
			_, err := e.ob.EnqueueTx(ctx, tx, msg("bob@example.com"))
			return err
		}))
		process(t, e.ob, 1)
		if got := e.ch.Messages(); len(got) != 1 || got[0].To[0] != "bob@example.com" {
			t.Fatalf("sent %+v", got)
		}
	})
}

func TestSealed(t *testing.T) {
	each(t, func(t *testing.T, open func(*testing.T) ablage.Store) {
		box, _ := panzerschrank.New(panzerschrank.GenerateKey())
		e := setup(t, open, func(c *outbox.Config) { c.Box = box })
		id, err := e.ob.Enqueue(ctx, msg("ada@example.com"))
		must(t, err)

		rows, err := e.store.Find(ctx, outbox.Table, ablage.Query{})
		must(t, err)
		if len(rows) != 1 {
			t.Fatalf("%d rows", len(rows))
		}
		for k, v := range rows[0] {
			if s, ok := v.(string); ok && (strings.Contains(s, "SECRET") || strings.Contains(s, "ada@")) {
				t.Fatalf("column %s holds the message in the clear: %s", k, s)
			}
		}
		m, err := e.ob.Message(ctx, id)
		must(t, err)
		if m.To[0] != "ada@example.com" {
			t.Fatalf("Message = %+v", m)
		}
		process(t, e.ob, 1)
		if got := e.ch.Messages(); len(got) != 1 || !strings.Contains(got[0].Text, "SECRET-ada") {
			t.Fatalf("sent %+v", got)
		}
	})
}

func TestSealedWithoutKeyStaysPending(t *testing.T) {
	store := testdb.All()[0].Open(t)
	box, _ := panzerschrank.New(panzerschrank.GenerateKey())
	sealed, err := outbox.New(outbox.Config{Store: store, Sender: capture.New("mail"), Box: box})
	must(t, err)
	must(t, store.Migrate(ctx))
	id, err := sealed.Enqueue(ctx, msg("ada@example.com"))
	must(t, err)

	// The app restarts without the key: the message is not lost.
	ch := capture.New("mail")
	plain, err := outbox.New(outbox.Config{Store: store, Sender: ch})
	must(t, err)
	process(t, plain, 1)
	got, _ := plain.Get(ctx, id)
	if got.State != outbox.Pending || !strings.Contains(got.LastError, "Box") {
		t.Fatalf("%+v", got)
	}
}

func TestCancelAndCleanup(t *testing.T) {
	each(t, func(t *testing.T, open func(*testing.T) ablage.Store) {
		e := setup(t, open, func(c *outbox.Config) { c.KeepSent = time.Hour; c.KeepFailed = 2 * time.Hour })
		canceled, _ := e.ob.Enqueue(ctx, msg("a@example.com"))
		must(t, e.ob.Cancel(ctx, canceled))
		if _, err := e.ob.Get(ctx, canceled); !errors.Is(err, ablage.ErrNotFound) {
			t.Fatalf("canceled message still there: %v", err)
		}

		sent, _ := e.ob.Enqueue(ctx, msg("b@example.com"))
		process(t, e.ob, 1)
		failed, _ := e.ob.Enqueue(ctx, msg("c@example.com"))
		e.ch.Fail(bote.Permanent(errors.New("refused")))
		process(t, e.ob, 1)
		if err := e.ob.Cancel(ctx, sent); !errors.Is(err, ablage.ErrNotFound) {
			t.Fatalf("Cancel of a sent message: %v", err)
		}

		e.clock.Add(90 * time.Minute)
		n, err := e.ob.Cleanup(ctx)
		must(t, err)
		if n != 1 {
			t.Fatalf("Cleanup after 90 min removed %d, want 1 (the sent one)", n)
		}
		if _, err := e.ob.Get(ctx, sent); !errors.Is(err, ablage.ErrNotFound) {
			t.Fatal("sent message kept too long")
		}
		if _, err := e.ob.Get(ctx, failed); err != nil {
			t.Fatal("failed message removed too early")
		}
		e.clock.Add(time.Hour)
		n, err = e.ob.Cleanup(ctx)
		must(t, err)
		if n != 1 {
			t.Fatalf("second Cleanup removed %d, want 1", n)
		}
	})
}

func TestListNewestFirst(t *testing.T) {
	e := setup(t, testdb.All()[0].Open, nil)
	a, _ := e.ob.Enqueue(ctx, msg("a@example.com"))
	e.clock.Add(time.Second)
	b, _ := e.ob.Enqueue(ctx, msg("b@example.com"))
	list, err := e.ob.List(ctx, outbox.ListOptions{State: outbox.Pending})
	must(t, err)
	if len(list) != 2 || list[0].ID != b || list[1].ID != a {
		t.Fatalf("List = %+v", list)
	}
}

// Several workers on one database send every message exactly once.
func TestRunConcurrentWorkers(t *testing.T) {
	each(t, func(t *testing.T, open func(*testing.T) ablage.Store) {
		store := open(t)
		var sends atomic.Int64
		seen := sync.Map{}
		ch := capture.New("mail")
		sender := bote.SenderFunc(func(ctx context.Context, m bote.Message) error {
			if _, dup := seen.LoadOrStore(m.ID, true); dup {
				t.Errorf("message %s sent twice", m.ID)
			}
			sends.Add(1)
			return ch.Send(ctx, m)
		})
		var obs []*outbox.Outbox
		for range 3 {
			ob, err := outbox.New(outbox.Config{Store: store, Sender: sender, BatchSize: 5, PollInterval: 20 * time.Millisecond})
			must(t, err)
			obs = append(obs, ob)
		}
		must(t, store.Migrate(ctx))

		rctx, cancel := context.WithCancel(ctx)
		var wg sync.WaitGroup
		for _, ob := range obs {
			wg.Go(func() { _ = ob.Run(rctx) })
		}
		const n = 40
		for i := range n {
			_, err := obs[i%3].Enqueue(ctx, msg("user@example.com"))
			must(t, err)
		}
		wctx, wcancel := context.WithTimeout(ctx, 20*time.Second)
		defer wcancel()
		must(t, ch.Wait(wctx, n))
		cancel()
		wg.Wait()
		if sends.Load() != n {
			t.Fatalf("%d sends for %d messages", sends.Load(), n)
		}
	})
}

// A worker that dies after claiming leaves the message to another one once
// the lease is over.
func TestLeaseExpires(t *testing.T) {
	each(t, func(t *testing.T, open func(*testing.T) ablage.Store) {
		block := make(chan struct{})
		var calls atomic.Int64
		e := setup(t, open, func(c *outbox.Config) {
			c.SendTimeout, c.Lease = time.Second, 2*time.Second
			c.Sender = bote.SenderFunc(func(ctx context.Context, m bote.Message) error {
				if calls.Add(1) == 1 {
					<-block // the first worker hangs until its context ends
					return ctx.Err()
				}
				return nil
			})
		})
		id, err := e.ob.Enqueue(ctx, msg("ada@example.com"))
		must(t, err)

		hung, stop := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() { defer close(done); _, _ = e.ob.Process(hung) }()
		for calls.Load() == 0 {
			time.Sleep(time.Millisecond)
		}
		process(t, e.ob, 0) // claimed by the hung worker
		e.clock.Add(3 * time.Second)
		process(t, e.ob, 1) // lease over: taken over
		got, _ := e.ob.Get(ctx, id)
		if got.State != outbox.Sent || got.Attempts != 2 {
			t.Fatalf("%+v", got)
		}
		stop()
		close(block)
		<-done
		got, _ = e.ob.Get(ctx, id)
		if got.State != outbox.Sent {
			t.Fatalf("the hung worker overwrote the outcome: %+v", got)
		}
	})
}
