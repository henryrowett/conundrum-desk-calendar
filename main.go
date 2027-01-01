package main

import (
	"context"
	"countdown/rounds"
	"countdown/sms"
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

	// send today's puzzles and yesterday's answers,
	// swap for &sms.WhatsApp{} to send via whatsapp
	var s sms.SMS = &sms.AWS{}
	err := s.Send(ctx, letters, numbers, conundrum)
	if err != nil {
		log.Fatal(err.Error())
	}
}
