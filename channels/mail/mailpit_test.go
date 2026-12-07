package mail_test

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ownlabs-dev/ablage/memstore"
	"github.com/ownlabs-dev/bote"
	"github.com/ownlabs-dev/bote/channels/mail"
	"github.com/ownlabs-dev/bote/outbox"
)

// mailpitEnv holds "<smtp host:port>,<http base URL>" of a Mailpit, see
// scripts/test-services.sh. Without it the test skips.
const mailpitEnv = "BOTE_TEST_MAILPIT"

// The whole way: outbox → gateway → mail channel → a real SMTP server, and
// the message read back from the server's API.
func TestMailpitThroughOutbox(t *testing.T) {
	v := os.Getenv(mailpitEnv)
	if v == "" {
		t.Skip(mailpitEnv + " not set")
	}
	smtpAddr, api, _ := strings.Cut(v, ",")
	host, portStr, err := net.SplitHostPort(smtpAddr)
	if err != nil {
		t.Fatal(err)
	}
	port, _ := strconv.Atoi(portStr)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	ch, err := mail.New(mail.Config{Host: host, Port: port, Security: mail.NoTLS, From: "bote test <bote@example.com>"})
	if err != nil {
		t.Fatal(err)
	}
	gw, err := bote.New(bote.Config{Channels: []bote.Channel{ch}})
	if err != nil {
		t.Fatal(err)
	}
	store := memstore.New()
	ob, err := outbox.New(outbox.Config{Store: store, Sender: gw})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	subject := "bote e2e " + time.Now().Format(time.RFC3339Nano)
	id, err := ob.Enqueue(ctx, bote.Message{
		To:          []string{"ada@example.com"},
		Subject:     subject,
		Text:        "plain body",
		HTML:        "<p>html body</p>",
		Attachments: []bote.Attachment{{Name: "a.txt", Data: []byte("attached")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := ob.Process(ctx); err != nil || n != 1 {
		t.Fatalf("Process = %d, %v", n, err)
	}
	e, err := ob.Get(ctx, id)
	if err != nil || e.State != outbox.Sent {
		t.Fatalf("entry %+v, %v", e, err)
	}

	var found struct {
		Messages []struct {
			ID        string `json:"ID"`
			MessageID string `json:"MessageID"`
			Subject   string `json:"Subject"`
			To        []struct {
				Address string `json:"Address"`
			} `json:"To"`
			Attachments int `json:"Attachments"`
		} `json:"messages"`
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", api+"/api/v1/search?query="+url.QueryEscape(`subject:"`+subject+`"`), nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(&found); err != nil {
		t.Fatal(err)
	}
	if len(found.Messages) != 1 {
		t.Fatalf("Mailpit has %d messages with the subject", len(found.Messages))
	}
	got := found.Messages[0]
	if got.MessageID != id+"@example.com" || got.To[0].Address != "ada@example.com" || got.Attachments != 1 {
		t.Fatalf("Mailpit got %+v", got)
	}
}
