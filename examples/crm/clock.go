//go:build !e2e

package main

import "time"

func businessClock(z *time.Location) time.Time { return time.Now().In(z) }
