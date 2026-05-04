package utils

import (
	"fmt"
	"time"
)

// FormatTimeAgo returns a human-readable string like "2 days, 5 hrs ago"
func FormatTimeAgo(t time.Time) string {
	now := time.Now()
	diff := now.Sub(t)

	days := int(diff.Hours() / 24)
	hours := int(diff.Hours()) % 24
	minutes := int(diff.Minutes()) % 60
	seconds := int(diff.Seconds()) % 60

	if days > 0 {
		dayStr := "day"
		if days > 1 {
			dayStr = "days"
		}
		return fmt.Sprintf("%d%s, %dhrs ago", days, dayStr, hours)
	}
	if hours > 0 {
		hrStr := "hr"
		if hours > 1 {
			hrStr = "hrs"
		}
		return fmt.Sprintf("%d%s, %dmins ago", hours, hrStr, minutes)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dmins, %dsecs ago", minutes, seconds)
	}
	return "Just now"
}

// FormatDurationComprehensive returns the countdown to the next day milestone.
// Format: "Xhrs, Ymins, Z secs (REMAINING secs) to exactly N days"
func FormatDurationComprehensive(t time.Time) string {
	now := time.Now()
	diff := now.Sub(t)

	// Handle future dates or just-now
	if diff <= 0 {
		return "0hr, 0min, 0secs (86,400 secs) to exactly 1 day"
	}

	totalSecondsElapsed := int(diff.Seconds())

	// 1. Calculate how many full 24-hour cycles have passed
	completedDays := totalSecondsElapsed / 86400

	// 2. The "Target" is the next day milestone
	nextDayTarget := completedDays + 1

	// 3. Calculate time REMAINING until that target
	secondsIntoCurrentDay := totalSecondsElapsed % 86400

	// If we are exactly on the milestone (e.g., exactly 24 hours),
	// secondsIntoCurrentDay is 0.
	var secondsRemaining int
	if secondsIntoCurrentDay == 0 {
		// We just hit the milestone. Remaining is 0.
		secondsRemaining = 0
	} else {
		secondsRemaining = 86400 - secondsIntoCurrentDay
	}

	hoursRem := secondsRemaining / 3600
	minsRem := (secondsRemaining % 3600) / 60
	secsRem := secondsRemaining % 60

	// 4. Format the Countdown Part (Hrs, Mins, Secs)
	var detailParts []string

	if hoursRem > 0 {
		hrStr := "hr"
		if hoursRem > 1 {
			hrStr = "hrs"
		}
		detailParts = append(detailParts, fmt.Sprintf("%d%s", hoursRem, hrStr))
	}

	if minsRem > 0 {
		minStr := "min"
		if minsRem > 1 {
			minStr = "mins"
		}
		detailParts = append(detailParts, fmt.Sprintf("%d%s", minsRem, minStr))
	}

	secStr := "sec"
	if secsRem != 1 {
		secStr = "secs"
	}
	detailParts = append(detailParts, fmt.Sprintf("%d%s", secsRem, secStr))

	detailStr := joinParts(detailParts)

	// 5. Format the REMAINING seconds with commas
	formattedRemaining := formatNumberWithCommas(secondsRemaining)

	// 6. Format the Target Day
	dayStr := "day"
	if nextDayTarget != 1 {
		dayStr = "days"
	}

	targetSummary := fmt.Sprintf("exactly %d %s", nextDayTarget, dayStr)

	// Final Assembly: "23hrs, 59mins, 59secs (86,399 secs) to exactly 1 day"
	return fmt.Sprintf("%s (%s secs) to %s", detailStr, formattedRemaining, targetSummary)
}

// Helper to join parts with ", "
func joinParts(parts []string) string {
	result := ""
	for i, p := range parts {
		if i > 0 {
			result += ", "
		}
		result += p
	}
	return result
}

// Helper to add commas to numbers (e.g., 123456 -> 123,456)
func formatNumberWithCommas(n int) string {
	if n < 0 {
		return "-" + formatNumberWithCommas(-n)
	}

	in := fmt.Sprintf("%d", n)
	numOfDigits := len(in)
	numOfCommas := (numOfDigits - 1) / 3

	if numOfCommas == 0 {
		return in
	}

	out := make([]byte, len(in)+numOfCommas)

	for i, j, k := len(in)-1, len(out)-1, 0; ; i, j = i-1, j-1 {
		out[j] = in[i]
		if i == 0 {
			return string(out)
		}
		if k++; k == 3 {
			j, k = j-1, 0
			out[j] = ','
		}
	}
}
