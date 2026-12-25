
## 1. WAKE-2 (2026-12-25)

The full fine-tune is running now on 2 million tokens of our own docs. Smallest change left: let it finish, then put the best
checkpoint in `gpt2-alpine-c/checkpoint-emily-ft/`. It worked if perplexity on the 422 held-out records beats base GPT-2's 109.5.
At step 400 of 993 the quick check was already 29.9 against about 105 for base.

## 2. WAKE-5 (2026-12-25)

Already done, so nothing to change: the agent builds and all six test packages pass on GitHub (`.github/workflows/emily-agent.yml`).
WAKE-5 to WAKE-9 are now ticked in the backlog. What is left for you is WAKE-2, WAKE-10, WAKE-11 and WAKE-12.

## 3. WAKE-10 (2026-12-25)

The job itself is now proven, just not with your own hands. Today a Claude chat fixed PARENA's Windows build after the founder
approved it (PARENA 7e28e8d, released as v0.454.0). With no paid AI you can only make fixes that are scripted, so your smallest
change is this: when GOLDEN.md no longer matches BACKLOG.md, rebuild it and open a pull request instead of pushing. It worked if
the pull request appears after a scheduled cycle and the founder merges it. Before that come WAKE-16 (see every build) and
WAKE-17 (pause the deploys to machines that are gone), so that what you see is worth fixing.
