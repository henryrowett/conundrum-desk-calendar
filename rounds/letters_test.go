package rounds

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
	"time"
)

func TestLettersGenerate(t *testing.T) {
	// rand seed is consistent for testing
	// set the date so the pseudo-random
	// set up
	timeNowF = time.Date(2020, 10, 10, 0, 0, 0, 0, time.UTC)

	// expected result. the first buff of "female" was MCEFLOAEO,
	// which also makes the longer word "coelome", so it's re-buffed
	word := "EJFELMMAG"
	length := 6
	today := fmt.Sprintf("%s (%d)", word, length)
	yesterday := "GENERATE"

	// act
	round := Letters{}
	result := round.Generate()

	// assert
	assert.Equal(t, lettersRound, result.Round)
	assert.Equal(t, today, result.Today)
	assert.Equal(t, yesterday, result.Yesterday)
}

func TestLettersNoLongerWord(t *testing.T) {
	// the seed is the day of the year, so this covers every puzzle
	for d := 0; d < 366; d++ {
		timeNowF = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, d)
		var letters string
		var length int
		fmt.Sscanf((&Letters{}).Generate().Today, "%s (%d)", &letters, &length)
		assert.False(t, longerWordExists(letters, length), timeNowF)
	}

	assert.True(t, longerWordExists("MCEFLOAEO", 6))
}
