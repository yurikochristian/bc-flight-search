package utils

import (
	"strconv"
	"strings"
)

func FormatIDR(amount int) string {
	if amount == 0 {
		return "Rp 0"
	}

	negative := amount < 0
	if negative {
		amount = -amount
	}

	s := strconv.Itoa(amount)
	var groups []string
	for len(s) > 3 {
		groups = append(groups, s[len(s)-3:])
		s = s[:len(s)-3]
	}
	groups = append(groups, s)

	for i, j := 0, len(groups)-1; i < j; i, j = i+1, j-1 {
		groups[i], groups[j] = groups[j], groups[i]
	}

	formatted := "Rp " + strings.Join(groups, ".")
	if negative {
		formatted = "-" + formatted
	}
	return formatted
}
