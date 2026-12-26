package server

import "testing"

func testURL(t *testing.T) string {
	return "sqlite:" + t.TempDir() + "/app.sqlite"
}
