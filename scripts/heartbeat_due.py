#!/usr/bin/env python3
"""Is it time for Emily to wake up? Prints due=true or due=false for .github/workflows/emily-heartbeat.yml.

GitHub can start timed runs late or drop them, so its timer knocks twice an hour. She gets up when her
last wake-up by timer is at least 2 h 45 min old, so one dropped knock costs her half an hour, not
three. A push or a person always wakes her. Reads emily-memory/heartbeat/wakeups.json (BACKLOG WAKE-11).
"""
import json
import os
import sys
from datetime import datetime, timedelta, timezone

GAP = timedelta(hours=2, minutes=45)


def due(event, wake_ups, now):
    if event != "schedule":
        return True
    timed = [datetime.fromisoformat(w["at"].replace("Z", "+00:00")) for w in wake_ups if w["by"] == "timer"]
    return not timed or now - max(timed) >= GAP


def test():
    now = datetime(2026, 12, 25, 18, 47, tzinfo=timezone.utc)
    line = lambda by, h, m: {"by": by, "at": f"2026-12-25T{h:02}:{m:02}:00Z"}
    assert due("schedule", [], now)                                        # never woken by the timer
    assert due("schedule", [line("push", 18, 40)], now)                    # a push doesn't count as the timer
    assert not due("schedule", [line("timer", 16, 17)], now)               # 2 h 30 min ago: too soon
    assert due("schedule", [line("timer", 15, 47)], now)                   # 3 h ago
    assert not due("schedule", [line("push", 9, 0), line("timer", 18, 17)], now)
    assert due("push", [line("timer", 18, 40)], now)
    print("ok")


if __name__ == "__main__":
    if sys.argv[1:] == ["--test"]:
        test()
    else:
        try:
            wake_ups = json.load(open(sys.argv[1]))["wake_ups"]
        except FileNotFoundError:
            wake_ups = []
        print("due=" + str(due(os.environ.get("GITHUB_EVENT_NAME", ""), wake_ups, datetime.now(timezone.utc))).lower())
