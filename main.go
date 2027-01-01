package main

import (
	"context"
	"countdown/rounds"
	"countdown/sms"
	"fmt"
	"log"
)

func main() {
	ctx := context.Background()

	// generate the letters and numbers rounds
	l := rounds.Letters{}
	letters := l.Generate()

	// generate the numbers round
	n := rounds.Numbers{}
	numbers := n.Generate()

	// generate the conundrum
	c := rounds.Conundrum{}
	conundrum := c.Generate()

	// format today and yesterday's puzzles
	body := fmt.Sprintf("%s%s\n%s", rounds.Title(), rounds.TodayString(letters, numbers, conundrum), rounds.YesterdayString(letters, numbers, conundrum))

	// send sms messages
	a := sms.AWS{}
	err := a.Send(ctx, body)
	if err != nil {
		log.Fatal(err.Error())
	}
}
