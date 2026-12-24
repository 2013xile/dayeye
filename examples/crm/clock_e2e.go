//go:build e2e

package main

import "time"

var start = time.Now()

func businessClock(z *time.Location) time.Time {
	return time.Date(2026, 12, 24, 10, 0, 0, 0, z).Add(time.Since(start))
}
