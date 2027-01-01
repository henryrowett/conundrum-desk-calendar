package main

import (
	"context"
	"countdown/rounds"
	"countdown/sms"
	"log"
	"strconv"
	"time"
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

	// the variables of the whatsapp template, in order
	now := time.Now()
	params := []string{
		now.Format("02/01/2006"),
		strconv.Itoa(now.YearDay()),
		letters.Today,
		numbers.Today,
		conundrum.Today,
		letters.Yesterday,
		numbers.Yesterday,
		conundrum.Yesterday,
	}

	// send whatsapp messages
	w := sms.WhatsApp{}
	err := w.Send(ctx, params)
	if err != nil {
		log.Fatal(err.Error())
	}
}
