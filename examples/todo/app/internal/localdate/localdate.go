package localdate

import (
	"cmp"
	"strings"
	"time"
)

func Valid(day string) bool {
	year, _, _ := strings.Cut(day, "-")
	if len(year) < 4 || strings.Trim(year, "0123456789") != "" || strings.Trim(year, "0") == "" {
		return false
	}
	// HTML dates allow longer years. Gregorian leap years repeat every 400
	// years, so the last four digits suffice for the month and day check.
	_, err := time.Parse(time.DateOnly, day[len(year)-4:])
	return err == nil
}

func Compare(day, other string) int {
	// The month and day have fixed widths. Compare the significant year
	// lengths first so 10000 sorts after 9999.
	day = strings.TrimLeft(day, "0")
	other = strings.TrimLeft(other, "0")
	if len(day) != len(other) {
		return cmp.Compare(len(day), len(other))
	}
	return strings.Compare(day, other)
}
