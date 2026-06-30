package handlers

import (
	"strconv"
	"time"
)

func parseQueryTime(s string, defaultVal time.Time) time.Time {
	if s == "" {
		return defaultVal
	}

	t, err := time.Parse(time.RFC3339, s)
	if err == nil {
		return t
	}

	t, err = time.Parse("2006-01-02", s)
	if err == nil {
		return t
	}

	return defaultVal
}

func parseIntQuery(s string, defaultVal int) int {
	if s == "" {
		return defaultVal
	}

	v, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}

	return v
}
