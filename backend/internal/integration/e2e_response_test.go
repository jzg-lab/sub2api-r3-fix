//go:build e2e || e2e_live

package integration

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/tidwall/gjson"
)

func checkStatus(status, expected int) error {
	if status != expected {
		return fmt.Errorf("HTTP %d, expected %d", status, expected)
	}
	return nil
}

// Read through EOF. A stream may report an error after valid content and HTTP 200.
func checkStream(body io.Reader, gemini bool) error {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(nil, 1<<20)
	var started, content, finished, done bool
	for scanner.Scan() {
		line, ok := strings.CutPrefix(scanner.Text(), "data:")
		if !ok {
			continue
		}
		line = strings.TrimSpace(line)
		if done {
			return errors.New("data after [DONE]")
		}
		if line == "[DONE]" {
			if !finished {
				return errors.New("stream terminated before completion")
			}
			done = true
			continue
		}
		if finished {
			return errors.New("data after stream completion")
		}
		if !gjson.Valid(line) {
			return errors.New("malformed SSE payload")
		}
		event := gjson.Parse(line)
		if event.Get("error").Exists() || event.Get("type").String() == "error" {
			return errors.New("provider returned an SSE error")
		}
		if gemini {
			for _, part := range event.Get("candidates.0.content.parts").Array() {
				content = content || part.Get("text").String() != ""
			}
			if reason := event.Get("candidates.0.finishReason").String(); reason != "" {
				if reason != "STOP" && reason != "MAX_TOKENS" {
					return fmt.Errorf("Gemini stopped with %s", reason)
				}
				if !content {
					return errors.New("Gemini stopped without content")
				}
				finished = true
			}
			continue
		}
		switch event.Get("type").String() {
		case "message_start":
			if started {
				return errors.New("duplicate message start")
			}
			started = true
		case "content_block_delta":
			content = content || started && event.Get("delta.text").String() != ""
		case "message_stop":
			if !content {
				return errors.New("message stopped without content")
			}
			finished = true
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if !content || !finished {
		return errors.New("stream missing content or completion")
	}
	return nil
}
