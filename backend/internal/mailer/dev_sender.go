package mailer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
)

var ErrDevSenderInProduction = errors.New("dev email sender cannot be used in production")

var (
	_ Sender = (*DevSender)(nil)
	_ Sender = (*MemorySender)(nil)
)

// DevSender writes email contents to a local output stream for development inspection.
// It refuses to run in production so OTP codes never appear in production logs.
type DevSender struct {
	mu           sync.Mutex
	out          io.Writer
	isProduction bool
}

func NewDevSender(isProduction bool, out io.Writer) (*DevSender, error) {
	if isProduction {
		return nil, ErrDevSenderInProduction
	}
	if out == nil {
		out = os.Stdout
	}
	return &DevSender{
		out:          out,
		isProduction: false,
	}, nil
}

func (s *DevSender) Send(ctx context.Context, msg Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.isProduction {
		return ErrDevSenderInProduction
	}
	if err := msg.Validate(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := fmt.Fprintf(s.out, "[DEV EMAIL] to=%s subject=%q\n%s\n", msg.To, msg.Subject, msg.Body)
	return err
}

// MemorySender stores sent messages in memory for deterministic automated tests.
type MemorySender struct {
	mu       sync.Mutex
	messages []Message
}

func NewMemorySender() *MemorySender {
	return &MemorySender{}
}

func (s *MemorySender) Send(ctx context.Context, msg Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := msg.Validate(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.messages = append(s.messages, msg)
	return nil
}

func (s *MemorySender) Messages() []Message {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]Message(nil), s.messages...)
}