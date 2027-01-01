package rounds

import (
	"countdown/utils"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

const (
	numberLargeCount = 2
	numberSmallCount = 4

	// targets are three digit numbers, as on the show
	minTarget = 101
	maxTarget = 999
)

type Numbers struct{}

func (n *Numbers) Generate() Result {
	today := numbersFor(timeNowF)
	yesterday := numbersFor(timeNowF.AddDate(0, 0, -1))

	return Result{
		Round:     numbersRound,
		Today:     today.puzzle(),
		Yesterday: yesterday.solution(),
	}
}

type numbersPuzzle struct {
	numbers []int
	target  int
	// steps is a shortest way of reaching the target
	steps []step
}

type step struct {
	a, b, result int
	op           rune
}

func (s step) String() string {
	return fmt.Sprintf("%d%c%d=%d", s.a, s.op, s.b, s.result)
}

func (p numbersPuzzle) puzzle() string {
	nums := make([]string, len(p.numbers))
	for i, n := range p.numbers {
		nums[i] = strconv.Itoa(n)
	}
	return fmt.Sprintf("%s. Target: %d", strings.Join(nums, ", "), p.target)
}

func (p numbersPuzzle) solution() string {
	steps := make([]string, len(p.steps))
	for i, s := range p.steps {
		steps[i] = s.String()
	}
	return strings.Join(steps, ", ")
}

// numbersFor deterministically generates the numbers puzzle for
// the given day. the target is guaranteed to be reachable.
func numbersFor(day time.Time) numbersPuzzle {
	// generate a pseudo-random seed
	r := rand.New(rand.NewSource(int64(day.YearDay())))

	// draw the numbers without replacement, this gives large and small numbers to solve with
	numbers := append(draw(r, utils.NumberLargeSet, numberLargeCount), draw(r, utils.NumberSmallSet, numberSmallCount)...)
	r.Shuffle(len(numbers), func(i, j int) {
		numbers[i], numbers[j] = numbers[j], numbers[i]
	})

	// pick targets until we find one that can be reached - can we optimise here?.
	// with two large numbers the large majority of targets are reachable (and
	// (large+large)*small always gives one) so this ends quickly.
	for {
		target := minTarget + r.Intn(maxTarget-minTarget+1)
		if steps, ok := solve(numbers, target); ok {
			return numbersPuzzle{numbers: numbers, target: target, steps: steps}
		}
	}
}

// draw picks n distinct elements from the pool at random.
func draw(r *rand.Rand, pool []int, n int) []int {
	p := append([]int(nil), pool...)
	for i := 0; i < n; i++ {
		j := i + r.Intn(len(p)-i)
		p[i], p[j] = p[j], p[i]
	}
	return p[:n]
}

// solve finds a solution using the fewest steps, following the
// rules of the show: each number may be used at most once and
// every intermediate result must be a positive whole number.
func solve(numbers []int, target int) ([]step, bool) {
	for _, n := range numbers {
		if n == target {
			return nil, true
		}
	}
	// depth first
	for depth := 1; depth < len(numbers); depth++ {
		if steps, ok := search(numbers, target, depth, nil); ok {
			return steps, true
		}
	}
	return nil, false
}

func search(numbers []int, target, depth int, steps []step) ([]step, bool) {
	for i := range numbers {
		for j := i + 1; j < len(numbers); j++ {
			a, b := numbers[i], numbers[j]
			if a < b {
				a, b = b, a
			}

			// remaining numbers once a and b are combined
			rest := make([]int, 0, len(numbers)-1)
			for k, n := range numbers {
				if k != i && k != j {
					rest = append(rest, n)
				}
			}

			// for each of the combinations, take them in turn and
			// do a depth-first search for a solution.
			for _, s := range combinations(a, b) {
				next := append(steps[:len(steps):len(steps)], s)
				// if found, return the result
				if s.result == target {
					return next, true
				}
				// otherwise continue the search
				if depth > 1 {
					if found, ok := search(append(rest, s.result), target, depth-1, next); ok {
						return found, true
					}
				}
			}
		}
	}
	return nil, false
}

// combinations returns the useful ways of combining a >= b.
// subtraction to zero and multiplying or dividing by one are
// skipped as they never help reach a target.
func combinations(a, b int) []step {
	combos := []step{{a: a, b: b, op: '+', result: a + b}}
	if a > b {
		combos = append(combos, step{a: a, b: b, op: '-', result: a - b})
	}
	if b > 1 {
		combos = append(combos, step{a: a, b: b, op: '×', result: a * b})
		if a%b == 0 {
			combos = append(combos, step{a: a, b: b, op: '÷', result: a / b})
		}
	}
	return combos
}
