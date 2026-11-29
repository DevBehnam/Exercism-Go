package bob

import "strings"

func Hey(remark string) string {
	remark = strings.TrimSpace(remark)

	if remark == "" {
		return "Fine. Be that way!"
	}

	question := strings.HasSuffix(remark, "?")
	shouting := isShouting(remark)

	if shouting && question {
		return "Calm down, I know what I'm doing!"
	}
	if shouting {
		return "Whoa, chill out!"
	}
	if question {
		return "Sure."
	}
	return "Whatever."
}

// isShouting returns true if s has letters and all of them are uppercase.
func isShouting(s string) (shouting bool) {
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			return false
		}
		if r >= 'A' && r <= 'Z' {
			shouting = true
		}
	}
	return
}
