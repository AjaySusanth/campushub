package mailer

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrEmptyRecipient = errors.New("email recipient cannot be empty")
	ErrEmptySubject   = errors.New("email subject cannot be empty")
	ErrEmptyBody      = errors.New("email body cannot be empty")
)

// Message represents a plain-text email payload handed to a Sender.
type Message struct {
	To      string
	Subject string
	Body    string
}

func (m Message) Validate() error {
	if strings.TrimSpace(m.To) == "" {
		return ErrEmptyRecipient
	}
	if strings.TrimSpace(m.Subject) == "" {
		return ErrEmptySubject
	}
	if strings.TrimSpace(m.Body) == "" {
		return ErrEmptyBody
	}
	return nil
}

// Sender delivers email messages without coupling callers to a specific provider.
type Sender interface {
	Send(ctx context.Context, msg Message) error
}