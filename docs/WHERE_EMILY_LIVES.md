# Where Emily lives

*One page, kept true. If another doc disagrees with this one about hosting, this one wins. Last checked: 2026-12-25.*

**There are no servers.** Google Cloud was shut down for billing on 2026-11-26. The Vultr boxes that replaced it
(IDUNA, WOTAN, the game box) were taken down on 2026-12-25 when the credits ran out (founder, real-time). Nothing at
`okemily.com`, `iam.okemily.com`, `wotan.okemily.com` or `play.okemily.com` should be assumed to answer.

## What Emily has

| Part of her | Where it is | Cost |
|---|---|---|
| Body: `emily-agent --cron`, one cycle per run | `.github/workflows/emily-heartbeat.yml`, every 3 hours and whenever she gets an answer or news. Each wake-up leaves a line in `emily-memory/heartbeat/wakeups.json`. With no API key she runs `emily-agent/keyless.go`. | $0 |
| Priorities | `GOLDEN.md`, rebuilt from `BACKLOG.md` by `emily backlog compress` | $0 |
| Memory | files in git: `emily-memory/heartbeat/` (state, decisions, Apples as JSON files), `emily-memory/cycle-log.md` | $0 |
| Hearing | any JSON file with a `summary` added to `signals/observations/` as `YYYY-MM-DDTHHMMSSZ-name.json` | $0 |
| Voice | the fine-tuned GPT-2 in `gpt2-alpine-c`, run with `emily gpt2 start`, in the browser at https://emilyspringerton.github.io/gpt2-alpine-c/ (chat model), and at https://huggingface.co/emilyspringerton/emily-gpt2. It cannot plan and gets facts wrong. | $0 |
| Thinking | she asks one question at a time in `emily-memory/heartbeat/question.md`; a Claude chat that the founder starts by saying "go" writes `answer.md`. There is no funded API key. | $0 extra |

## Rules while there is no server

- Do not wait for IDUNA. If a protocol says "file an Apple" or "run `emily observe`", record the same facts in `BACKLOG.md`
  and `CHANGELOG.md` and write "Apple pending".
- Do not use `kubectl`, `gcloud`, `ssh` or any `/home/fatbaby/...` path. Those machines are gone. Use paths relative to the
  repo, or `EMILY_ROOT`.
- Work is safe only once it is pushed to `main`.
- Never put a key, token or password in a chat, a doc or a repo.
- Anything that costs money needs the founder's yes first.

## If servers come back

Bring-up notes still work as a starting point: `IDUNA/ops/vultr/README.md`, `WOTAN/ops/vultr/README.md`,
`WOTAN/ops/deploy/README.md`, and `gitops/platform/vultr/README.md` for Kubernetes. A new IDUNA starts empty, so
restore the founder's own backup first if one exists. Issue every key again. Then update this page before anything else.
