#!/usr/bin/env bash
# clientlogs.sh -- read native-app crash/diagnostic reports from IDUNA's unified log (type=client.log).
# Apps POST them automatically (POST /api/v1/client-logs); this needs an agent with logs.read.
# Env: IDUNA_URL (default https://iam.okemily.com), IDUNA_AGENT_NAME, IDUNA_AGENT_SECRET.
#   clientlogs.sh [app] [count]     newest first, default app shankpit_og, default 3
set -euo pipefail
URL="${IDUNA_URL:-https://iam.okemily.com}"; APP="${1:-shankpit_og}"; N="${2:-3}"
: "${IDUNA_AGENT_NAME:?set IDUNA_AGENT_NAME}" "${IDUNA_AGENT_SECRET:?set IDUNA_AGENT_SECRET}"
body=$(python3 -c 'import json,os;print(json.dumps({"agent_name":os.environ["IDUNA_AGENT_NAME"],"agent_secret":os.environ["IDUNA_AGENT_SECRET"]}))')
tok=$(curl -fsS -X POST -H 'content-type: application/json' -d "$body" "$URL/api/v1/auth/agent" | python3 -c 'import json,sys;print(json.load(sys.stdin)["access_token"])')
curl -fsS -H "Authorization: Bearer $tok" -G "$URL/services/search/jobs" --data-urlencode "search=type=client.log source=$APP" |
python3 -c '
import json,sys
n=int(sys.argv[1]); r=json.load(sys.stdin).get("results",[])
for e in r[-n:][::-1]:
    d=e.get("data") or e.get("event") or {}
    if isinstance(d,str): d=json.loads(d)
    print("=== %s  %s  v%s  %s" % (e.get("occurred_at") or e.get("time"), d.get("kind"), d.get("version"), d.get("device")))
    print(d.get("log","")[:6000])
if not r: print("(no reports)")
' "$N"
