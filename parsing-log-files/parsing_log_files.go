package parsinglogfiles

import (
	"fmt"
	"regexp"
)

var (
	validLineReg = regexp.MustCompile(`^\[([A-Z]{3})\].*$`)
	splitLogReg  = regexp.MustCompile(`<[-~*=]*>`)
	passCountReg = regexp.MustCompile(`^.*".*(?i)password.*".*$`)
	lineEndReg   = regexp.MustCompile(`end-of-line\d+`)
	userTagReg   = regexp.MustCompile(`^.*User\s+(\w+).*$`)
)

func IsValidLine(text string) bool {
	matches := validLineReg.FindStringSubmatch(text)
	if len(matches) == 0 {
		return false
	}

	switch matches[1] {
	case "TRC", "DBG", "INF", "WRN", "ERR", "FTL":
		return true
	default:
		return false
	}
}

func SplitLogLine(text string) []string {
	return splitLogReg.Split(text, -1)
}

func CountQuotedPasswords(lines []string) int {
	count := 0

	for _, line := range lines {
		if passCountReg.MatchString(line) {
			count += 1
		}
	}

	return count
}

func RemoveEndOfLineText(text string) string {
	return lineEndReg.ReplaceAllString(text, "")
}

func TagWithUserName(lines []string) []string {
	for i, line := range lines {
		matches := userTagReg.FindStringSubmatch(line)
		if len(matches) > 1 {
			lines[i] = fmt.Sprintf("[USR] %s %s", matches[1], line)
		}
	}

	return lines
}
