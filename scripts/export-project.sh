#!/usr/bin/env bash
# Export only tracked source from an application, including staged handoff docs.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
case ${1:-} in examples/crm|templates/default) ;; *) echo 'expected examples/crm or templates/default' >&2; exit 2;; esac
out=$(mktemp -d)
(
 cd "$1"
 git ls-files -z | tar -cf - --null -T -
) | tar -xf - -C "$out"
for f in AGENTS.md README.md .agents/skills/develop/SKILL.md docs/decisions/auth.md tests/e2e.mjs; do
 test -s "$out/$f"
done
if [ "$1" = examples/crm ]; then
 test -s "$out/docs/decisions/crm.md"
 test -s "$out/knowledge/crm.md"
fi
echo "$out"
