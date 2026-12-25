#!/usr/bin/env bash
# WAKE-4 test: no doc Emily is told to follow may send her to a dead machine, unless the
# file says near its top that it is history. Run from anywhere; exit 0 = pass.
set -uo pipefail
cd "$(dirname "$0")/.."
bad=0
for f in CLAUDE.md GEMINI.md GOLDEN.md docs/THE_EMILY_WAY.md docs/WHERE_EMILY_LIVES.md docs/REBOOT_RUNBOOK.md \
         gitops/CI_SETUP.md gitops/platform/vultr/README.md docs/KUBERNETES_SERVICE_MIGRATION_NORTHSTAR.md; do
  head -4 "$f" | grep -q 'History, not instructions' && continue
  hits=$(grep -nE 'kubectl|gcloud |svc/iduna|\.svc\.cluster\.local|iam\.okemily\.com|localhost:8080' "$f" | grep -vE 'Do not use|should be assumed|`iam.okemily.com`, `wotan')
  [ -n "$hits" ] && { echo "$f"; echo "$hits" | cut -c1-160; bad=1; }
done
grep -q '| WHERE-EMILY-LIVES |' context/golden-docs-index.md || { echo "not in the golden index"; bad=1; }
[ $bad = 0 ] && echo "pass: no live instruction points at a dead machine"
exit $bad
