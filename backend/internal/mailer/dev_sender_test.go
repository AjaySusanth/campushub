package mailer

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestDevSender(t *testing.T) {
	if _, err := NewDevSender(true, nil); !errors.Is(err, ErrDevSenderInProduction) {
		t.Fatalf("expected ErrDevSenderInProduction, got %v", err)
	}

	// Defense-in-depth check if constructed directly with isProduction=true
	prodDirect := &DevSender{isProduction: true, out: &bytes.Buffer{}}
	err := prodDirect.Send(context.Background(), Message{To: "a@b.com", Subject: "Hi", Body: "123456"})
	if !errors.Is(err, ErrDevSenderInProduction) {
		t.Fatalf("expected Send to refuse in production, got %v", err)
	}

	var buf bytes.Buffer
	sender, err := NewDevSender(false, &buf)
	if err != nil {
		t.Fatalf("NewDevSender: %v", err)
	}

	msg := Message{To: "alice@ait.edu", Subject: "Verify email", Body: "Your OTP is 482910"}
	if err := sender.Send(context.Background(), msg); err != nil {
		t.Fatalf("Send: %v", err)
	}
	if !strings.Contains(buf.String(), "alice@ait.edu") || !strings.Contains(buf.String(), "482910") {
		t.Fatalf("expected logged email output, got %q", buf.String())
	}
}

func TestMemorySender(t *testing.T) {
	sender := NewMemorySender()

	if err := sender.Send(context.Background(), Message{To: "", Subject: "S", Body: "B"}); !errors.Is(err, ErrEmptyRecipient) {
		t.Fatalf("expected ErrEmptyRecipient, got %v", err)
	}

	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := sender.Send(canceledCtx, Message{To: "a@b.com", Subject: "S", Body: "B"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	msg := Message{To: "alice@ait.edu", Subject: "OTP", Body: "123456"}
	if err := sender.Send(context.Background(), msg); err != nil {
		t.Fatalf("Send: %v", err)
	}

	got := sender.Messages()
	if len(got) != 1 || got[0] != msg {
		t.Fatalf("expected 1 stored message %+v, got %+v", msg, got)
	}
}