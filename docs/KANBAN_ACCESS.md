# Kanban access (IDUNA)

Work is driven from the kanban (`CLAUDE.md` rule 9): board at `/admin/kanban`, agent/CLI API at `/api/v1/kanban/cards`.

## How auth works
1. The API needs a JWT whose permissions include `kanban.access`.
2. An agent gets one by posting its M2M credential (`agent_name`, `agent_secret`) to `POST /api/v1/auth/agent`.
3. The agent (normally `EMILY-PRIME`) must therefore (a) exist and be ACTIVE, (b) have a credential set, and
   (c) be granted `kanban.access`. A fresh IDUNA deployment starts with none of (b) and (c), so every API call returns
   403 until an admin does both in the Back Office (`/admin/agents`: set the credential, then grant the permission).
4. The secret is shown once when set; later it can be revealed again from the agents page by an admin. Keep it in the
   environment of whatever runs the agent; never put it in a commit, doc or log.

## Using it
`EMILY/scripts/kanban.sh` wraps the token exchange and the card calls (`list`, `add`, `move`) with the agent
credential taken from environment variables, until the `emily kanban` CLI is available again.

## Lanes
backlog -> priority -> pending -> done. New founder request: BACKLOG.md intake, then a card in priority, then work.
Finished cards go to pending; at sprint end they move to done (`PATCH {"queue":"done"}` archives the BACKLOG.md line).
