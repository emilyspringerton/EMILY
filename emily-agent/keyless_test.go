package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func keylessRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	put := func(name, text string) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("GOLDEN.md", "## NEWEST DIRECTION\n\n### SECTION 9\n• DONE-1: finished since\n• WAKE-6: heartbeat\n• WAKE-7: thinks\n\n## WAITING ON THE FOUNDER\n• HANDS-1: play\n")
	put("BACKLOG.md", "- [x] DONE-1: finished since\n- [ ] WAKE-6: has a heartbeat\n  with a note\n- [ ] WAKE-7: thinks\n- [ ] HANDS-1: play\n")
	put("signals/observations/2026-06-01T000000Z-old.json", `{"summary":"old news"}`)
	put("emily-memory/cycle-log.md", "<!-- CYCLE_LOG_START -->\nx\n<!-- CYCLE_LOG_END -->")
	return root
}

func read(t *testing.T, root, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(keylessDir(root), name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestKeylessCycle_asksWaitsHearsAndUsesTheAnswer(t *testing.T) {
	root, now := keylessRoot(t), time.Date(2026, 12, 25, 14, 0, 0, 0, time.UTC)
	step := func() KeylessResult {
		t.Helper()
		now = now.Add(time.Hour)
		r, err := RunKeylessCycle(root, now)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	if r := step(); !r.Changed || r.Outcome != "Asked question 1 about WAKE-6" {
		t.Fatalf("first cycle: %+v", r)
	}
	q := read(t, root, "question.md")
	if !strings.Contains(q, "has a heartbeat with a note") || strings.Contains(q, "old news") {
		t.Errorf("question:\n%s", q)
	}

	before := read(t, root, "state.json")
	if r := step(); r.Changed || !strings.Contains(r.Outcome, "still waiting") {
		t.Errorf("waiting cycle: %+v", r)
	}
	if read(t, root, "state.json") != before {
		t.Error("a cycle where nothing happened must not write")
	}

	if err := os.WriteFile(filepath.Join(root, "signals/observations/2026-12-25T150000Z-x.json"), []byte(`{"summary":"the page is live"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := step(); r.Outcome != "Heard 1 new observation(s)" || !strings.Contains(read(t, root, "question.md"), "the page is live") {
		t.Errorf("hearing cycle: %+v", r)
	}

	if err := os.WriteFile(filepath.Join(keylessDir(root), "answer.md"), []byte("answers: 1\nRun it on GitHub.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := step(); r.Outcome != "Used the answer to question 1 about WAKE-6. Asked question 2 about WAKE-7" {
		t.Errorf("answer cycle: %+v", r)
	}
	if !strings.Contains(read(t, root, "decisions.md"), "Run it on GitHub.") {
		t.Error("decision not kept")
	}
	if _, err := os.Stat(filepath.Join(keylessDir(root), "answer.md")); !os.IsNotExist(err) {
		t.Error("answer.md should be consumed")
	}
	if !strings.Contains(read(t, root, "question.md"), "Used the answer to question 1") {
		t.Error("she does not remember what she just did")
	}
	if apples, _ := filepath.Glob(filepath.Join(keylessDir(root), "apples/*/*.json")); len(apples) != 3 {
		t.Errorf("%d apples, want 3", len(apples))
	}
}

func TestKeylessCycle_refusesAnAnswerToAnotherQuestion(t *testing.T) {
	root, now := keylessRoot(t), time.Now()
	if _, err := RunKeylessCycle(root, now); err != nil {
		t.Fatal(err)
	}
	a := filepath.Join(keylessDir(root), "answer.md")
	if err := os.WriteFile(a, []byte("answers: 7\nno\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := RunKeylessCycle(root, now); err == nil {
		t.Error("want an error")
	}
	if _, err := os.Stat(a); err != nil {
		t.Error("the answer must be left in place to be corrected")
	}
}
