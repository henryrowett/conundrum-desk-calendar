### Countdown Desk Calendar
My parents used to get Countdown Desk Calendar but it is no longer being published :sadpanda:

This lil number generates a letters round, a numbers round and a conundrum for each day of the year.

The puzzles are placed into a template and sent to the numbers specified in `NUMBERS` env variable using [AWS SNS](https://aws.amazon.com/sns/).

The puzzle is sent daily at 06:39.

### Implementation
The letters puzzle selects a random word from the set, buffs it with random letters and shuffles the letters.

The conundrum selects a random word from the set and shuffles the letters.

The numbers round generates 2 large and 4 small numbers and brute-forces using a depth-first search to reach the target. 

The puzzles are pseudo-random. `randn` is seeded with the year date of the puzzle and therefore the previous days solution can be re-generated simply by using `time.Now().Add(-1*time.Hour*24)` to seed. 

### todo
- change from numbers to whatsapp group
