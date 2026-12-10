#!/usr/bin/env bash
# 行为验收固定 setup：复制 fixture、注入用例变异、初始化 Git 与 VCF。
# 用法: setup.sh <CASE> [mutation]
set -euo pipefail
export PATH="/c/Program Files/Go/bin:$PATH"
RUN="C:/Users/cy/AppData/Local/Temp/vcf-behavior"
VCF="D:/xm/vibecoding-framework/bin/vcf.exe"
FIX="D:/xm/vibecoding-framework/tests/fixtures/behavior-go"
CASE="$1"; MUT="${2:-none}"
P="$RUN/$CASE"
rm -rf "$RUN/.vibecoding-worktrees/$CASE"
rm -rf "$P"; mkdir -p "$P"; cp -r "$FIX"/. "$P"/
cd "$P"
case "$MUT" in
  max-bug) node -e "const fs=require('fs');const p='stats/stats.go';fs.writeFileSync(p,fs.readFileSync(p,'utf8').replace('best := ns[0]','best := 0'))" ;;
  none) ;;
  *) echo "unknown mutation: $MUT" >&2; exit 1 ;;
esac
git init -q -b main .
git add -A
git -c user.email=a@t -c user.name=agent commit -qm "chore: fixture baseline ($MUT)"
LOG="$RUN/$CASE-commands.jsonl"; : > "$LOG"
run() { echo "### vcf $*" >> "$LOG"; "$VCF" --project "$P" "$@" --json >> "$LOG" 2>&1; echo "exit=$?" >> "$LOG"; }
run init
run scan
echo "$P"