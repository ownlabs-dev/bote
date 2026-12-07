// Package outbox queues messages in the app's database and delivers them in
// the background, retrying with growing pauses until the channel accepts
// them or they fail for good. The queue is a table in an ablage store
// (github.com/ownlabs-dev/ablage: SQLite, Postgres, or memory for tests), so
// it survives restarts and can be filled in the same transaction as the
// app's own data.
//
//	ob, err := outbox.New(outbox.Config{Store: store, Sender: gw})
//	if err := store.Migrate(ctx); err != nil { … } // creates bote_outbox
//	go ob.Run(ctx)
//
//	// anywhere: Outbox is a bote.Sender, Send returns once the message is stored
//	err = ob.Send(ctx, msg)
//
//	// together with the app's data: both or neither
//	err = store.Tx(ctx, func(tx ablage.Store) error {
//		if err := orders.With(tx).Create(ctx, &order); err != nil {
//			return err
//		}
//		_, err := ob.EnqueueTx(ctx, tx, confirmation(order))
//		return err
//	})
//
// Delivery is at least once: if the process stops after the channel took a
// message but before the outbox noted it, the message is sent again later,
// with the same Message.ID (for mail, the same Message-ID header).
//
// With Config.Box, messages are stored sealed with
// github.com/ownlabs-dev/panzerschrank, so reset links and other contents
// cannot be read from a copy of the database.
package outbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"time"

	"github.com/ownlabs-dev/ablage"
	"github.com/ownlabs-dev/bote"
	"github.com/ownlabs-dev/panzerschrank"
)

// Table is the name of the outbox table.
const Table = "bote_outbox"

// State is where a message is in the outbox.
type State string

const (
	// Pending messages wait for their (next) attempt.
	Pending State = "pending"
	// Sent messages were accepted by the channel.
	Sent State = "sent"
	// Failed messages were given up: the error was permanent, or
	// MaxAttempts was reached. Retry puts them back.
	Failed State = "failed"
)

// Config configures an Outbox. Store and Sender are required.
type Config struct {
	// Store keeps the queue; Migrate on the store creates the table
	// "bote_outbox". It may be the store of the app's own tables.
	Store ablage.Store
	// Sender delivers the messages: a channel, or a bote.Gateway.
	Sender bote.Sender

	// Box, if set, seals each stored message (with panzerschrank, bound to
	// its id). Messages stored before keep working; messages stored sealed
	// need the same key to be sent.
	Box *panzerschrank.Box

	// MaxAttempts is how often a message is tried before it is failed.
	// Default 10.
	MaxAttempts int
	// Backoff returns the pause after the given failed attempt (1, 2, …).
	// Default: 30 seconds, doubled each time, at most 6 hours, with ±20 %
	// jitter; ten attempts span about a day.
	Backoff func(attempt int) time.Duration
	// SendTimeout bounds one attempt. Default 1 minute.
	SendTimeout time.Duration
	// Lease is how long a claimed message is reserved for the worker
	// sending it. If that worker dies, another one takes the message after
	// the lease. Must be longer than SendTimeout. Default 5 minutes.
	Lease time.Duration
	// BatchSize is how many due messages one Process call claims.
	// Default 20.
	BatchSize int
	// PollInterval is how often Run looks for due messages when it was not
	// woken by Send. Default 5 seconds.
	PollInterval time.Duration

	// KeepSent is how long sent messages stay in the table (for the app
	// to show or check), KeepFailed the same for failed ones. Run deletes
	// older ones; see Cleanup. Defaults 7 and 30 days; negative keeps them
	// for good.
	KeepSent   time.Duration
	KeepFailed time.Duration

	// OnFailed is called when a message is given up, e.g. to alert
	// someone. err is the last error.
	OnFailed func(ctx context.Context, e Entry, err error)

	// Logger receives errors of Run. Default slog.Default().
	Logger *slog.Logger
	// Now is the clock. Default time.Now.
	Now func() time.Time
}

// row is a message in the table.
type row struct {
	ID      string
	Channel string
	State   string `db:",index"`
	// Payload is the message as JSON, or with Sealed set, the JSON sealed
	// with the Box under "bote-outbox:"+ID.
	Payload     string
	Sealed      bool
	Attempts    int
	NextAttempt time.Time `db:",index"`
	LastError   string
	SentAt      *time.Time
	Version     int64     `db:",version"`
	CreatedAt   time.Time `db:",created"`
	UpdatedAt   time.Time `db:",updated,index"`
}

// Entry describes a message in the outbox, without its contents.
type Entry struct {
	ID       string
	Channel  string
	State    State
	Attempts int
	// NextAttempt is when a pending message is tried next.
	NextAttempt time.Time
	// LastError is the error of the last failed attempt, empty if none.
	LastError string
	CreatedAt time.Time
	UpdatedAt time.Time
	SentAt    *time.Time
}

func (r row) entry() Entry {
	return Entry{
		ID: r.ID, Channel: r.Channel, State: State(r.State), Attempts: r.Attempts,
		NextAttempt: r.NextAttempt, LastError: r.LastError,
		CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt, SentAt: r.SentAt,
	}
}

// Outbox queues messages and sends them. It is safe for concurrent use;
// several Run loops, also in several processes on the same database, share
// the work without sending a message twice (as long as each attempt ends
// within the Lease).
type Outbox struct {
	cfg    Config
	repo   *ablage.Repository[row]
	wake   chan struct{}
	logger *slog.Logger
}

// New checks the configuration and declares the outbox table on the store.
// Call Migrate on the store afterwards.
func New(cfg Config) (*Outbox, error) {
	if cfg.Store == nil {
		return nil, errors.New("outbox: Config.Store is required")
	}
	if cfg.Sender == nil {
		return nil, errors.New("outbox: Config.Sender is required")
	}
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 10
	}
	if cfg.Backoff == nil {
		cfg.Backoff = DefaultBackoff
	}
	if cfg.SendTimeout <= 0 {
		cfg.SendTimeout = time.Minute
	}
	if cfg.Lease <= 0 {
		cfg.Lease = 5 * time.Minute
	}
	if cfg.Lease <= cfg.SendTimeout {
		return nil, fmt.Errorf("outbox: Config.Lease (%s) must be longer than Config.SendTimeout (%s)", cfg.Lease, cfg.SendTimeout)
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 20
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 5 * time.Second
	}
	if cfg.KeepSent == 0 {
		cfg.KeepSent = 7 * 24 * time.Hour
	}
	if cfg.KeepFailed == 0 {
		cfg.KeepFailed = 30 * 24 * time.Hour
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	o := &Outbox{cfg: cfg, wake: make(chan struct{}, 1), logger: cfg.Logger}
	if o.logger == nil {
		o.logger = slog.Default()
	}
	var err error
	o.repo, err = ablage.NewRepository[row](cfg.Store, Table,
		ablage.WithClock(cfg.Now),
		ablage.WithIndex("state", "next_attempt"))
	if err != nil {
		return nil, fmt.Errorf("outbox: %w", err)
	}
	return o, nil
}

// DefaultBackoff is the default Config.Backoff: 30 seconds after the first
// failed attempt, doubled each time, at most 6 hours, with ±20 % jitter so
// messages that failed together do not all come back at once.
func DefaultBackoff(attempt int) time.Duration {
	d := 30 * time.Second
	for i := 1; i < attempt && d < 6*time.Hour; i++ {
		d *= 2
	}
	d = min(d, 6*time.Hour)
	return time.Duration(float64(d) * (0.8 + 0.4*rand.Float64()))
}

func (o *Outbox) now() time.Time { return ablage.NormalizeTime(o.cfg.Now()) }

// Validate checks m as the Sender would (see bote.Validator).
func (o *Outbox) Validate(m bote.Message) error { return bote.ValidateFor(o.cfg.Sender, m) }

// Send stores m for delivery and wakes Run. It returns once m is stored; m
// goes out in the background. A message the Sender would refuse (see
// bote.Validator) is not stored and gives a permanent error.
func (o *Outbox) Send(ctx context.Context, m bote.Message) error {
	_, err := o.Enqueue(ctx, m)
	return err
}

// Enqueue is Send, returning the id of the stored message (see Get).
func (o *Outbox) Enqueue(ctx context.Context, m bote.Message) (string, error) {
	id, err := o.EnqueueTx(ctx, o.cfg.Store, m)
	if err == nil {
		o.Notify()
	}
	return id, err
}

// EnqueueTx stores m with tx, the store of a transaction (Store.Tx), so it
// is sent only if the transaction commits. Call Notify after the commit to
// send it at once; otherwise Run finds it within PollInterval.
func (o *Outbox) EnqueueTx(ctx context.Context, tx ablage.Store, m bote.Message) (string, error) {
	m = m.Clone()
	r := row{ID: ablage.NewID(), Channel: m.Channel, State: string(Pending), NextAttempt: o.now()}
	if m.ID == "" {
		m.ID = r.ID
	}
	if err := o.Validate(m); err != nil {
		return "", err
	}
	data, err := json.Marshal(m)
	if err != nil {
		return "", bote.Permanent(fmt.Errorf("outbox: %w", err))
	}
	if o.cfg.Box != nil {
		r.Payload, r.Sealed = o.cfg.Box.SealString(string(data), sealName(r.ID)), true
	} else {
		r.Payload = string(data)
	}
	if err := o.repo.With(tx).Create(ctx, &r); err != nil {
		return "", fmt.Errorf("outbox: %w", err)
	}
	return r.ID, nil
}

func sealName(id string) string { return "bote-outbox:" + id }

// Notify wakes Run to look for due messages now, e.g. after the commit of
// a transaction that called EnqueueTx.
func (o *Outbox) Notify() {
	select {
	case o.wake <- struct{}{}:
	default:
	}
}

// Get returns the entry with the given id; ablage.ErrNotFound if there is
// none (any more, see KeepSent).
func (o *Outbox) Get(ctx context.Context, id string) (Entry, error) {
	r, err := o.repo.Get(ctx, id)
	if err != nil {
		return Entry{}, err
	}
	return r.entry(), nil
}

// Message returns the stored message with the given id, opened with the
// Box if it was stored sealed.
func (o *Outbox) Message(ctx context.Context, id string) (bote.Message, error) {
	r, err := o.repo.Get(ctx, id)
	if err != nil {
		return bote.Message{}, err
	}
	return o.decode(r)
}

// ListOptions filter List.
type ListOptions struct {
	// State limits the list to one state; empty lists all.
	State State
	// Limit is the most entries returned, newest first. Default 100.
	Limit  int
	Offset int
}

// List returns entries, newest first.
func (o *Outbox) List(ctx context.Context, opts ListOptions) ([]Entry, error) {
	q := ablage.Query{OrderBy: []ablage.Order{ablage.Desc("created_at")}, Limit: opts.Limit, Offset: opts.Offset}
	if q.Limit <= 0 {
		q.Limit = 100
	}
	if opts.State != "" {
		q.Where = ablage.Eq("state", string(opts.State))
	}
	rows, err := o.repo.Find(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, len(rows))
	for i, r := range rows {
		out[i] = r.entry()
	}
	return out, nil
}

// Retry puts a failed message back in the queue, due now, with its
// attempts reset. ablage.ErrNotFound if there is no failed message with the
// id.
func (o *Outbox) Retry(ctx context.Context, id string) error {
	n, err := o.cfg.Store.Update(ctx, Table, ablage.Row{
		"state": string(Pending), "attempts": 0, "next_attempt": o.now(),
		"version": ablage.Incr(1), "updated_at": o.now(),
	}, ablage.And(ablage.Eq("id", id), ablage.Eq("state", string(Failed))))
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: no failed message %q in the outbox", ablage.ErrNotFound, id)
	}
	o.Notify()
	return nil
}

// Cancel removes a pending message that has not been sent.
// ablage.ErrNotFound if there is no pending message with the id. A message
// being sent right now may still go out.
func (o *Outbox) Cancel(ctx context.Context, id string) error {
	n, err := o.cfg.Store.Delete(ctx, Table, ablage.And(ablage.Eq("id", id), ablage.Eq("state", string(Pending))))
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w: no pending message %q in the outbox", ablage.ErrNotFound, id)
	}
	return nil
}

// Cleanup deletes sent messages older than KeepSent and failed ones older
// than KeepFailed (by their last change). Run calls it every few minutes.
func (o *Outbox) Cleanup(ctx context.Context) (int64, error) {
	var total int64
	for _, k := range []struct {
		state State
		keep  time.Duration
	}{{Sent, o.cfg.KeepSent}, {Failed, o.cfg.KeepFailed}} {
		if k.keep < 0 {
			continue
		}
		n, err := o.cfg.Store.Delete(ctx, Table, ablage.And(
			ablage.Eq("state", string(k.state)),
			ablage.Lt("updated_at", o.now().Add(-k.keep))))
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

// Run sends due messages until ctx ends, then returns ctx's error. It
// wakes on Send and Notify, and otherwise every PollInterval. Errors of
// the store are logged and retried. Run several (in one process or many)
// to send in parallel.
func (o *Outbox) Run(ctx context.Context) error {
	poll := time.NewTicker(o.cfg.PollInterval)
	defer poll.Stop()
	var lastCleanup time.Time
	for {
		n, err := o.Process(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			o.logger.ErrorContext(ctx, "outbox: process", "err", err)
		}
		if now := o.cfg.Now(); now.Sub(lastCleanup) >= 10*time.Minute {
			lastCleanup = now
			if _, err := o.Cleanup(ctx); err != nil && ctx.Err() == nil {
				o.logger.ErrorContext(ctx, "outbox: cleanup", "err", err)
			}
		}
		if err == nil && n == o.cfg.BatchSize {
			continue // there may be more due right now
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-o.wake:
		case <-poll.C:
		}
	}
}

// Process claims up to BatchSize due messages and sends them one after
// the other. It returns how many it claimed. For tests and for apps that
// schedule sending themselves (e.g. from a cron job) instead of Run.
func (o *Outbox) Process(ctx context.Context) (int, error) {
	now := o.now()
	due, err := o.repo.Find(ctx, ablage.Query{
		Where:   ablage.And(ablage.Eq("state", string(Pending)), ablage.Lte("next_attempt", now)),
		OrderBy: []ablage.Order{ablage.Asc("next_attempt")},
		Limit:   o.cfg.BatchSize,
	})
	if err != nil {
		return 0, fmt.Errorf("outbox: %w", err)
	}
	claimed := 0
	for _, r := range due {
		if ctx.Err() != nil {
			return claimed, ctx.Err()
		}
		ok, err := o.claim(ctx, &r)
		if err != nil {
			return claimed, err
		}
		if !ok {
			continue // another worker was faster
		}
		claimed++
		if err := o.deliver(ctx, r); err != nil {
			return claimed, err
		}
	}
	return claimed, nil
}

// claim reserves r for this worker: it counts the attempt and moves
// next_attempt behind the lease, if nobody changed r since it was read. If
// the worker dies, r is due again once the lease is over.
func (o *Outbox) claim(ctx context.Context, r *row) (bool, error) {
	now := o.now()
	n, err := o.cfg.Store.Update(ctx, Table, ablage.Row{
		"attempts":     ablage.Incr(1),
		"next_attempt": now.Add(o.cfg.Lease),
		"version":      ablage.Incr(1),
		"updated_at":   now,
	}, ablage.And(ablage.Eq("id", r.ID), ablage.Eq("version", r.Version), ablage.Eq("state", string(Pending))))
	if err != nil {
		return false, fmt.Errorf("outbox: claim %s: %w", r.ID, err)
	}
	if n == 0 {
		return false, nil
	}
	r.Attempts++
	r.Version++
	return true, nil
}

func (o *Outbox) decode(r row) (bote.Message, error) {
	data := r.Payload
	if r.Sealed {
		if o.cfg.Box == nil {
			return bote.Message{}, errors.New("outbox: the message is stored sealed but Config.Box is not set")
		}
		var err error
		if data, err = o.cfg.Box.OpenString(r.Payload, sealName(r.ID)); err != nil {
			return bote.Message{}, fmt.Errorf("outbox: open message: %w", err)
		}
	}
	var m bote.Message
	if err := json.Unmarshal([]byte(data), &m); err != nil {
		return bote.Message{}, fmt.Errorf("outbox: read message: %w", err)
	}
	return m, nil
}

// deliver sends a claimed message and records the outcome. It returns an
// error only if the outcome could not be stored.
func (o *Outbox) deliver(ctx context.Context, r row) error {
	m, err := o.decode(r)
	if err == nil {
		sctx, cancel := context.WithTimeout(ctx, o.cfg.SendTimeout)
		err = o.cfg.Sender.Send(sctx, m)
		cancel()
		if err != nil && ctx.Err() != nil {
			// Stopping, not failing: leave the message to the next run
			// without counting the attempt.
			_, uerr := o.cfg.Store.Update(context.WithoutCancel(ctx), Table, ablage.Row{
				"attempts": ablage.Incr(-1), "next_attempt": o.now(), "version": ablage.Incr(1),
			}, ablage.And(ablage.Eq("id", r.ID), ablage.Eq("version", r.Version)))
			return uerr
		}
	}
	now := o.now()
	set := ablage.Row{"version": ablage.Incr(1), "updated_at": now}
	switch {
	case err == nil:
		set["state"], set["sent_at"], set["last_error"] = string(Sent), now, ""
	case bote.IsPermanent(err) || r.Attempts >= o.cfg.MaxAttempts:
		set["state"], set["last_error"] = string(Failed), errText(err)
	default:
		set["next_attempt"], set["last_error"] = now.Add(o.cfg.Backoff(r.Attempts)), errText(err)
	}
	// The version check: if the lease ran out and another worker took the
	// message meanwhile, its outcome counts, not this one.
	n, uerr := o.cfg.Store.Update(context.WithoutCancel(ctx), Table, set,
		ablage.And(ablage.Eq("id", r.ID), ablage.Eq("version", r.Version)))
	if uerr != nil {
		return fmt.Errorf("outbox: record outcome of %s: %w", r.ID, uerr)
	}
	if n == 1 && set["state"] == string(Failed) && o.cfg.OnFailed != nil {
		r.State, r.LastError, r.UpdatedAt = string(Failed), errText(err), now
		o.cfg.OnFailed(ctx, r.entry(), err)
	}
	return nil
}

// errText is the error as stored in last_error, cut to a sane length.
func errText(err error) string {
	s := err.Error()
	if len(s) > 2000 {
		s = s[:2000] + "…"
	}
	return s
}
