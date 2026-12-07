// Package mail is a bote channel that sends e-mail over SMTP. The SMTP
// conversation itself is github.com/wneessen/go-mail; this package turns a
// bote.Message into a mail, takes the password from a bote.Secret, and sorts
// errors into permanent ones (the server refused the mailbox) and those
// worth another try (the server is busy or unreachable).
//
//	ch, err := mail.New(mail.Config{
//		Host:     "smtp.example.com", // port 587 with STARTTLS
//		Username: "app@example.com",
//		Password: bote.Sealed(box, sealedPassword, "smtp-password"),
//		From:     "Example <app@example.com>",
//	})
//	err = ch.Send(ctx, bote.Message{To: []string{"ada@example.com"}, Subject: "Hi", Text: "Hello"})
//
// Every Send opens its own connection and closes it afterwards, so a
// changed password is used at once and no connection sits idle. That suits
// the mail an app sends (sign-up, reset links, notifications); for large
// volumes, put the Outbox in front, which sends one message after the other.
package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	netmail "net/mail"
	"strings"
	"time"

	"github.com/ownlabs-dev/bote"
	gomail "github.com/wneessen/go-mail"
)

// Security is how the connection to the server is protected.
type Security int

const (
	// StartTLS connects unencrypted and switches to TLS with STARTTLS
	// before anything else is sent; a server that does not offer it is an
	// error. The default, usually on port 587.
	StartTLS Security = iota
	// ImplicitTLS speaks TLS from the start, usually on port 465.
	ImplicitTLS
	// NoTLS sends everything unencrypted. Only for a server on the same
	// machine or a test server such as Mailpit; it cannot be combined with
	// a Username.
	NoTLS
)

func (s Security) String() string {
	switch s {
	case StartTLS:
		return "starttls"
	case ImplicitTLS:
		return "tls"
	case NoTLS:
		return "none"
	}
	return fmt.Sprintf("Security(%d)", int(s))
}

// Config configures the mail channel. Host is required, and From unless
// every message sets its own.
type Config struct {
	// Name of the channel in a Gateway. Default "mail".
	Name string
	// Host is the SMTP server, e.g. "smtp.example.com".
	Host string
	// Port of the server. Default 587, or 465 with ImplicitTLS.
	Port     int
	Security Security
	// TLSConfig for StartTLS and ImplicitTLS, e.g. with RootCAs for a
	// server with a private certificate. Default: the system's roots, with
	// Host as the server name.
	TLSConfig *tls.Config

	// Username and Password sign in at the server; leave Username empty
	// for a server that does not ask (e.g. a local relay). The mechanism
	// (PLAIN, LOGIN, CRAM-MD5, SCRAM) is chosen from what the server
	// offers.
	Username string
	Password bote.Secret

	// From is the sender of messages without one, e.g.
	// "Example <app@example.com>".
	From string
	// HELO is the name the channel gives itself to the server. Default
	// "localhost"; some servers want the app's host name.
	HELO string
	// Timeout for connecting and for each step with the server.
	// Default 30 seconds. A deadline on the context of Send applies too.
	Timeout time.Duration
}

// String describes the configuration without the password.
func (c Config) String() string {
	return fmt.Sprintf("mail.Config{Host: %q, Port: %d, Security: %s, Username: %q, From: %q}", c.Host, c.Port, c.Security, c.Username, c.From)
}

// GoString is String, so %#v does not print the password either.
func (c Config) GoString() string { return c.String() }

// Channel sends messages by SMTP. It is safe for concurrent use.
type Channel struct {
	cfg  Config
	from *netmail.Address
}

// New checks the configuration and returns the channel. It does not
// connect; the first Send does.
func New(cfg Config) (*Channel, error) {
	if cfg.Name == "" {
		cfg.Name = "mail"
	}
	if cfg.Host == "" {
		return nil, errors.New("mail: Config.Host is required")
	}
	switch cfg.Security {
	case StartTLS, NoTLS:
		if cfg.Port == 0 {
			cfg.Port = 587
		}
	case ImplicitTLS:
		if cfg.Port == 0 {
			cfg.Port = 465
		}
	default:
		return nil, fmt.Errorf("mail: unknown Config.Security %d", int(cfg.Security))
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return nil, fmt.Errorf("mail: Config.Port %d is not a port", cfg.Port)
	}
	if cfg.Security == NoTLS && cfg.Username != "" {
		return nil, errors.New("mail: a Username needs an encrypted connection; NoTLS would send the password in the clear")
	}
	if cfg.Username != "" && cfg.Password == nil {
		return nil, errors.New("mail: Config.Username is set but Config.Password is not")
	}
	if cfg.HELO == "" {
		cfg.HELO = "localhost"
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}
	c := &Channel{cfg: cfg}
	if cfg.From != "" {
		a, err := netmail.ParseAddress(cfg.From)
		if err != nil {
			return nil, fmt.Errorf("mail: Config.From %q is not an address: %w", cfg.From, err)
		}
		c.from = a
	}
	return c, nil
}

// Name returns Config.Name, "mail" by default.
func (c *Channel) Name() string { return c.cfg.Name }

// headers bote.Message sets through its own fields; Message.Headers must
// not set them.
var reserved = map[string]bool{
	"from": true, "to": true, "cc": true, "bcc": true, "reply-to": true,
	"subject": true, "message-id": true, "date": true, "mime-version": true,
	"content-type": true, "content-transfer-encoding": true, "sender": true,
	"return-path": true,
}

// Validate checks m for this channel: Message.Validate, a sender (in m or
// Config.From), and that every address is an e-mail address.
func (c *Channel) Validate(m bote.Message) error {
	if err := m.Validate(); err != nil {
		return err
	}
	if m.From == "" && c.from == nil {
		return bote.Invalid("the message has no sender and the mail channel has no default")
	}
	if m.From != "" {
		if _, err := netmail.ParseAddress(m.From); err != nil {
			return bote.Invalid(fmt.Sprintf("sender %q is not an e-mail address", m.From))
		}
	}
	for _, r := range m.Recipients() {
		if _, err := netmail.ParseAddress(r); err != nil {
			return bote.Invalid(fmt.Sprintf("recipient %q is not an e-mail address", r))
		}
	}
	if m.ReplyTo != "" {
		if _, err := netmail.ParseAddress(m.ReplyTo); err != nil {
			return bote.Invalid(fmt.Sprintf("reply-to %q is not an e-mail address", m.ReplyTo))
		}
	}
	if strings.ContainsAny(m.ID, "<> \t") {
		return bote.Invalid("the message id contains <, > or spaces")
	}
	for k := range m.Headers {
		if reserved[strings.ToLower(k)] {
			return bote.Invalid(fmt.Sprintf("header %q is set from the message's own fields", k))
		}
	}
	return nil
}

// Send delivers m to the server. Errors the server gives for good (a 5xx
// reply, e.g. an unknown mailbox) and invalid messages are permanent (see
// bote.IsPermanent); connection problems and 4xx replies are not.
func (c *Channel) Send(ctx context.Context, m bote.Message) error {
	if err := c.Validate(m); err != nil {
		return err
	}
	msg, err := c.build(m)
	if err != nil {
		return bote.Permanent(fmt.Errorf("mail: %w", err))
	}
	client, err := c.client(ctx)
	if err != nil {
		return err
	}
	if err := client.DialAndSendWithContext(ctx, msg); err != nil {
		return classify(err)
	}
	return nil
}

func (c *Channel) client(ctx context.Context) (*gomail.Client, error) {
	opts := []gomail.Option{
		gomail.WithPort(c.cfg.Port),
		gomail.WithTimeout(c.cfg.Timeout),
		gomail.WithHELO(c.cfg.HELO),
	}
	tlsConfig := c.cfg.TLSConfig
	if tlsConfig == nil {
		tlsConfig = &tls.Config{ServerName: c.cfg.Host, MinVersion: tls.VersionTLS12}
	}
	switch c.cfg.Security {
	case StartTLS:
		opts = append(opts, gomail.WithTLSPolicy(gomail.TLSMandatory), gomail.WithTLSConfig(tlsConfig))
	case ImplicitTLS:
		opts = append(opts, gomail.WithSSL(), gomail.WithTLSConfig(tlsConfig))
	case NoTLS:
		opts = append(opts, gomail.WithTLSPolicy(gomail.NoTLS))
	}
	if c.cfg.Username != "" {
		pw, err := c.cfg.Password.Reveal(ctx)
		if err != nil {
			// The configuration is wrong (key or name); it may be fixed
			// while the message waits, so this is not permanent.
			return nil, fmt.Errorf("mail: password: %w", err)
		}
		opts = append(opts,
			gomail.WithSMTPAuth(gomail.SMTPAuthAutoDiscover),
			gomail.WithUsername(c.cfg.Username),
			gomail.WithPassword(pw),
		)
	}
	client, err := gomail.NewClient(c.cfg.Host, opts...)
	if err != nil {
		return nil, bote.Permanent(fmt.Errorf("mail: %w", err))
	}
	return client, nil
}

func (c *Channel) build(m bote.Message) (*gomail.Msg, error) {
	msg := gomail.NewMsg(gomail.WithNoDefaultUserAgent())
	from := m.From
	if from == "" {
		from = c.from.String()
	}
	if err := msg.From(from); err != nil {
		return nil, err
	}
	if len(m.To) > 0 {
		if err := msg.To(m.To...); err != nil {
			return nil, err
		}
	}
	if len(m.Cc) > 0 {
		if err := msg.Cc(m.Cc...); err != nil {
			return nil, err
		}
	}
	if len(m.Bcc) > 0 {
		if err := msg.Bcc(m.Bcc...); err != nil {
			return nil, err
		}
	}
	if m.ReplyTo != "" {
		if err := msg.ReplyTo(m.ReplyTo); err != nil {
			return nil, err
		}
	}
	msg.Subject(m.Subject)
	msg.SetDate()
	if m.ID != "" {
		msg.SetMessageIDWithValue(messageID(m.ID, from))
	} else {
		msg.SetMessageID()
	}
	for k, v := range m.Headers {
		msg.SetGenHeader(gomail.Header(k), v)
	}
	switch {
	case m.Text != "" && m.HTML != "":
		msg.SetBodyString(gomail.TypeTextPlain, m.Text)
		msg.AddAlternativeString(gomail.TypeTextHTML, m.HTML)
	case m.HTML != "":
		msg.SetBodyString(gomail.TypeTextHTML, m.HTML)
	default:
		msg.SetBodyString(gomail.TypeTextPlain, m.Text)
	}
	for _, a := range m.Attachments {
		var opts []gomail.FileOption
		if a.ContentType != "" {
			opts = append(opts, gomail.WithFileContentType(gomail.ContentType(a.ContentType)))
		}
		name := a.Name
		if a.ContentID != "" {
			if name == "" {
				name = a.ContentID
			}
			opts = append(opts, gomail.WithFileContentID(a.ContentID))
			if err := msg.EmbedReader(name, bytes.NewReader(a.Data), opts...); err != nil {
				return nil, err
			}
			continue
		}
		if err := msg.AttachReader(name, bytes.NewReader(a.Data), opts...); err != nil {
			return nil, err
		}
	}
	return msg, nil
}

// messageID makes the Message-ID for a message with an id: the id at the
// sender's domain, so the same message sent again carries the same
// Message-ID and receivers can tell.
func messageID(id, from string) string {
	if strings.Contains(id, "@") {
		return id
	}
	domain := "bote.invalid"
	if a, err := netmail.ParseAddress(from); err == nil {
		if i := strings.LastIndexByte(a.Address, '@'); i >= 0 {
			domain = a.Address[i+1:]
		}
	}
	return id + "@" + domain
}

// classify marks errors that trying again will not fix as permanent: 5xx
// replies and messages go-mail cannot turn into SMTP commands. Everything
// else (the server is unreachable, a 4xx reply, a dropped connection, a
// refused sign-in that an admin may fix) is left to be retried.
func classify(err error) error {
	err = fmt.Errorf("mail: %w", err)
	var se *gomail.SendError
	if !errors.As(err, &se) || se.IsTemp() {
		return err
	}
	if se.ErrorCode() >= 500 {
		return bote.Permanent(err)
	}
	switch se.Reason {
	case gomail.ErrGetSender, gomail.ErrGetRcpts, gomail.ErrNoUnencoded:
		return bote.Permanent(err)
	}
	return err
}
