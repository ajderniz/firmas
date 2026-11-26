package handlers

import (
	"strings"
	"time"
)

func add(a, b int) int { return a+b }

func subClamp(a, b int) int {
	result := a-b
	if result < 0 { return 0 }
	return result
}

func unixToTime(unix int64, format string) string {
	t := time.Unix(unix, 0)
	return t.Format(format)
}

func trimHTTPPrefix(in string) string {
	out := strings.TrimPrefix(in,  "https://")
	out =  strings.TrimPrefix(out, "http://")
	return out
}
