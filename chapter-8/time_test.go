package chapter8

import (
	"net/http"
	"testing"
	"time"
)

// TestHeadTime demonstrates using HEAD request to retrieve server time from headers.
// HEAD requests are useful when you only need metadata (headers) without downloading the body.
// This test compares the server's time with local time to calculate clock skew.
func TestHeadTime(t *testing.T) {
	// Send a HEAD request to time.gov (only headers returned, no body)
	resp, err := http.Head("https://www.time.gov/")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()

	// Get current local time, rounded to nearest second
	now := time.Now().Round(time.Second)

	// Extract the "Date" header from the response
	// The Date header contains the server's current time in RFC1123 format
	date := resp.Header.Get("Date")
	if date == "" {
		t.Fatal("Date header is missing")
	}

	// Parse the Date header into a time.Time value
	// RFC1123 format: "Mon, 02 Jan 2006 15:04:05 MST"
	dt, err := time.Parse(time.RFC1123, date)
	if err != nil {
		t.Fatalf("Failed to parse Date header: %v", err)
	}

	// Calculate and log the time difference (clock skew) between local and server
	// Positive skew: local clock is ahead; Negative skew: local clock is behind
	t.Logf("time.gov: %s (skew %s)", dt, now.Sub(dt))
}
