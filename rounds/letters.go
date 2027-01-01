package rounds

import (
	"countdown/utils"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

type Letters struct{}

func (c *Letters) Generate() Result {
	// generate a pseudo-random seed
	r := rand.New(rand.NewSource(int64(timeNowF.YearDay())))

	// fetch a word from the seeds
	seed := utils.LettersWords[r.Intn(len(utils.LettersWords))]

	// buff out the word to 9 chars and shuffle, re-buffing if the
	// random letters make a word longer than the seed.
	var today string
	for {
		base := seed
		if len(base) != 9 {
			rem := 9 - len(base)
			base = base + randomString(r, rem)
		}

		baseRune := []rune(base)
		// shuffle characters randomly
		r.Shuffle(len(base), func(i, j int) {
			baseRune[i], baseRune[j] = baseRune[j], baseRune[i]
		})

		today = strings.ToUpper(string(baseRune))

		// stop once the random letters don't make a longer word possible,
		// this was previously a flaw with the puzzle.
		if !longerWordExists(today, len(seed)) {
			break
		}
	}

	// add the length of the word as a hint
	todayWithHint := fmt.Sprintf("%s (%d)", today, len(seed))

	// re-seed to fetch yesterday's solution
	r = rand.New(rand.NewSource(int64(timeNowF.Add(-1 * time.Hour * 24).YearDay())))
	y := utils.LettersWords[r.Intn(len(utils.LettersWords))]
	yesterday := strings.ToUpper(y)

	return Result{
		Round:     lettersRound,
		Today:     todayWithHint,
		Yesterday: yesterday,
	}
}

func randomString(r *rand.Rand, len int) string {
	bytes := make([]byte, len)
	for i := 0; i < len; i++ {
		bytes[i] = byte(65 + r.Intn(25)) // a = 65 and z = 65 + 25
	}
	return string(bytes)
}

// longerWordExists reports whether a dictionary word longer
// than length can be made from the given letters
func longerWordExists(letters string, length int) bool {
	var available [26]int
	for _, c := range strings.ToLower(letters) {
		if c >= 'a' && c <= 'z' {
			available[c-'a']++
		}
	}

	for _, w := range utils.Dictionary {
		if len(w) <= length {
			continue
		}
		counts := available
		ok := true
		for _, c := range w {
			if counts[c-'a'] == 0 {
				ok = false
				break
			}
			counts[c-'a']--
		}
		if ok {
			return true
		}
	}
	return false
}
