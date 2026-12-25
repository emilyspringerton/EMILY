package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWakeUp_everyWakeUpLeavesOneLine(t *testing.T) {
	root, now := keylessRoot(t), time.Date(2026, 12, 25, 15, 17, 30, 9, time.UTC)
	lines := func() []wakeUp {
		t.Helper()
		var f wakeUpFile
		if err := json.Unmarshal([]byte(read(t, root, "wakeups.json")), &f); err != nil {
			t.Fatal(err)
		}
		return f.WakeUps
	}

	if _, err := WakeUp(root, now, "push", "https://github.com/x/runs/1"); err != nil {
		t.Fatal(err)
	}
	w := lines()[0]
	if w.By != "push" || !w.OK || w.Did != "Asked question 1 about WAKE-6" || w.Question != 1 ||
		!strings.HasPrefix(w.Asking, "WAKE-6: has a heartbeat") || strings.Contains(w.Asking, "smallest change") || w.Run == "" {
		t.Errorf("first line: %+v", w)
	}

	// Nothing new: no Apple, no new question, but still a line.
	r, err := WakeUp(root, now.Add(3*time.Hour), "schedule", "")
	if err != nil || r.Changed {
		t.Fatalf("quiet cycle: %+v %v", r, err)
	}
	if l := lines(); len(l) != 2 || l[0].By != "timer" || !l[0].OK || !strings.Contains(l[0].Did, "still waiting") {
		t.Errorf("a quiet wake-up must leave a line: %+v", l)
	}

	// A cycle that fails says so.
	if err := os.WriteFile(filepath.Join(keylessDir(root), "answer.md"), []byte("answers: 7\nno\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := WakeUp(root, now.Add(6*time.Hour), "workflow_dispatch", ""); err == nil {
		t.Error("the error must still reach the caller")
	}
	if l := lines(); len(l) != 3 || l[0].OK || l[0].By != "hand" || !strings.Contains(l[0].Did, "answer.md must start with") {
		t.Errorf("a failed wake-up must say so: %+v", l[0])
	}
}

func TestWakeUp_keepsTheNewestAndNeverDropsABrokenFile(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < wakeUpsKept+5; i++ {
		if err := addWakeUp(dir, wakeUp{Question: i}); err != nil {
			t.Fatal(err)
		}
	}
	var f wakeUpFile
	raw, _ := os.ReadFile(filepath.Join(dir, "wakeups.json"))
	if err := json.Unmarshal(raw, &f); err != nil || len(f.WakeUps) != wakeUpsKept || f.WakeUps[0].Question != wakeUpsKept+4 {
		t.Errorf("%d lines, newest %+v, %v", len(f.WakeUps), f.WakeUps[0], err)
	}
	if err := os.WriteFile(filepath.Join(dir, "wakeups.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if addWakeUp(dir, wakeUp{}) == nil {
		t.Error("a file she can't read must be an error, not a fresh start")
	}
}
