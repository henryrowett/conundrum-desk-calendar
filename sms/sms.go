package sms

import "context"

type SMS interface {
	Send(ctx context.Context, body string) error
}
