package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func followLogs(ctx context.Context, out io.Writer) error {
	b, err := binding()
	if err != nil || b.Control != controlURL() {
		return errors.New("check login and binding")
	}
	token, err := requireToken(ctx, b.Control)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "GET", b.Control+"/api/apps/"+b.ID+"/logs/stream", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "text/event-stream")
	client := *httpClient
	client.Timeout = 0
	res, err := client.Do(req)
	if ctx.Err() != nil && err != nil {
		return nil
	}
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
		return fmt.Errorf("cloud log stream: %s", res.Status)
	}
	scan := bufio.NewScanner(res.Body)
	for scan.Scan() {
		if line, ok := strings.CutPrefix(scan.Text(), "data:"); ok {
			if _, err := fmt.Fprintln(out, strings.TrimPrefix(line, " ")); err != nil {
				return err
			}
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	return scan.Err()
}
