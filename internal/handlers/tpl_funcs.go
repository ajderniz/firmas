package handlers

// Contains custom functions used by the Go template.

import (
  "strings"
  "time"
)

func add(a, b int) int { return a+b }

// Subtracts `a` from `b` and clamps the result to not be lower than zero.
func subClamp(a, b int) int {
  result := a-b
  if result < 0 { return 0 }
  return result
}

// Returns a string-formatted conversion of an Unix epoch timestamp.
func unixToTime(unix int64, format string) string {
  t := time.Unix(unix, 0)
  return t.Format(format)
}

// Trims the 'http://' or 'https://' bit at the start of an URL string.
func trimHTTPPrefix(in string) string {
  out := strings.TrimPrefix(in,  "https://")
  out =  strings.TrimPrefix(out, "http://")
  return out
}
