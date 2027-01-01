package rounds

import "time"

// mock time.Now() so we can override in tests
var timeNowF = time.Now()

const (
	lettersRound   = "letter"
	numbersRound   = "number"
	conundrumRound = "conundrum"
)

type round interface {
	Generate() Result
}

type Result struct {
	Round     string
	Today     string
	Yesterday string
}
