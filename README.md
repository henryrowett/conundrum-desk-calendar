### Countdown Desk Calendar
My parents used to get Countdown Desk Calendar but it is no longer being published :sadpanda:

This game generates a letters round, a numbers round and a conundrum for each day of the year.

The puzzles are placed into the `countdown` WhatsApp template and sent to the numbers specified in `NUMBERS` env variable using [AWS End User Messaging Social](https://aws.amazon.com/end-user-messaging/).

The puzzle is sent daily at 06:39.

### Implementation
The letters puzzle selects a random word from the set, buffs it with random letters and shuffles the letters. It uses the resulting letters and verifies whether a longer word could be created - if so, it uses that word.

The conundrum selects a random word from the set and shuffles the letters.

The numbers round generates 2 large and 4 small numbers and brute-forces a solution using a depth-first search to reach the target. If no solution is found, it generates the numbers again, and so on.

The puzzles are pseudo-random. `randn` is seeded with the year date of the puzzle and therefore the previous days solution can be re-generated simply by using `time.Now().Add(-1*time.Hour*24)` to seed. 

### Infrastructure
The puzzles are generated with gh actions and sent to AWS for forwarding via Whatsapp. AWS config lives in `terraform/`. State is kept in S3.
