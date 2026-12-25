#!/usr/bin/env bash
# Export only tracked source from an application, including licenses and agent instructions.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
case ${1:-} in examples/crm|templates/default) ;; *) echo 'expected examples/crm or templates/default' >&2; exit 2;; esac
out=$(mktemp -d)
(
 cd "$1"
 git ls-files -z -- . ':(exclude)go.work' ':(exclude)go.work.sum' | tar -cf - --null -T -
) | tar -xf - -C "$out"
for f in AGENTS.md README.md .agents/skills/develop/SKILL.md LICENSE NOTICES.txt THIRD_PARTY.md server/auth_test.go tests/e2e.mjs; do
 test -s "$out/$f"
done
if [ "$1" = examples/crm ]; then
 test -s "$out/server/scope_test.go"
 test -s "$out/knowledge/crm.md"
fi
cmp LICENSE "$out/LICENSE"
test ! -e "$out/docs"
echo "$out"
