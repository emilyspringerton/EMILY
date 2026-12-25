// emily-agent/keyless.go — a full cycle with no API key, no IDUNA and no server.
//
// Everything Emily needs is a file in git under emily-memory/heartbeat/:
//
//	question.md   the one thing she is asking right now
//	answer.md     written by a founder-started chat; first line "answers: <number>"
//	decisions.md  every answered question, newest last
//	apples/       one JSON file per outcome (what IDUNA used to store)
//	state.json    cycle number, last observation heard, items asked recently
//
// OBSERVE reads new files in signals/observations/ and her last Apple. DECIDE takes an
// answer if there is one, else keeps waiting, else picks the top item of GOLDEN.md.
// ACT records the decision or asks the next question. PLAN files an Apple and updates the
// cycle log. A cycle where nothing changed writes nothing here; wakeups.go adds one line for
// every wake-up, quiet or not.

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type keylessState struct {
	Cycle        int       `json:"cycle"`
	Question     int       `json:"question"` // number of the latest question asked
	LastHeard    string    `json:"last_heard"`
	Asked        []string  `json:"asked"` // most recent item IDs, so she moves on
	LastChangeAt time.Time `json:"last_change_at"`
}

// KeylessResult says what a cycle did.
type KeylessResult struct {
	Cycle   int
	Outcome string
	Changed bool
}

const keylessAskedMemory = 6

var (
	goldenItemRe = regexp.MustCompile(`^\s*(?:•|-) ([A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+)\b:? ?(.*)$`)
	answersRe    = regexp.MustCompile(`(?i)^answers:\s*(\d+)\s*$`)
	itemLineRe   = regexp.MustCompile(`^(\s*)- \[ \] `)
)

func keylessDir(root string) string { return filepath.Join(root, "emily-memory", "heartbeat") }

// goldenItems returns the item IDs of GOLDEN.md in order, stopping at what waits on the founder.
func goldenItems(golden string) []string {
	var ids []string
	for _, l := range strings.Split(golden, "\n") {
		if strings.HasPrefix(l, "## WAITING ON THE FOUNDER") {
			break
		}
		if m := goldenItemRe.FindStringSubmatch(l); m != nil {
			ids = append(ids, m[1])
		}
	}
	return ids
}

// backlogItem returns an open item's full text (with its indented notes) from BACKLOG.md.
func backlogItem(backlog, id string) string {
	lines := strings.Split(backlog, "\n")
	for i, l := range lines {
		m := itemLineRe.FindStringSubmatch(l)
		if m == nil || !regexp.MustCompile(`^\s*- \[ \] \**`+regexp.QuoteMeta(id)+`\b`).MatchString(l) {
			continue
		}
		out := []string{strings.TrimSpace(l)}
		for _, n := range lines[i+1:] {
			if strings.TrimSpace(n) == "" || !strings.HasPrefix(n, m[1]+"  ") {
				break
			}
			out = append(out, strings.TrimSpace(n))
		}
		return strings.TrimPrefix(strings.Join(out, " "), "- [ ] ")
	}
	return ""
}

type heardNote struct{ File, Summary string }

func newObservations(root, after string) ([]heardNote, string) {
	entries, _ := os.ReadDir(filepath.Join(root, "signals", "observations"))
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") && e.Name() > "2" { // timestamped names only
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	latest := after
	var heard []heardNote
	for _, n := range names {
		if n <= after {
			continue
		}
		latest = n
		var o struct {
			Summary string `json:"summary"`
		}
		raw, err := os.ReadFile(filepath.Join(root, "signals", "observations", n))
		if err != nil || json.Unmarshal(raw, &o) != nil || o.Summary == "" {
			o.Summary = "(could not read " + n + ")"
		}
		heard = append(heard, heardNote{n, clip(o.Summary, 300)})
	}
	return heard, latest
}

func clip(s string, max int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > max {
		return string(r[:max-1]) + "…"
	}
	return string(r)
}

// lastApple returns the title of the newest Apple file, or "".
func lastApple(dir string) string {
	files, _ := filepath.Glob(filepath.Join(dir, "apples", "*", "*.json"))
	if len(files) == 0 {
		return ""
	}
	sort.Strings(files)
	var a struct {
		Title string `json:"title"`
	}
	if raw, err := os.ReadFile(files[len(files)-1]); err == nil {
		_ = json.Unmarshal(raw, &a)
	}
	return a.Title
}

func writeAppleFile(dir string, now time.Time, cycle int, kind, title, body string) error {
	raw, err := json.MarshalIndent(map[string]any{
		"agent": "EMILY-PRIME", "apple_type": kind, "source_repo": "EMILY",
		"run_id": fmt.Sprintf("heartbeat-%d", cycle), "recorded_at": now.Format(time.RFC3339),
		"title": title, "body": body,
	}, "", "  ")
	if err != nil {
		return err
	}
	day := filepath.Join(dir, "apples", now.Format("20060102"))
	if err := os.MkdirAll(day, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(day, fmt.Sprintf("%s_%s.json", now.Format("150405"), kind)), append(raw, '\n'), 0o644)
}

// RunKeylessCycle runs observe, decide, act, plan once.
func RunKeylessCycle(root string, now time.Time) (KeylessResult, error) {
	now = now.UTC()
	dir := keylessDir(root)
	qPath, aPath := filepath.Join(dir, "question.md"), filepath.Join(dir, "answer.md")
	st, first := keylessState{}, true
	if raw, err := os.ReadFile(filepath.Join(dir, "state.json")); err == nil {
		if err := json.Unmarshal(raw, &st); err != nil {
			return KeylessResult{}, fmt.Errorf("state.json: %w", err) // never start over silently
		}
		first = false
	}

	// OBSERVE
	heard, latest := newObservations(root, st.LastHeard)
	if first {
		heard = nil // the archive is not news
	}
	remembered := lastApple(dir)
	question, qErr := os.ReadFile(qPath)
	answer, aErr := os.ReadFile(aPath)

	// DECIDE + ACT
	st.Cycle++
	res := KeylessResult{Cycle: st.Cycle}
	kind, title, body := "", "", ""
	if aErr == nil && qErr == nil {
		first, rest, _ := strings.Cut(string(answer), "\n")
		m := answersRe.FindStringSubmatch(strings.TrimSpace(first))
		if m == nil || m[1] != strconv.Itoa(st.Question) || strings.TrimSpace(rest) == "" {
			return res, fmt.Errorf("answer.md must start with \"answers: %d\" and then say something", st.Question)
		}
		item := "?"
		for _, l := range strings.Split(string(question), "\n") {
			if v, ok := strings.CutPrefix(l, "item: "); ok {
				item = v
			}
		}
		entry := fmt.Sprintf("\n## %d. %s (%s)\n\n%s\n", st.Question, item, now.Format("2006-01-02"), strings.TrimSpace(rest))
		f, err := os.OpenFile(filepath.Join(dir, "decisions.md"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return res, err
		}
		_, werr := f.WriteString(entry)
		if cerr := f.Close(); werr != nil || cerr != nil {
			return res, fmt.Errorf("decisions.md: %v %v", werr, cerr)
		}
		if err := os.Remove(aPath); err != nil {
			return res, err
		}
		if err := os.Remove(qPath); err != nil {
			return res, err
		}
		kind, title = "decision", fmt.Sprintf("Used the answer to question %d about %s", st.Question, item)
		body = clip(rest, 1200)
		qErr = os.ErrNotExist
	}
	asked := ""
	if qErr != nil { // nothing pending: ask about the top item she has not just asked about
		golden, err := os.ReadFile(filepath.Join(root, "GOLDEN.md"))
		if err != nil {
			return res, fmt.Errorf("priorities: %w", err)
		}
		backlog, err := os.ReadFile(filepath.Join(root, "BACKLOG.md"))
		if err != nil {
			return res, fmt.Errorf("backlog: %w", err)
		}
		recent := map[string]bool{}
		for _, id := range st.Asked {
			recent[id] = true
		}
		for _, id := range goldenItems(string(golden)) {
			text := backlogItem(string(backlog), id)
			if text == "" || recent[id] { // done since GOLDEN.md was built, or just discussed
				continue
			}
			st.Question++
			q := fmt.Sprintf("# Question %d\n\nitem: %s\nasked: %s\n\n%s\n\nWhat is the smallest change that would move this item, and how will we know it worked?\n",
				st.Question, id, now.Format(time.RFC3339), clip(text, 900))
			if remembered != "" || title != "" {
				last := remembered
				if title != "" {
					last = title
				}
				q += "\nLast thing I did: " + last + ".\n"
			}
			for _, h := range heard {
				q += "\nI heard: " + h.Summary + "\n"
			}
			q += fmt.Sprintf("\n---\nTo answer: write `answer.md` next to this file. First line `answers: %d`, then the answer. Push, and I wake up.\n", st.Question)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return res, err
			}
			if err := os.WriteFile(qPath, []byte(q), 0o644); err != nil {
				return res, err
			}
			st.Asked = append(st.Asked, id)
			if len(st.Asked) > keylessAskedMemory {
				st.Asked = st.Asked[len(st.Asked)-keylessAskedMemory:]
			}
			asked = fmt.Sprintf("Asked question %d about %s", st.Question, id)
			break
		}
	}
	if len(heard) > 0 && asked == "" { // a question is already open: add the news to it
		f, err := os.OpenFile(qPath, os.O_APPEND|os.O_WRONLY, 0o644)
		if err == nil {
			for _, h := range heard {
				fmt.Fprintf(f, "\nI heard since asking: %s\n", h.Summary)
			}
			err = f.Close()
		}
		if err != nil && !os.IsNotExist(err) {
			return res, err
		}
	}

	// PLAN
	parts := []string{}
	if title != "" {
		parts = append(parts, title)
	}
	if len(heard) > 0 {
		parts = append(parts, fmt.Sprintf("Heard %d new observation(s)", len(heard)))
		for _, h := range heard {
			body += "\nheard: " + h.Summary
		}
	}
	if asked != "" {
		parts = append(parts, asked)
	}
	if len(parts) == 0 {
		res.Outcome = "nothing new"
		if qErr == nil {
			res.Outcome = fmt.Sprintf("still waiting for an answer to question %d", st.Question)
		}
		return res, nil
	}
	if kind == "" {
		kind = "observation"
	}
	res.Outcome, res.Changed = strings.Join(parts, ". "), true
	st.LastHeard, st.LastChangeAt = latest, now
	if remembered != "" {
		body = "Before this: " + remembered + ".\n" + body
	}
	if err := writeAppleFile(dir, now, st.Cycle, kind, res.Outcome, strings.TrimSpace(body)); err != nil {
		return res, err
	}
	raw, _ := json.MarshalIndent(st, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "state.json"), append(raw, '\n'), 0o644); err != nil {
		return res, err
	}
	updateCycleLog(root, st.Cycle, "heartbeat", res.Outcome)
	return res, nil
}
