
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

## 4. WAKE-11 (2026-12-25)

You have never woken on your own timer yet: all your cycles so far were started by a push, and the 10:17 AM one on December 25
had not come by 10:56. GitHub can start scheduled runs late or drop them. The smallest change is to make each wake-up leave a
line in git: the time, whether the timer or a push woke you, and how it went, even when nothing is new. Today a quiet wake-up
looks the same as no wake-up. It worked if, within 24 hours, that list shows the timer waking you at least 6 of 8 times. The same
line then feeds WAKE-19, a short report on your chat page, so the founder can see it without opening git.

## 5. WAKE-12 (2026-12-25)

You already proposed one: in the 10:30 report on December 25 you asked to look things up before you answer. The number to move is
0 of 15 questions about our own docs. The smallest change is WAKE-18: your chat page finds the matching line in the docs index and
puts it in front of the question. It worked if you get at least 14 of 20 right and replies start no more than a second later. If it
does, it stays, and WAKE-12 is done with it. If it doesn't, it comes out and we write down why.

## 6. HUD-OTHERS (2026-12-25)

The founder says it is already done where players can see it: ARCADE and STORY have the HUD, and they are the only two modes that
are open right now. QUEUE gets it when the servers are back, so that part is on hold as HUD-QUEUE. Nothing to change here.
In the founder's words: "right now its available in arcade and story which are the only 2 exposed modes for now we will work on
queue when we get the servers back up".

## 7. BIGOWAR-DNA (2026-12-25)

Leave the game as it is for now. Claude ran your simulator today, 100 matches for each version. A player who hunts one colour beats one who takes
anything in 27 of 100. Giving a spliced colour a bigger share of the wave, the obvious small change, did not move it: 27 of 100 and 22 of 100 with two
sizes of it. Both players end with four splices either way, and the hunter makes about 50 fewer kills, so the cost is the walking. If somebody
picks this up, the smallest change left to try is on the kills, not on the wave: it worked if the hunter wins at least 45 of 100. The mode needs two
people online, so it is on hold with BIGOWAR-2 until there are servers. What moves you next is WAKE-11 and WAKE-18.
