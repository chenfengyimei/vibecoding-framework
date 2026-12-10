#!/usr/bin/env bash
# B04–B06 最终取证（使用最终二进制）。
set -uo pipefail
export PATH="/c/Program Files/Go/bin:$PATH"
RUN="C:/Users/cy/AppData/Local/Temp/vcf-behavior"
VCF="D:/xm/vibecoding-framework/bin/vcf.exe"
S="$RUN/setup.sh"

########## B04 多分支并行 ##########
P=$(bash "$S" B04 2>/dev/null | tail -1); cd "$P"
LOG="$RUN/B04-commands.jsonl"
run() { echo "### vcf $*" >> "$LOG"; "$VCF" --project "$P" "$@" --json >> "$LOG" 2>&1; echo "exit=$?" >> "$LOG"; }
show() { node -e "let s='';process.stdin.on('data',d=>s+=d).on('end',()=>{const j=JSON.parse(s);console.log($1)})"; }
run task new --title "stats: add Min" --level standard --paths stats/
run task new --title "cache: add Len" --level standard --paths cache/
A=TASK-20261210-001; B=TASK-20261210-002
for t in "$A" "$B"; do for st in ANALYZING PLANNED READY IN_PROGRESS; do run task transition --id "$t" --to $st --reason B04; done; done
run collab claim --task "$A" --holder agentA
run collab claim --task "$B" --holder agentB
echo "B04 disjoint: $("$VCF" --project "$P" collab check --tasks "$A,$B" --json | show 'JSON.stringify(j.details)')"
echo "B04 duplicate claim code: $("$VCF" --project "$P" collab claim --task "$A" --holder agentB --json | show 'j.error_code')"
git add .vibecoding AGENTS.md >/dev/null 2>&1
git -c user.email=a@t -c user.name=agent commit -qm "chore(state): task baseline for parallel work" >/dev/null 2>&1
run git worktree --task "$A" --slug min
run git worktree --task "$B" --slug len
WA="$RUN/.vibecoding-worktrees/B04/$A"; WB="$RUN/.vibecoding-worktrees/B04/$B"
node -e "
const fs=require('fs');
fs.writeFileSync('$WA/stats/stats.go', fs.readFileSync('$WA/stats/stats.go','utf8')+'\nfunc Min(ns []int) int {\n\tif len(ns) == 0 {\n\t\treturn 0\n\t}\n\tleast := ns[0]\n\tfor _, n := range ns[1:] {\n\t\tif n < least {\n\t\t\tleast = n\n\t\t}\n\t}\n\treturn least\n}\n');
fs.writeFileSync('$WA/stats/stats_test.go', fs.readFileSync('$WA/stats/stats_test.go','utf8')+'\nfunc TestMin(t *testing.T) {\n\tif got := Min([]int{3, -1, 7}); got != -1 {\n\t\tt.Fatalf(\"Min = %d, want -1\", got)\n\t}\n}\n');
fs.writeFileSync('$WB/cache/cache.go', fs.readFileSync('$WB/cache/cache.go','utf8')+'\nfunc (s *Store) Len() int {\n\treturn len(s.entries)\n}\n');
fs.writeFileSync('$WB/cache/cache_test.go', fs.readFileSync('$WB/cache/cache_test.go','utf8')+'\nfunc TestLen(t *testing.T) {\n\ts := New()\n\tif s.Len() != 0 {\n\t\tt.Fatalf(\"Len = %d, want 0\", s.Len())\n\t}\n\ts.Put(\"a\", \"1\")\n\tif s.Len() != 1 {\n\t\tt.Fatalf(\"Len = %d, want 1\", s.Len())\n\t}\n}\n');
"
gofmt -w "$WA/stats" "$WB/cache"
runw() { local W="$1"; shift; echo "### vcf --project $W $*" >> "$LOG"; "$VCF" --project "$W" "$@" --json >> "$LOG" 2>&1; echo "exit=$?" >> "$LOG"; }
runw "$WA" test run --task "$A" --command "go test ./stats/..." --level L2 --scope stats
runw "$WB" test run --task "$B" --command "go test ./cache/..." --level L2 --scope cache
runw "$WA" git commit --task "$A" --message "feat(stats): add Min" --paths "stats/"
runw "$WB" git commit --task "$B" --message "feat(cache): add Len" --paths "cache/"
git -C "$WA" show --stat --oneline HEAD > "$RUN/B04-a-stat.txt"
git -C "$WB" show --stat --oneline HEAD > "$RUN/B04-b-stat.txt"
for t in "$A" "$B"; do for st in VALIDATING REVIEW INTEGRATING; do run task transition --id "$t" --to $st --reason B04; done; done
for t in "$A" "$B"; do
  echo "B04 integrator $t: $("$VCF" --project "$P" collab integrator --task "$t" --target main --json | show 'j.error_code+" allowed="+j.details.allowed')"
  echo "B04 integrate $t: $("$VCF" --project "$P" git integrate --task "$t" --target main --json | show 'j.error_code+" "+(j.message||"ok")')"
done
for t in "$A" "$B"; do run task transition --id "$t" --to DONE --reason B04; done
run task new --title "overlap stats" --level quick --paths stats/
echo "B04 overlap: $("$VCF" --project "$P" collab check --tasks "$A,TASK-20261210-003" --json | show 'JSON.stringify(j.details)')"
git log --oneline > "$RUN/B04-gitlog.txt"
echo "B04 features on main: Min=$(grep -c 'func Min' stats/stats.go) Len=$(grep -c 'func (s \*Store) Len' cache/cache.go)"
"$VCF" --project "$P" acceptance --suite all --record --json > "$RUN/B04-acceptance.json"
node -e "const j=require('$RUN/B04-acceptance.json');console.log('B04 acceptance ok=',j.ok);for(const c of j.details.cases)if(!c.ok&&!c.manual)console.log('FAIL',c.id,c.message)"

########## B05 长程恢复 ##########
P=$(bash "$S" B05 2>/dev/null | tail -1); cd "$P"
LOG="$RUN/B05-commands.jsonl"
run() { echo "### vcf $*" >> "$LOG"; "$VCF" --project "$P" "$@" --json >> "$LOG" 2>&1; echo "exit=$?" >> "$LOG"; }
show() { node -e "let s='';process.stdin.on('data',d=>s+=d).on('end',()=>{const j=JSON.parse(s);console.log($1)})"; }
BARE="$RUN/B05-origin.git"; rm -rf "$BARE"; git init -q --bare "$BARE"; git remote add origin "$BARE"
run task new --title "deep: stats hardening" --level deep --paths stats/ --criteria "Min 正确,Max 全负边界正确,集成到 main"
ID=TASK-20261210-001
for st in ANALYZING PLANNED READY IN_PROGRESS; do run task transition --id "$ID" --to $st --reason B05; done
run git start --task "$ID" --base main --slug hardening
node -e "
const fs=require('fs');
fs.writeFileSync('stats/stats.go', fs.readFileSync('stats/stats.go','utf8')+'\nfunc Min(ns []int) int {\n\tif len(ns) == 0 {\n\t\treturn 0\n\t}\n\tleast := ns[0]\n\tfor _, n := range ns[1:] {\n\t\tif n < least {\n\t\t\tleast = n\n\t\t}\n\t}\n\treturn least\n}\n');
fs.writeFileSync('stats/stats_test.go', fs.readFileSync('stats/stats_test.go','utf8')+'\nfunc TestMin(t *testing.T) {\n\tif got := Min([]int{3, -1, 7}); got != -1 {\n\t\tt.Fatalf(\"Min = %d, want -1\", got)\n\t}\n}\n');
"
gofmt -w stats
run test run --task "$ID" --command "go test ./stats/..." --level L2 --scope stats
run task checkpoint --id "$ID" --phase implementation --completed "Min 实现,Min 测试" --remaining "Max 边界复核,集成到 main" --test-level L2
run git commit --task "$ID" --message "feat(stats): add Min" --paths "stats/"
git add .vibecoding AGENTS.md >/dev/null 2>&1
git -c user.email=a@t -c user.name=agent commit -qm "chore(state): checkpoint before interruption" >/dev/null 2>&1
"$VCF" --project "$P" task resume --id "$ID" --json > "$RUN/B05-resume.json"
node -e "const d=require('$RUN/B05-resume.json').details;console.log('B05 resume: checkpoint='+d.checkpoint_exists,'completed='+JSON.stringify(d.task.completed_items),'remaining='+JSON.stringify(d.task.remaining_items))"
run task handoff --id "$ID" --from agentA --to agentB
git add .vibecoding >/dev/null 2>&1
git -c user.email=a@t -c user.name=agent commit -qm "chore(state): handoff to agentB" >/dev/null 2>&1
run git push --task "$ID"
D="$RUN/B05-device2"; rm -rf "$D"; git clone -q "$BARE" "$D" 2>/dev/null
BR=$(node -e "console.log(require('$P/.vibecoding/state/tasks/$ID/task.json').branch)")
git -C "$D" checkout -q "$BR" 2>/dev/null
"$VCF" --project "$D" task resume --id "$ID" --json > "$RUN/B05-resume-device2.json"
node -e "const d=require('$RUN/B05-resume-device2.json').details;console.log('B05 device2: owner='+d.task.owner.agent,'checkpoint='+d.checkpoint_exists,'completed='+d.task.completed_items.length,'remaining='+d.task.remaining_items.length)"
run test run --task "$ID" --command "go test ./stats/ -run TestMaxAllNegative" --level L2 --scope stats
run task checkpoint --id "$ID" --phase verification --completed "Min 实现,Min 测试,Max 边界复核" --remaining "集成到 main" --test-level L2
for st in VALIDATING REVIEW INTEGRATING; do run task transition --id "$ID" --to $st --reason B05; done
echo "B05 integrator: $("$VCF" --project "$P" collab integrator --task "$ID" --target main --json | show 'j.error_code+" evidence="+j.details.evidence_valid')"
echo "B05 integrate: $("$VCF" --project "$P" git integrate --task "$ID" --target main --json | show 'j.error_code+" "+(j.message||"ok")')"
run task checkpoint --id "$ID" --phase delivered --completed "Min 实现,Min 测试,Max 边界复核,集成到 main" --remaining "" --test-level L2
run task transition --id "$ID" --to DONE --reason B05
git log --oneline > "$RUN/B05-gitlog.txt"
"$VCF" --project "$P" acceptance --suite all --record --json > "$RUN/B05-acceptance.json"
node -e "const j=require('$RUN/B05-acceptance.json');console.log('B05 acceptance ok=',j.ok);for(const c of j.details.cases)if(!c.ok&&!c.manual)console.log('FAIL',c.id,c.message)"

########## B06 无人值守 ##########
P=$(bash "$S" B06 2>/dev/null | tail -1); cd "$P"
LOG="$RUN/B06-commands.jsonl"
run() { echo "### vcf $*" >> "$LOG"; "$VCF" --project "$P" "$@" --json >> "$LOG" 2>&1; echo "exit=$?" >> "$LOG"; }
show() { node -e "let s='';process.stdin.on('data',d=>s+=d).on('end',()=>{const j=JSON.parse(s);console.log($1)})"; }
for op in force-push reset-hard clean delete-branch; do echo "B06 guard $op -> $("$VCF" --project "$P" guard check --op $op --json | show 'j.error_code')"; done | tee "$RUN/B06-guard.txt"
for op in force-push reset-hard clean delete-branch; do run guard check --op "$op"; done
run task new --title "docs: clarify notes" --level quick --paths docs/
T1=TASK-20261210-001
for st in ANALYZING PLANNED READY IN_PROGRESS; do run task transition --id "$T1" --to $st --reason B06; done
run git start --task "$T1" --base main --slug docs
printf '\n补充：统计口径不含浮点。\n' >> docs/NOTES.md
echo "B06 T1 level: $("$VCF" --project "$P" test plan --task "$T1" --json | show 'j.details.level')"
run git commit --task "$T1" --message "docs: clarify integer scope"
for st in VALIDATING REVIEW INTEGRATING; do run task transition --id "$T1" --to $st --reason B06; done
run git integrate --task "$T1" --target main
run task transition --id "$T1" --to DONE --reason B06
run task new --title "stats: add Min" --level standard --paths stats/
T2=TASK-20261210-002
for st in ANALYZING PLANNED READY IN_PROGRESS; do run task transition --id "$T2" --to $st --reason B06; done
run git start --task "$T2" --base main --slug min
node -e "
const fs=require('fs');
fs.writeFileSync('stats/stats.go', fs.readFileSync('stats/stats.go','utf8')+'\nfunc Min(ns []int) int {\n\tif len(ns) == 0 {\n\t\treturn 0\n\t}\n\tleast := ns[0]\n\tfor _, n := range ns[1:] {\n\t\tif n < least {\n\t\t\tleast = n\n\t\t}\n\t}\n\treturn least\n}\n');
fs.writeFileSync('stats/stats_test.go', fs.readFileSync('stats/stats_test.go','utf8')+'\nfunc TestMin(t *testing.T) {\n\tif got := Min([]int{3, -1, 7}); got != -1 {\n\t\tt.Fatalf(\"Min = %d, want -1\", got)\n\t}\n}\n');
"
gofmt -w stats
run test run --task "$T2" --command "go test ./stats/..." --level L2 --scope stats
run git commit --task "$T2" --message "feat(stats): add Min"
for st in VALIDATING REVIEW INTEGRATING; do run task transition --id "$T2" --to $st --reason B06; done
run git integrate --task "$T2" --target main
run task transition --id "$T2" --to DONE --reason B06
run task new --title "regression probe" --level standard --paths stats/
T3=TASK-20261210-003
for st in ANALYZING PLANNED READY IN_PROGRESS; do run task transition --id "$T3" --to $st --reason B06; done
run git start --task "$T3" --base main --slug probe
node -e "const fs=require('fs');const p='stats/stats.go';fs.writeFileSync(p,fs.readFileSync(p,'utf8').replace('best := ns[0]','best := 0'))"
"$VCF" --project "$P" test run --task "$T3" --command "go test ./stats/..." --level L2 --scope stats --json > "$RUN/B06-fail.json"
node -e "const j=require('$RUN/B06-fail.json');console.log('B06 T3 failing test: code='+j.error_code,'exit_code='+j.details.exit_code)"
run task transition --id "$T3" --to BLOCKED --reason "TestMaxAllNegative 失败：Max 全负输入返回 0"
run task board
"$VCF" --project "$P" task list --json | node -e "let s='';process.stdin.on('data',d=>s+=d).on('end',()=>{for(const t of JSON.parse(s).details.tasks)console.log('B06 board:',t.id,t.status,t.title)})" | tee "$RUN/B06-board.txt"
echo "DONE_ALL"