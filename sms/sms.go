package sms

import (
	"context"
	"countdown/rounds"
	"fmt"
)

type SMS interface {
	Send(ctx context.Context, letters, numbers, conundrum rounds.Result) error
}

// smsBody formats today's puzzles and yesterday's answers as a text message
func smsBody(letters, numbers, conundrum rounds.Result) string {
	return fmt.Sprintf("%s%s\n%s", rounds.Title(), rounds.TodayString(letters, numbers, conundrum), rounds.YesterdayString(letters, numbers, conundrum))
}
