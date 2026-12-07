package bote_test

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/ownlabs-dev/bote"
	"github.com/ownlabs-dev/bote/channels/capture"
	"github.com/ownlabs-dev/panzerschrank"
)

func msg() bote.Message {
	return bote.Message{To: []string{"ada@example.com"}, Subject: "Hi", Text: "Hello"}
}

func TestValidate(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*bote.Message)
		ok     bool
	}{
		"ok":                 {func(*bote.Message) {}, true},
		"no recipient":       {func(m *bote.Message) { m.To = nil }, false},
		"bcc only":           {func(m *bote.Message) { m.To, m.Bcc = nil, []string{"x@example.com"} }, true},
		"empty recipient":    {func(m *bote.Message) { m.To = []string{" "} }, false},
		"no content":         {func(m *bote.Message) { m.Subject, m.Text = "", "" }, false},
		"html only":          {func(m *bote.Message) { m.Subject, m.Text, m.HTML = "", "", "<p>x</p>" }, true},
		"subject injection":  {func(m *bote.Message) { m.Subject = "Hi\r\nBcc: evil@example.com" }, false},
		"recipient newline":  {func(m *bote.Message) { m.To = []string{"a@example.com\nBcc: b@example.com"} }, false},
		"from newline":       {func(m *bote.Message) { m.From = "a@example.com\n" }, false},
		"header value break": {func(m *bote.Message) { m.Headers = map[string]string{"X-A": "1\r\nX-B: 2"} }, false},
		"header name colon":  {func(m *bote.Message) { m.Headers = map[string]string{"X-A:": "1"} }, false},
		"header ok":          {func(m *bote.Message) { m.Headers = map[string]string{"List-Unsubscribe": "<mailto:u@example.com>"} }, true},
		"attachment no name": {func(m *bote.Message) { m.Attachments = []bote.Attachment{{Data: []byte("x")}} }, false},
	} {
		t.Run(name, func(t *testing.T) {
			m := msg()
			tc.change(&m)
			err := m.Validate()
			if (err == nil) != tc.ok {
				t.Fatalf("Validate = %v, want ok=%v", err, tc.ok)
			}
			if err != nil && (!errors.Is(err, bote.ErrInvalidMessage) || !bote.IsPermanent(err)) {
				t.Fatalf("error %v should be ErrInvalidMessage and permanent", err)
			}
		})
	}
}

func TestPermanent(t *testing.T) {
	base := errors.New("mailbox unknown")
	p := bote.Permanent(base)
	if !bote.IsPermanent(p) || !errors.Is(p, base) {
		t.Fatal("Permanent should be permanent and wrap")
	}
	if !bote.IsPermanent(fmt.Errorf("send: %w", p)) {
		t.Fatal("wrapped permanent error should stay permanent")
	}
	if bote.IsPermanent(base) || bote.Permanent(nil) != nil {
		t.Fatal("plain errors are not permanent; Permanent(nil) is nil")
	}
	if bote.IsPermanent(bote.Permanent(fmt.Errorf("x: %w", context.Canceled))) {
		t.Fatal("a canceled context is never permanent")
	}
}

func TestGatewayRoutes(t *testing.T) {
	ctx := context.Background()
	mail, sms := capture.New("mail"), capture.New("sms")
	gw, err := bote.New(bote.Config{Channels: []bote.Channel{mail, sms}})
	if err != nil {
		t.Fatal(err)
	}
	if err := gw.Send(ctx, msg()); err != nil {
		t.Fatal(err)
	}
	m := msg()
	m.Channel = "sms"
	if err := gw.Send(ctx, m); err != nil {
		t.Fatal(err)
	}
	if len(mail.Messages()) != 1 || len(sms.Messages()) != 1 {
		t.Fatalf("mail %d, sms %d, want 1 and 1", len(mail.Messages()), len(sms.Messages()))
	}
	m.Channel = "pigeon"
	err = gw.Send(ctx, m)
	if !errors.Is(err, bote.ErrUnknownChannel) || !bote.IsPermanent(err) {
		t.Fatalf("unknown channel: %v", err)
	}
	if got := gw.Channels(); strings.Join(got, ",") != "mail,sms" {
		t.Fatalf("Channels = %v", got)
	}
}

func TestGatewayConfig(t *testing.T) {
	if _, err := bote.New(bote.Config{}); err == nil {
		t.Fatal("no channels should fail")
	}
	a, b := capture.New("x"), capture.New("x")
	if _, err := bote.New(bote.Config{Channels: []bote.Channel{a, b}}); err == nil {
		t.Fatal("duplicate names should fail")
	}
	if _, err := bote.New(bote.Config{Channels: []bote.Channel{a}, Default: "y"}); err == nil {
		t.Fatal("unknown default should fail")
	}
}

func TestGatewayHooks(t *testing.T) {
	ctx := context.Background()
	c := capture.New("mail")
	var after []error
	gw, err := bote.New(bote.Config{
		Channels: []bote.Channel{c},
		Hooks: bote.Hooks{
			BeforeSend: func(_ context.Context, m *bote.Message) error {
				m.Text += "\n-- \nExample"
				m.To[0] = "redirected@example.com"
				return nil
			},
			AfterSend: func(_ context.Context, _ bote.Message, err error) { after = append(after, err) },
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	refused := bote.Permanent(errors.New("on the block list"))
	gw.AddHooks(bote.Hooks{BeforeSend: func(_ context.Context, m *bote.Message) error {
		if m.Tags["block"] == "yes" {
			return refused
		}
		return nil
	}})

	orig := msg()
	if err := gw.Send(ctx, orig); err != nil {
		t.Fatal(err)
	}
	if orig.To[0] != "ada@example.com" {
		t.Fatal("hooks must not change the caller's message")
	}
	got, _ := c.Last()
	if got.To[0] != "redirected@example.com" || !strings.HasSuffix(got.Text, "Example") {
		t.Fatalf("hook changes missing: %+v", got)
	}

	blocked := msg()
	blocked.Tags = map[string]string{"block": "yes"}
	if err := gw.Send(ctx, blocked); err != refused {
		t.Fatalf("BeforeSend error should be returned as is, got %v", err)
	}
	if len(c.Messages()) != 1 {
		t.Fatal("refused message was sent")
	}

	c.Fail(errors.New("busy"))
	if err := gw.Send(ctx, msg()); err == nil {
		t.Fatal("channel error should be returned")
	}
	if len(after) != 2 || after[0] != nil || after[1] == nil {
		t.Fatalf("AfterSend saw %v, want [nil, busy]", after)
	}
}

func TestSecrets(t *testing.T) {
	ctx := context.Background()
	box, err := panzerschrank.New(panzerschrank.GenerateKey())
	if err != nil {
		t.Fatal(err)
	}
	pw := rand.Text() // random per run: no credential-like literal in the repository
	sealed := box.SealString(pw, "smtp-password")
	for name, s := range map[string]bote.Secret{
		"plain":  bote.Plain(pw),
		"sealed": bote.Sealed(box, sealed, "smtp-password"),
		"func":   bote.SecretFunc(func(context.Context) (string, error) { return pw, nil }),
	} {
		v, err := s.Reveal(ctx)
		if err != nil || v != pw {
			t.Fatalf("%s: Reveal = %q, %v", name, v, err)
		}
		for _, f := range []string{"%v", "%+v", "%#v", "%s"} {
			if out := fmt.Sprintf(f, s); strings.Contains(out, pw) || strings.Contains(out, sealed) {
				t.Fatalf("%s: %s prints the secret: %s", name, f, out)
			}
		}
	}
	_, err = bote.Sealed(box, sealed, "other-name").Reveal(ctx)
	if !errors.Is(err, panzerschrank.ErrDecrypt) || strings.Contains(err.Error(), pw) {
		t.Fatalf("wrong name: %v", err)
	}
	if v, err := bote.Reveal(ctx, nil); v != "" || err != nil {
		t.Fatal("nil secret should reveal empty")
	}
}
