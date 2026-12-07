package mail_test

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ownlabs-dev/bote"
	"github.com/ownlabs-dev/bote/channels/mail"
	"github.com/ownlabs-dev/bote/internal/smtptest"
	"github.com/ownlabs-dev/panzerschrank"
)

func msg() bote.Message {
	return bote.Message{
		ID:      "01abc",
		To:      []string{"Ada <ada@example.com>"},
		Cc:      []string{"cc@example.com"},
		Bcc:     []string{"hidden@example.com"},
		ReplyTo: "help@example.com",
		Subject: "Grüße",
		Text:    "Hello Ada",
		HTML:    "<p>Hello <b>Ada</b></p>",
		Headers: map[string]string{"List-Unsubscribe": "<mailto:unsub@example.com>"},
		Attachments: []bote.Attachment{
			{Name: "notes.txt", ContentType: "text/plain", Data: []byte("attached text")},
		},
	}
}

func channel(t *testing.T, s *smtptest.Server, change func(*mail.Config)) *mail.Channel {
	t.Helper()
	cfg := mail.Config{
		Host:      s.Host,
		Port:      s.Port,
		TLSConfig: &tls.Config{RootCAs: s.RootCAs, ServerName: s.Host},
		From:      "Example <app@example.com>",
		Timeout:   5 * time.Second,
	}
	if change != nil {
		change(&cfg)
	}
	c, err := mail.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestSendStartTLSWithSealedPassword(t *testing.T) {
	ctx := context.Background()
	pw := rand.Text() // random per run: no credential-like literal in the repository
	s := smtptest.Start(t, smtptest.Options{StartTLS: true, Username: "app", Password: pw})
	box, _ := panzerschrank.New(panzerschrank.GenerateKey())
	c := channel(t, s, func(cfg *mail.Config) {
		cfg.Username = "app"
		cfg.Password = bote.Sealed(box, box.SealString(pw, "smtp"), "smtp")
	})
	if err := c.Send(ctx, msg()); err != nil {
		t.Fatal(err)
	}
	got := s.Mails()
	if len(got) != 1 {
		t.Fatalf("server got %d mails", len(got))
	}
	m := got[0]
	if m.User != "app" || m.From != "app@example.com" {
		t.Fatalf("user %q from %q", m.User, m.From)
	}
	if strings.Join(m.To, ",") != "ada@example.com,cc@example.com,hidden@example.com" {
		t.Fatalf("envelope recipients %v", m.To)
	}
	for _, want := range []string{
		"Message-ID: <01abc@example.com>",
		"Reply-To: <help@example.com>",
		"List-Unsubscribe: <mailto:unsub@example.com>",
		"multipart/alternative",
		"notes.txt",
	} {
		if !strings.Contains(m.Data, want) {
			t.Errorf("mail lacks %q:\n%s", want, m.Data)
		}
	}
	if strings.Contains(m.Data, "hidden@example.com") {
		t.Error("Bcc shows up in the mail")
	}
}

func TestImplicitTLS(t *testing.T) {
	s := smtptest.Start(t, smtptest.Options{ImplicitTLS: true})
	c := channel(t, s, func(cfg *mail.Config) { cfg.Security = mail.ImplicitTLS })
	if err := c.Send(context.Background(), msg()); err != nil {
		t.Fatal(err)
	}
	if len(s.Mails()) != 1 {
		t.Fatal("not delivered")
	}
}

func TestStartTLSRequired(t *testing.T) {
	s := smtptest.Start(t, smtptest.Options{}) // no STARTTLS offered
	c := channel(t, s, nil)
	err := c.Send(context.Background(), msg())
	if err == nil {
		t.Fatal("sent without encryption")
	}
	if len(s.Mails()) != 0 {
		t.Fatal("server got the mail")
	}
}

func TestNoTLS(t *testing.T) {
	s := smtptest.Start(t, smtptest.Options{})
	c := channel(t, s, func(cfg *mail.Config) { cfg.Security = mail.NoTLS })
	if err := c.Send(context.Background(), msg()); err != nil {
		t.Fatal(err)
	}
	if _, err := mail.New(mail.Config{Host: "x", Security: mail.NoTLS, Username: "u", Password: bote.Plain("p")}); err == nil {
		t.Fatal("NoTLS with a password must be refused")
	}
}

func TestErrorsAreClassified(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		opts      smtptest.Options
		wrongPw   bool
		permanent bool
	}{
		"unknown mailbox": {opts: smtptest.Options{StartTLS: true, RcptReply: func(string) string { return "550 5.1.1 no such user" }}, permanent: true},
		"greylisted":      {opts: smtptest.Options{StartTLS: true, RcptReply: func(string) string { return "451 4.7.1 try again later" }}},
		"data rejected":   {opts: smtptest.Options{StartTLS: true, DataReply: "554 5.6.0 spam"}, permanent: true},
		"data deferred":   {opts: smtptest.Options{StartTLS: true, DataReply: "452 4.3.1 out of space"}},
		"wrong password":  {opts: smtptest.Options{StartTLS: true, Username: "app", Password: rand.Text()}, wrongPw: true},
	} {
		t.Run(name, func(t *testing.T) {
			s := smtptest.Start(t, tc.opts)
			wrong := rand.Text()
			c := channel(t, s, func(cfg *mail.Config) {
				if tc.wrongPw {
					cfg.Username, cfg.Password = "app", bote.Plain(wrong)
				}
			})
			err := c.Send(ctx, msg())
			if err == nil {
				t.Fatal("no error")
			}
			if bote.IsPermanent(err) != tc.permanent {
				t.Fatalf("IsPermanent(%v) = %v, want %v", err, !tc.permanent, tc.permanent)
			}
			if strings.Contains(err.Error(), wrong) {
				t.Fatalf("error shows the password: %v", err)
			}
		})
	}
}

func TestUnreachableIsTemporary(t *testing.T) {
	c, err := mail.New(mail.Config{Host: "127.0.0.1", Port: 1, From: "a@example.com", Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	err = c.Send(context.Background(), msg())
	if err == nil || bote.IsPermanent(err) {
		t.Fatalf("unreachable server: %v, want a temporary error", err)
	}
}

func TestValidate(t *testing.T) {
	c, err := mail.New(mail.Config{Host: "localhost"})
	if err != nil {
		t.Fatal(err)
	}
	m := msg()
	if err := c.Validate(m); err == nil {
		t.Fatal("no sender anywhere should be invalid")
	}
	m.From = "app@example.com"
	if err := c.Validate(m); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*bote.Message){
		"bad recipient": func(m *bote.Message) { m.To = []string{"not an address"} },
		"bad from":      func(m *bote.Message) { m.From = "nope" },
		"reserved hdr":  func(m *bote.Message) { m.Headers = map[string]string{"Bcc": "x@example.com"} },
		"bad id":        func(m *bote.Message) { m.ID = "<a b>" },
	} {
		mm := m.Clone()
		change(&mm)
		err := c.Validate(mm)
		if !errors.Is(err, bote.ErrInvalidMessage) || !bote.IsPermanent(err) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestConfigHidesPassword(t *testing.T) {
	pw := rand.Text()
	cfg := mail.Config{Host: "h", Username: "u", Password: bote.Plain(pw)}
	for _, f := range []string{"%v", "%+v", "%#v", "%s"} {
		if out := fmt.Sprintf(f, cfg); strings.Contains(out, pw) {
			t.Fatalf("%s prints the password: %s", f, out)
		}
	}
}

func TestNew(t *testing.T) {
	for name, cfg := range map[string]mail.Config{
		"no host":      {},
		"bad port":     {Host: "h", Port: 70000},
		"user no pw":   {Host: "h", Username: "u"},
		"bad from":     {Host: "h", From: "nope"},
		"bad security": {Host: "h", Security: 9},
	} {
		if _, err := mail.New(cfg); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	c, err := mail.New(mail.Config{Host: "h"})
	if err != nil || c.Name() != "mail" {
		t.Fatalf("defaults: %v %v", c, err)
	}
}
