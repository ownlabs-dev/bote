package bote

import (
	"context"
	"errors"
	"fmt"

	"github.com/ownlabs-dev/panzerschrank"
)

// Secret is a credential a channel needs, such as an SMTP password or an
// API token. Channels call Reveal each time they connect, so a credential
// that changes (e.g. edited in the app's settings and stored sealed in its
// database) is picked up without a restart, and the plain value is not kept
// in the channel's configuration.
//
// Secrets never print their value: fmt shows "[secret]".
type Secret interface {
	Reveal(ctx context.Context) (string, error)
}

// Plain returns a Secret holding s as is, e.g. from an environment
// variable. Plain("") is a Secret that reveals the empty string.
func Plain(s string) Secret { return plainSecret(s) }

type plainSecret string

func (s plainSecret) Reveal(context.Context) (string, error) { return string(s), nil }
func (plainSecret) String() string                           { return "[secret]" }
func (plainSecret) GoString() string                         { return "[secret]" }

// Sealed returns a Secret that opens sealed, a value from
// panzerschrank's Box.SealString, with box under name each time it is
// revealed. name must be the one it was sealed with (e.g.
// "smtp-password:<account id>"); a wrong key or name gives an error that
// does not contain the secret.
func Sealed(box *panzerschrank.Box, sealed, name string) Secret {
	return sealedSecret{box: box, sealed: sealed, name: name}
}

type sealedSecret struct {
	box    *panzerschrank.Box
	sealed string
	name   string
}

func (s sealedSecret) Reveal(context.Context) (string, error) {
	if s.box == nil {
		return "", errors.New("bote: sealed secret without a key")
	}
	v, err := s.box.OpenString(s.sealed, s.name)
	if err != nil {
		return "", fmt.Errorf("bote: open secret %q: %w", s.name, err)
	}
	return v, nil
}
func (sealedSecret) String() string   { return "[secret]" }
func (sealedSecret) GoString() string { return "[secret]" }

// SecretFunc turns a function into a Secret, e.g. one that reads the
// current value from the app's settings and opens it.
type SecretFunc func(ctx context.Context) (string, error)

// Reveal calls f.
func (f SecretFunc) Reveal(ctx context.Context) (string, error) { return f(ctx) }
func (SecretFunc) String() string                               { return "[secret]" }
func (SecretFunc) GoString() string                             { return "[secret]" }

// Reveal returns s's value, or "" for a nil Secret.
func Reveal(ctx context.Context, s Secret) (string, error) {
	if s == nil {
		return "", nil
	}
	return s.Reveal(ctx)
}
