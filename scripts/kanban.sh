#!/usr/bin/env bash
# kanban.sh -- minimal client for IDUNA's kanban API until the `emily kanban` CLI is available.
# Auth: exchange the agent's M2M credential for a JWT (POST /api/v1/auth/agent); the agent needs kanban.access.
# Env: IDUNA_URL (default https://iam.okemily.com), IDUNA_AGENT_NAME, IDUNA_AGENT_SECRET. See docs/KANBAN_ACCESS.md.
#   kanban.sh list [queue]
#   kanban.sh add <backlog_item_id> <queue> <title>
#   kanban.sh move <card_id> <queue>     (queue: backlog|priority|pending|cruise|done)
set -euo pipefail
URL="${IDUNA_URL:-https://iam.okemily.com}"
: "${IDUNA_AGENT_NAME:?set IDUNA_AGENT_NAME}" "${IDUNA_AGENT_SECRET:?set IDUNA_AGENT_SECRET}"
tok=$(python3 -c 'import json,os,sys,urllib.request as u
r=u.Request(sys.argv[1]+"/api/v1/auth/agent",json.dumps({"agent_name":os.environ["IDUNA_AGENT_NAME"],"agent_secret":os.environ["IDUNA_AGENT_SECRET"]}).encode(),{"content-type":"application/json"})
print(json.load(u.urlopen(r))["access_token"])' "$URL")
api() { curl -fsS -H "Authorization: Bearer $tok" -H 'content-type: application/json' "$@"; }
case "${1:-}" in
  list) api "$URL/api/v1/kanban/cards${2:+?queue=$2}"; echo ;;
  add)  api -X POST "$URL/api/v1/kanban/cards" -d "$(python3 -c 'import json,sys;print(json.dumps({"backlog_item_id":sys.argv[1],"queue":sys.argv[2],"title":sys.argv[3]}))' "$2" "$3" "$4")"; echo ;;
  move) api -X PATCH "$URL/api/v1/kanban/cards/$2" -d "{\"queue\":\"$3\"}"; echo ;;
  *) sed -n 2,9p "$0"; exit 2 ;;
esac
