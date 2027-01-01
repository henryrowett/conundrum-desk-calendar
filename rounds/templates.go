package rounds

import "fmt"

const dateFormat = "02/01/2006"
const titleTemplate = "  \n🕛 %s - HENRY'S COUNTDOWN CALENDAR - Day %d 🕡\n\n"
const todayTemplate = "Today's puzzles:\n%s puzzle: %s\n%s puzzle: %s\n%s: %s\n\n"
const yesterdayTemplate = "Yesterday's answers:\n%s puzzle: %s\n%s puzzle: %s\n%s: %s"

func Title() string {
	return fmt.Sprintf(titleTemplate, timeNowF.Format(dateFormat), timeNowF.YearDay())
}

func TodayString(letters, numbers, conundrum Result) string {
	return fmt.Sprintf(todayTemplate, letters.Round, letters.Today, numbers.Round, numbers.Today, conundrum.Round, conundrum.Today)
}

func YesterdayString(letters, numbers, conundrum Result) string {
	return fmt.Sprintf(yesterdayTemplate, letters.Round, letters.Yesterday, numbers.Round, numbers.Yesterday, conundrum.Round, conundrum.Yesterday)
}
