package mail

import (
	"context"
	"time"
)

// MockProvider giả lập gửi mail cho bài test tải: không gọi mạng.
type MockProvider struct {
	delay time.Duration
}

func NewMockProvider(config *MailConfig) (EmailProviderService, error) {
	return &MockProvider{delay: 20 * time.Millisecond}, nil
}

func (p *MockProvider) SendMail(ctx context.Context, email *Email) error {
	select {
	case <-time.After(p.delay):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
