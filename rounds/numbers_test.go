package rounds

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestNumbersGenerate(t *testing.T) {
	timeNowF = time.Date(2020, 10, 10, 0, 0, 0, 0, time.UTC)

	round := Numbers{}
	result := round.Generate()

	assert.Equal(t, numbersRound, result.Round)
	assert.Equal(t, numbersFor(timeNowF).puzzle(), result.Today)
	assert.Equal(t, numbersFor(timeNowF.AddDate(0, 0, -1)).solution(), result.Yesterday)
	// generation is deterministic
	assert.Equal(t, result, round.Generate())
}

func TestSolve(t *testing.T) {
	steps, ok := solve([]int{100, 75, 3, 2, 1, 1}, 175)
	require.True(t, ok)
	assert.Equal(t, []step{{a: 100, b: 75, op: '+', result: 175}}, steps)

	// a famously hard target that needs all six numbers
	steps, ok = solve([]int{25, 50, 75, 100, 3, 6}, 952)
	require.True(t, ok)
	assertValidSolution(t, []int{25, 50, 75, 100, 3, 6}, 952, steps)

	// (1+1+1)×(1+1+1) is the most that can be made
	_, ok = solve([]int{1, 1, 1, 1, 1, 1}, 10)
	assert.False(t, ok)
}

func TestNumbersEveryDay(t *testing.T) {
	start := time.Date(2024, 1, 1, 6, 39, 0, 0, time.UTC) // leap year
	for d := 0; d < 366; d++ {
		day := start.AddDate(0, 0, d)
		p := numbersFor(day)

		require.Len(t, p.numbers, numberLargeCount+numberSmallCount, day)
		assert.GreaterOrEqual(t, p.target, minTarget, day)
		assert.LessOrEqual(t, p.target, maxTarget, day)
		assertValidSolution(t, p.numbers, p.target, p.steps)
	}
}

// assertValidSolution replays the steps, checking each only uses
// numbers that are still available and ends on the target.
func assertValidSolution(t *testing.T, numbers []int, target int, steps []step) {
	t.Helper()
	require.NotEmpty(t, steps)

	available := append([]int(nil), numbers...)
	take := func(n int) {
		for i, a := range available {
			if a == n {
				available = append(available[:i], available[i+1:]...)
				return
			}
		}
		t.Fatalf("%d not available in %v (steps %v)", n, available, steps)
	}

	for _, s := range steps {
		take(s.a)
		take(s.b)
		var want int
		switch s.op {
		case '+':
			want = s.a + s.b
		case '-':
			want = s.a - s.b
		case '×':
			want = s.a * s.b
		case '÷':
			require.Zero(t, s.a%s.b, s)
			want = s.a / s.b
		}
		require.Equal(t, want, s.result, s)
		require.Positive(t, s.result, s)
		available = append(available, s.result)
	}
	assert.Equal(t, target, steps[len(steps)-1].result)
}
