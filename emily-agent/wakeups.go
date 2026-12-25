// emily-agent/wakeups.go — one line for every time Emily wakes up: when, what woke her, what she
// did and how it went (BACKLOG WAKE-11 and WAKE-19).
//
// A quiet cycle changes nothing in question.md or state.json, so before this file a quiet wake-up
// looked the same as no wake-up. Her chat page reads emily-memory/heartbeat/wakeups.json straight
// from GitHub and shows it: gpt2-alpine-c/web/index.html. Change the fields in both places together.

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type wakeUp struct {
	At       time.Time `json:"at"`
	By       string    `json:"by"` // "timer", "push" or "hand"
	OK       bool      `json:"ok"`
	Did      string    `json:"did"` // what she did, or what went wrong
	Question int       `json:"question,omitempty"`
	Asking   string    `json:"asking,omitempty"` // what she is waiting to hear about
	Run      string    `json:"run,omitempty"`    // the GitHub run, for the details
}

type wakeUpFile struct {
	WakeUps []wakeUp `json:"wake_ups"` // newest first
}

const wakeUpsKept = 100 // about 12 days at 8 a day

// wokenBy names what started this run, from GitHub's event name.
func wokenBy(event string) string {
	switch event {
	case "schedule":
		return "timer"
	case "push":
		return "push"
	}
	return "hand"
}

// openQuestion returns the number and text of what she is asking now, or 0 and "".
func openQuestion(dir string) (int, string) {
	raw, err := os.ReadFile(filepath.Join(dir, "question.md"))
	if err != nil {
		return 0, ""
	}
	head, rest, _ := strings.Cut(string(raw), "\n\nitem: ")
	n := 0
	fmt.Sscanf(head, "# Question %d", &n)
	if _, body, ok := strings.Cut(rest, "\n\n"); ok {
		text, _, _ := strings.Cut(body, "\n\n")
		return n, clip(strings.TrimSpace(text), 280)
	}
	return n, ""
}

// WakeUp runs one keyless cycle and writes its line, also when the cycle fails.
func WakeUp(root string, now time.Time, event, run string) (KeylessResult, error) {
	res, err := RunKeylessCycle(root, now)
	w := wakeUp{At: now.UTC().Truncate(time.Second), By: wokenBy(event), OK: err == nil, Did: res.Outcome, Run: run}
	if err != nil {
		w.Did = clip(err.Error(), 280)
	}
	w.Question, w.Asking = openQuestion(keylessDir(root))
	if werr := addWakeUp(keylessDir(root), w); werr != nil {
		if err == nil {
			return res, werr
		}
		return res, fmt.Errorf("%w (and her wake-up line was not saved: %v)", err, werr)
	}
	return res, err
}

func addWakeUp(dir string, w wakeUp) error {
	path, f := filepath.Join(dir, "wakeups.json"), wakeUpFile{}
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if err == nil {
		if err := json.Unmarshal(raw, &f); err != nil {
			return fmt.Errorf("wakeups.json: %w", err) // never drop the history silently
		}
	}
	f.WakeUps = append([]wakeUp{w}, f.WakeUps...)
	if len(f.WakeUps) > wakeUpsKept {
		f.WakeUps = f.WakeUps[:wakeUpsKept]
	}
	out, err := json.MarshalIndent(f, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(out, '\n'), 0o644)
}
