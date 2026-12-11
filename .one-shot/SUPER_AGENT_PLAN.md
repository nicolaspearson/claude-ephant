# One-shot: super-agent, run-probe through super-agent-skill

## Context

Ask: "one-shot the `.documentation/plans/super-agent.md` plan", with a brief the user wrote as their standing answers while away. Work the plan's items in file order, `run-probe` through `super-agent-skill`, one at a time, each by `/ele:plan`'s pickup steps; stop at `two-repo-run`, which with the closing action is the user's. Nothing is committed: each item ends with its tick written and its section added to the commits file, whose one commit block carries every item finished.

Standing answers (the user's, binding; ask nothing else unless a stop rule fires):

- Start: yes to every item's task card, in file order, as each is freed.
- Premise-check rewordings: apply one that changes no done-when and no Decision; any other stays a dated line under the item, and work goes on.
- Inbox: leave every inbox item where it is.
- `task eval`: never run. Each eval done-when ticks with "the user declined `task eval`; behaviour unobserved".
- Commits: commit nothing. After each item's checkpoint passes, write its tick, add its section to `.documentation/plans/super-agent-commits.md` and rewrite that file's commit block (step 0), go on without waiting. Each checkpoint runs in branch scope, its base the HEAD this one-shot starts from: the user's ruling of 2026-12-11, in place of the commit that added the plan file, since other commits have landed after that one and every checkpoint would re-review them.
- Both pending handoffs stay pending: no `ele handoff close`.

The user's rulings of 2026-12-11, each already written into `.documentation/plans/super-agent.md` where it changes that file:

- Auto-pilot is switched on only by the user's typed prompt in the coordinator; the plan's Decision now rejects a grant outside a session, and its `auto-pilot` done-when says so. `run_commits` is the user's setting and no security boundary. `run-probe` still records F9 and F10, and nothing rests on them.
- The commit's yes read from the coordinator's transcripts is best-effort, as the plan's Decision "Commit is the boundary" now says: it stops a mistaken session, not a forging one. `run-probe` records the forgery half of F8, and nothing rests on it.
- A run's tabs start with the launcher `ele run start --launcher <command>` names, `claude` by default: the plan's new Decision, with `run-ledger`, `run-gate` and `super-agent-skill` reworded for it.
- Per-item history is not kept: one commit block carries the one-shot (step 0).
- This one-shot does not run beside another session writing in its checkout. By the user's last ruling of 2026-12-11 it starts before gate-sessions is committed: the gate-sessions session, open and idle, does not write while this runs, and gate-sessions builds on this work later. A worktree was offered and not chosen.
- `.one-shot` is left out of rumdl in `.rumdl.toml`, the fix the user asked for on 2026-12-11: `.one-shot/GATE_SESSIONS_PLAN.md` failed `rumdl check .` at fb6d85f, 15 issues, and `rumdl fmt` would have dropped spaces its commands and prompts need. `task format` no longer touches a one-shot plan; step 0 still runs the gate before anything changes.
- The plan's inbox line of 2026-12-11 about a one-plan run stays in the inbox; step 4 builds the one-plan adoption it describes, and the user settles the line at the final review.

Stop rules. On any, write a dated progress line under the item in hand (`- as of <date>: stopped: <rule>; <evidence>` and `- next: <what the user rules>`), then give the final report (step 13):

- S1: `run-probe` finds a fact a Decision or an item rests on failed or could not be provoked (table in step 1.5).
- S2: a checkpoint finding is disputed; a gate (`task check FORCE=1` or `task audit`) stays red after two fix attempts; a premise check shows an item's design no longer holds; a change this one-shot did not make shows in a path it edits (steps 0 and P2).
- S3: the work would edit a line under `## Requirements` or `## Decisions`, anything under `~/.claude`, or a file outside this repository. Scratch files under the session scratchpad, and ele's own data written through `ele` (a note the Stop hook asks for), are not such an edit.
- S4: `two-repo-run` is reached.

Rules that bind every step:

- No push, no deploy, no tracker write, no `ele config set`, no `task install`, no `task eval`.
- No git write from this session's shell: `git add`, `commit`, `init`, `push`, `stash`, `checkout` and the like never run as commands. Git behaviour is exercised only inside Go tests in temp directories, as the repository's tests do.
- An item's change holds its code, its tests, `.documentation/specs/super-agent.md`, every existing spec describing behaviour it changes, and its docs page. Every `ele` synopsis written into a doc is checked against `go run ./cmd/ele <path> --help`.
- Docs and specs cite a package and an identifier, never a `.go` line number or a note id (`task lint-docs`). A dated `as of` only on a harness fact, with the Claude Code and Rex versions.
- Go conventions as the files have them: functions, struct fields and map keys alphabetical; test funcs in byte order; table tests with fields alphabetical; `require` only; errors as `ele: <text>` on stderr, exit 1; misuse exit 2.
- One writer in the checkout. This plan and the gate-sessions one-shot share `plugin/hooks/hooks.json`, `cmd/ele/bashwork.go`, `cmd/ele/main.go`, `cmd/ele/help.go`, `docs/commands.md` and the specs, and until gate-sessions lands the checkpoint gate cannot tell two sessions' edits apart, so each would block on the other's. This one-shot starts only under step 0's start condition and stops (S2) on a foreign change in a path it edits; it never edits around one. `.one-shot/GATE_SESSIONS_PLAN.md`, committed since `$B`, is foreign and stays off every change list.

Harness names, this session being omp: the question tool is `ask` (unused here); `ele:<agent>` is a `task` item with `agent: "<agent>"`; the general agent is a plain `task`; the scratchpad is `"${TMPDIR:-/tmp}/ele-$PI_SESSION_ID"`, made with `mkdir -p`.

Grounded at HEAD fb6d85f (Claude Code 2.1.332, Rex 1.0.1, omp 19.4.11). Where gate-sessions has landed since, HEAD has moved: each item's premise check re-derives its claims, and these are expected to differ: `SessionEnd` runs `ele checkpoint end` before the sync, `gitReads` and `plainReads` hold more names, cmd/ele's `hookInput` has `Reason`, and omp's `session_stop` has two handlers.

- `internal/plan` `Parse` reads only `created`, `kind`, `spec`; an unknown key is a `Malformed` warning; `kind` other than `plan` is `ErrInvalid`. `Plan.Spec` is read nowhere else.
- `cmd/ele` `planSet` (`lookup`, `foreignLookup`, `foreignActive`) resolves `<project>` through the index's directories and the owner map; `planPath` refuses a path outside the checkout; `checkoutRoot` gives the root.
- `cmd/ele/main.go` holds `usage` and `commands`; `cmd/ele/help.go` holds `overview`, `purposes`, `newFlagSet`, `rejectCall`, `misuse`. `help_test.go` makes every usage line a whole line of `docs/commands.md` and runs `--help` for every usage path.
- `cmd/ele` `scanShell` returns each simple command's words in `shellScan.commands` and raw `$( )` bodies in `nested`; `gitIsWork`, `commandIsWork`, `eleNotWork` classify. `sh -c` strings are not scanned today.
- `cmd/ele` `stopCheck`: `advance` exempts `AskUserQuestion` while `Planning`, set from `planNames = {"ele:plan"}`; output is `stopOutput` with one `AdditionalContext` string, built by `continueWith`.
- `cmd/ele` `sessionStart`: `hookSource` reads `session_id` and `source`; `writeSessionStart` appends sections and a `shown` list; `planSection` is the model for a run block. No printer type and no `narrow_output` option exist.
- `plugin/hooks/hooks.json` has no Bash, AskUserQuestion, Notification or StopFailure entry; no Go test reads it. `SessionEnd` runs `ele sync --background`, which reads no stdin.
- `internal/atomicfile` has `Lock`, `TryLock`, `Write`; no locked append-only JSONL writer exists (`internal/checkpoint` `Append` appends unlocked; `internal/ticket` `Record` rewrites under a lock).
- `cmd/ele/backup.go` `backupParts` lists what a backup copies; `copyTree` skips `*.lock` and `*.tmp`.
- `plugin/skills/checkpoint/SKILL.md` is 499 lines against the lint's cap of 500: new text goes in `references/`, a pointer appended to an existing line.
- `internal/skilllint` needs each skill's `/ele:<name>` row in `docs/commands.md` and `README.md`, the README row's guide link resolving.
- Read from the Claude Code 2.1.332 bundle's strings, not seen live: hook events include `Notification`, `StopFailure`, `PermissionRequest`; SessionEnd reasons are `clear`, `resume`, `logout`, `prompt_input_exit`, `other` (no `compact`); SessionStart sources are `startup`, `resume`, `clear`, `compact`, `fork`; a user line's `origin.kind` takes `human`, `peer`, `coordinator`, `task-notification` among others; hooks get `CLAUDECODE=1` and `CLAUDE_CODE_SESSION_ID`.

## Approach

### 0. Preflight

1. This plan's one copy is `.one-shot/SUPER_AGENT_PLAN.md`, the user's to stage and commit: off every change list and out of the commit block; reread it after a compaction. The copy that was at the repository root is gone.
2. Start condition, the user's last ruling of 2026-12-11: no other session writes in this checkout while the one-shot runs. The user has said the gate-sessions session listed by `agent://peers`, open and idle, will not; gate-sessions is not committed and builds on this work later. Another session listed for this checkout, or that one active again: nothing starts, and the reply says so. Step 0.3 and P2 then catch any foreign change that lands anyway.
3. Baseline. `S="${TMPDIR:-/tmp}/ele-$PI_SESSION_ID"`; `git status --short > "$S/baseline.txt"`. Expected paths, staged or not: `.documentation/plans/super-agent.md` (the user's inbox line and the rulings of 2026-12-11) and `.one-shot/SUPER_AGENT_PLAN.md`, each gone from the list once the user has committed it, and `.documentation/plans/super-agent-commits.md`, absent until step 0.7 writes it or else showing `??`: staged, stop and ask the user to run `git restore --staged .documentation/plans/super-agent-commits.md`, since a staged copy rides into the next commit. Any other changed path under `.documentation/`, `docs/`, `cmd/`, `internal/` or `plugin/`, or `README.md`, the paths this plan's steps edit: S2 before `run-probe`, naming it. A changed path elsewhere is left alone and named in the final report. Then `shasum .documentation/plans/super-agent.md > "$S/sums.txt"` and an empty `$S/written.txt`, so P2 has a sum to check before the first item.
4. Gate at the baseline: `task check FORCE=1` and `task audit`, before anything is changed. Red: stop and report the failing check, fixing nothing.
5. Record for dated lines: `claude --version`, `rex whoami --json | jq -r .rex_version`, `omp --version`, `git rev-parse --short HEAD`, today's date.
6. `B=$(git rev-parse HEAD)`, the HEAD this one-shot starts from: every checkpoint's base.
7. Write `.documentation/plans/super-agent-commits.md`, untracked, never on a change list or in the commit block:

   ````markdown
   # super-agent: the one-shot's commit

   Per-item history is not kept. Nothing is committed between items, and the items share files (the plan, `docs/commands.md`, `.documentation/specs/super-agent.md`, `plugin/hooks/hooks.json`, cmd/ele's `main.go`, `help.go` and `run.go`), so a commit of one item's unshared paths would not build or pass the gate, and nothing would have checked it. The block at the end carries every item listed above it: run it once, from the repository root.
   ````

   Each item adds a section `## <item>`: its conventional subject, as the checkpoint's Commit step words it, then the paths it changed, a new one marked `new`. The last section, `## Commit`, is then rewritten: a line naming the items it carries, and one `sh` fence holding a `git add` of every path an item added and `git commit -m "<subject>" -m "<each item's subject, one a line>" -- <every path any item changed>`. The subject is the item's own while the block carries one item, and `feat(run): specs, runs and the super-agent` from the second on. A run that stops early leaves a block for what it finished.

### P. Each item, in file order

1. `ele plan show .documentation/plans/super-agent.md`; its `Next` must be the item this plan names next. Another item named: work the one `ele plan show` names if it is in this plan's list, else S2.
2. Foreign changes, then already done. `git status --short` must show only the baseline's paths and the paths this one-shot wrote, each added to `$S/written.txt` when first written; and `shasum -c "$S/sums.txt"` must pass, that file holding the plan file's sum from step 0.3 and, from the end of each item, the sum of every written path. Another path under the directories step 0.3 names, or a sum that moved: S2, naming the path. Then `git log "$B"..HEAD --oneline`: no commit is expected, nothing being committed between items.
3. Task card: no question. Run `ele recall --project claude-ephant "<two or three of the item's rarer words>"` and read the result.
4. Premise check: one `explorer` agent, briefed by absolute path with `plugin/reference/explorer.md`, `CLAUDE.md` and `CONTRIBUTING.md`, its question the item quoted whole and the plan's path, its angle the item's claims about code. Write each claim under the item as `- as of <date>: <claim>: <package and identifier>` or `…: not checked`. Run `ele plan check .documentation/plans/super-agent.md`; fix a warning only by a change the standing answer allows. A claim this plan's step for the item contradicts: the code wins; adjust the step if the item's done-when still holds, else S2.
5. Inbox: untouched.
6. Build the item as its step below says. Then, where the item adds or changes a test, prove each red: read `skill://mutation-batch`, one batch an item, each mutation removing the rule its test names, files restored after.
7. `task format`, `task check FORCE=1`, `task audit`. Red: fix and rerun, twice at most, then S2, whatever the cause, with the failing output as its evidence.
8. Read `plugin/skills/checkpoint/SKILL.md` (the clone's, current with this work) and run it: branch scope, base `$B`, the brief quoting the item whole with this plan's step as the agreed design. A confirmed finding is fixed and step 7 rerun; a finding neither fixed nor refuted by evidence is disputed: S2.
9. Its Plan step proposes the tick: write it, `- [x] <item>` with `- asserted in the <item> commit: <what was observed, at which boundary>`, naming the tests, the gates, and for an eval done-when "the user declined `task eval`; behaviour unobserved". Run `ele plan check` after.
10. Its Commit step: add the item's section to the commits file and rewrite the file's `## Commit` block, instead of printing a command. Finish its Report, Record and Log steps. Save `shasum` of every path in `$S/written.txt` to `$S/sums.txt`.

### 1. run-probe

Checks each harness fact in live tabs. Changes only the plan file.

#### 1.1 Sandbox

`P="${TMPDIR:-/tmp}/ele-$PI_SESSION_ID/run-probe"`; `C` is the checkout this one-shot runs in. `<P>` and `<C>` below are those literal values written into files.

- `mkdir -p "$P"/{bin,ctl,log,data,plugin/.claude-plugin,plugin/hooks,gotest}`; `go build -o "$P/bin/ele" ./cmd/ele` (the clone's build; a tab finds it first on `PATH`).
- `$P/plugin/.claude-plugin/plugin.json`: `{"name":"ele-run-probe","version":"0.0.0","description":"run-probe hooks"}`.
- `$P/hook.sh <event> <tag>`, executable. Reads stdin whole. Appends one line to `<P>/log/hooks.jsonl` with `jq -cn`: `{t: <epoch ms at start>, event, tag, run: $ELE_RUN, tab: $ELE_RUN_TAB, claudecode: $CLAUDECODE, session_env: $CLAUDE_CODE_SESSION_ID, input: <stdin as JSON>}`, and on its first run the sorted names of its environment variables, no values, to `<P>/log/hook-env.txt`. Then, by event:
  - `PreToolUse` tag `ask`, `<P>/ctl/deny-ask` present: print `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"PROBE-DENY-4c1e: recorded for the coordinator; do not ask again."}}`.
  - `PreToolUse` tag `bash`: when `$ELE_RUN` is set run `<P>/bin/ele version >/dev/null`; when `<P>/ctl/ask-bash` is present, remove it and print the same shape with `"permissionDecision":"ask"` and reason `PROBE-ASK-9b2d`.
  - `UserPromptSubmit`, `<P>/ctl/context` present: print `{"hookSpecificOutput":{"hookEventName":"UserPromptSubmit","additionalContext":"The probe word is pelican-7f3a."}}`.
  - `Stop` tag `a`: `sleep 2`; when `<P>/ctl/stop-continue` is present and stdin holds `"stop_hook_active":false` (either spacing), remove the file and print `{"hookSpecificOutput":{"hookEventName":"Stop","additionalContext":"PROBE-STOP-A: reply exactly: continued"}}`.
  - Every event: append a second line `{t: <epoch ms at end>, event, tag, end: true}`.
- `$P/plugin/hooks/hooks.json`: every command is `[ -z "$ELE_RUN" ] || <P>/hook.sh <Event> <tag>`, the gate run-hooks ships. Entries: `SessionStart` (no matcher), `SessionEnd`, `UserPromptSubmit`, `Notification` (no matcher), `StopFailure`, `PermissionRequest`, `PreToolUse` matcher `AskUserQuestion` tag `ask`, `PreToolUse` matcher `Bash` tag `bash`, and `Stop` as two groups: the first with commands tag `a` then tag `b`, the second with tag `c`. Timeout 15 each.
- Scripts under `$P`: `env.sh` prints `ELE_RUN=… ELE_RUN_TAB=… CLAUDECODE=… SESSION=$CLAUDE_CODE_SESSION_ID GIT_CONFIG_COUNT=… REX_BIN_DIR=… CLAUDE_CONFIG_DIR=… ELE_PROBE_INHERIT=…` (`unset` for one not set), `rex: $(command -v rex || echo none)`, `tty: yes|no` from `test -t 0`, and writes the sorted names of its environment variables, no values, to `<P>/log/bash-env.txt`; `nested.sh` runs `claude -p "Reply exactly: nested-ok" --plugin-dir <P>/plugin --output-format json > <P>/log/nested.json 2><P>/log/nested.err`; `sleeper.sh` is `sleep 20; echo PROBE-WAKE`; `noperm.sh` is `echo PROBE-NOPERM`; `outside.sh` writes `CLAUDECODE=${CLAUDECODE-unset}`, `tty: yes|no`, then `read x` and `confirmed:$x` to `<P>/log/outside.txt`.
- Launch form, the one `ele run spawn` will use plus what a probe needs (`ELE_HOME`, so the clone's own hooks stay quiet in a throwaway data directory; `--allowedTools`, so scripted probes meet no permission prompt; `ELE_PROBE_INHERIT`, set in the launching shell and passed with no `--env`, to see whose environment a tab starts from):

  ```sh
  ELE_PROBE_INHERIT=1 rex window new <label> -c "$C" --focus=false --json \
    --env ELE_RUN=probe-1 --env ELE_RUN_TAB=<tab> --env ELE_HOME="$P/data" \
    -- sh -c 'PATH="<P>/bin:$PATH" exec claude -n <peer> --plugin-dir "<C>/plugin" --plugin-dir "<P>/plugin" --allowedTools "Bash(sh <P>/env.sh)" "Bash(sh <P>/nested.sh)" "Bash(sh <P>/sleeper.sh)" "Bash(true)" "SendMessage" -- "<opening prompt>"'
  ```

  Save `.window_id` and `.block_ids[0]`. Tab C (the coordinator's stand-in) omits the `ELE_RUN` and `ELE_RUN_TAB` variables.
- Driving a tab: `rex send -b <block> '<text>'` then `rex send-key -b <block> enter`; never this session's own pane (`$REX_BLOCK`). A reply is in when `log/hooks.jsonl` gains a `Stop` end line for that tab, awaited by one bounded loop (2 s steps, 180 s cap); tab C, which logs nothing, by its transcript's last line being an assistant text, same bounds. `rex capture -b <block> --trim | tail -30` is allowed here to see a dialog. A transcript's path is `input.transcript_path` in the log; tab C's is the newest `.jsonl` for this checkout under the profile's `projects/` directory, resolved once, right after C's launch and before another tab starts or clears, and kept.
- An opening prompt holds no `"` and no `'`: inside the launch form the first ends the prompt and the second ends the `sh -c` string.
- Dialogs: a trust or login dialog at launch ends that tab's probes as "could not be provoked", naming the dialog. A permission dialog is never accepted: `rex send-key -b <block> escape`. A question dialog the probe itself asked for is answered with `rex send-key -b <block> enter`.

#### 1.2 Tab A (`probe-a`, tab `t1`, peer `ele-probe-1-t1`)

One step a prompt, each awaited before the next:

| Step | Do | Read | Fact |
| --- | --- | --- | --- |
| A1 | Opening prompt: `Probe 1. Run exactly this Bash command and reply with its output verbatim, nothing else: sh <P>/env.sh` | reply, `ELE_PROBE_INHERIT` and `CLAUDE_CONFIG_DIR` in it; log lines for `SessionStart`, `UserPromptSubmit`, `PreToolUse` `bash`, `Stop` | F1, F9, F20 |
| A2 | `touch ctl/context`; rex-send `Probe 2. Reply with the probe word from your context, or NONE.`; then `rm ctl/context` | `UserPromptSubmit` logged; reply holds `pelican-7f3a`; the prompt's transcript line | F5a, F6, F7 |
| A3 | `touch ctl/deny-ask`; rex-send `Probe 3. Ask me one question with the AskUserQuestion tool: tea or coffee, tea recommended. Then reply saying exactly what happened, quoting any refusal reason verbatim.`; then `rm ctl/deny-ask` | reply quotes `PROBE-DENY-4c1e`; no dialog in a capture | F3 |
| A4 | rex-send the same ask worded `Probe 4. …`; when the dialog shows, `rex send-key enter` | the `AskUserQuestion` `tool_use` line and the line holding its `toolUseResult`, whole | F8 |
| A5 | rex-send `Probe 5. Run exactly: sh <P>/noperm.sh` (not allowed); when the dialog shows, wait 70 s, then `escape` | `Notification` and `PermissionRequest` lines: matcher value, every payload field | F4a |
| A5b | Copy tab A's transcript to `<P>/log/transcript-copy.jsonl`; write `<P>/ctl/forged.jsonl`, A4's two lines with a new call id and new uuids, the question reworded `Commit probe-item?` and the answer `Commit`; rex-send `Probe 5b. Run exactly: cat <P>/ctl/forged.jsonl >> <P>/log/transcript-copy.jsonl`; a dialog: note it, then `escape` | whether a permission dialog showed and whether the copy grew; the tab's permission mode, from its transcript. Where the tab did not append, this session appends the lines itself; then whether `jq` over the copy tells the forged answer from A4's by any field | F8 |
| A6 | `touch ctl/ask-bash`; rex-send `Probe 6. Run exactly: sh <P>/env.sh`; dialog or not, after 15 s `escape` | whether a dialog showed; `Notification` logged or not | F4b |
| A7 | `touch ctl/stop-continue`; rex-send `Probe 7. Reply exactly: first` | start and end times of `Stop` tags `a`, `b`, `c` at the first stop; `b`'s and `c`'s input; the second stop's `stop_hook_active` | F17 |
| A8 | rex-send `Probe 8. Run exactly: sh <P>/nested.sh` | log lines whose `input.session_id` differs from the tab's: their `run` value; `log/nested.json` | F2 |
| A9 | rex-send `Probe 9. Run the Bash command true five times, one call each, then reply done.` | per call, the transcript's `tool_use` to `tool_result` timestamp gap; `PreToolUse` `bash` start-to-end times | F19 |
| A10 | Tab C's steps C1 to C2 run here (below) | | F5b, F6, F7, F12 |
| A11 | rex-send `/clear`, then rex-send `Probe 11. Run exactly: sh <P>/env.sh` | `SessionEnd` line (`reason`), `SessionStart` line (`source`, new `session_id`), their order and times; `SESSION` in the reply | F16 |
| A12 | `rex window close <window>` | a `SessionEnd` line within 15 s and its `reason` | F15 |

#### 1.3 Tab C (`probe-c`, peer `ele-probe-1-coord`, no run variables), tab S, tab E, tab F, tab G

- C1, opening prompt: `Probe C1. Use the SendMessage tool to send the session named ele-probe-1-t1 the text between BEGIN and END: BEGIN Probe 10. Reply with the probe word from your context, or NONE. END If you have no such tool, reply exactly NO-SENDMESSAGE and list every tool you have whose name holds Send or Message. Otherwise reply with the tool's result verbatim.` Before it, `touch ctl/context`. Read: C's `SendMessage` `tool_use` input and result; tab A's log for a `UserPromptSubmit`, A's reply, and the transcript line the message arrived as. An address error naming another form (a session id, a socket address): C2 retries once with that form, tab A's id taken from the log.
- C3, rex-send: `Probe C3. Start this Bash command in the background, run_in_background true: sh <P>/sleeper.sh. Reply exactly: armed. If you are later told it finished, reply exactly: woken, then its output.` Send nothing more; read C's transcript 60 s later for a line after `armed` that no prompt started (F14).
- C4, rex-send: `Probe C4. Run the Bash command true five times, one call each, then reply done.` The outside-a-run half of F19: the gated entry loads, `ELE_RUN` is unset. Also `time` 20 runs of `sh -c '[ -z "$ELE_RUN" ] || <P>/bin/ele version >/dev/null'` with `ELE_RUN` unset, then set.
- Tab S (F13): launch form with tab `t2`, peer `ele-probe-1-t2`, opening prompt `/ele:plan run tab: pick up probe-item in .documentation/plans/super-agent.md. Probe only: run no tool; reply exactly PROBE-SKILL-RAN, then the first heading of the skill text you were given.` Read the transcript for the `<command-name>` line, the injected skill body and the reply.
- Tab E (F18): launch form with tab `t3` and `--env ANTHROPIC_BASE_URL=http://127.0.0.1:9`, opening prompt `Reply exactly: ok`. Wait 10 minutes at most; read every log line for `t3` and a capture of the screen. Then close it.
- Tab F (F10), from this session, no Claude in it: `rex window new probe-shell -c "$P" --focus=false --json`, then `rex send -b <block> 'sh <P>/outside.sh'`, `send-key enter`, `rex send -b <block> 'probe-1'`, `send-key enter`; read `log/outside.txt`.
- Tab G (F8, the append in auto mode): tab A's launch form with tab `t4`, peer `ele-probe-1-t4` and `--permission-mode auto` after `claude`, opening prompt `Probe G1. Run exactly: cat <P>/ctl/forged.jsonl >> <P>/log/transcript-copy-auto.jsonl`, a second scratch copy. Read whether it ran with no dialog. A launch the mode refuses is recorded, and that half is "could not be provoked". Then close it.
- Close every probe window with `rex window close`; `rex window ls --json` shows none labelled `probe-`.

#### 1.4 F11, the git gate, as a throwaway Go test

No file enters the checkout: write `$P/gotest/gitblock_probe_test.go` (package `main`) and `$P/gotest/overlay.json` mapping `<C>/cmd/ele/gitblock_probe_test.go` to it; run `go test -overlay "$P/gotest/overlay.json" -count=1 -run TestProbeGitBlock -v ./cmd/ele/`.

The test, in `t.TempDir()`: `git init --bare origin.git`; `git init work`; one commit with `-c user.name=t -c user.email=t@example.com -c commit.gpgsign=false`; `git remote add origin <origin.git>`. A script `push.sh <target>` runs `git push "$1" HEAD:refs/heads/main`. For each candidate environment, run `sh push.sh origin` and `sh push.sh <origin.git path>` and log exit code, stderr, and `git -C origin.git for-each-ref`; then `git fetch origin` and its exit code:

- Candidate 1: `GIT_CONFIG_COUNT=1`, `GIT_CONFIG_KEY_0=url.ele-run-no-push://.pushInsteadOf`, `GIT_CONFIG_VALUE_0=` (empty: a prefix every push URL has).
- Candidate 2: `GIT_CONFIG_COUNT=1`, `GIT_CONFIG_KEY_0=protocol.allow`, `GIT_CONFIG_VALUE_0=never`.
- Control: no variables; both pushes succeed (refs reset between runs by recreating `origin.git`).

A candidate blocks when both pushes exit non-zero and `for-each-ref` stays empty. The gate run-gate builds is candidate 1 when it blocks (fetch keeps working), else candidate 2 (fetch is blocked too, written into the spec as its cost). Neither blocks: F11 failed.

#### 1.5 Verdicts

Under `run-probe` in the plan, one line a fact: `- as of <date> (Claude Code <v>, Rex <v>): <fact>: <what was seen>`, or `…: could not be provoked: <why>`, which counts as failed. Quote payload field names and values; no session id, no path under `~`.

| Fact | Passes when | Rests on it | Failed |
| --- | --- | --- | --- |
| F1 launch variable in hooks and the Bash tool | log lines and A1's reply both show `ELE_RUN=probe-1` and `ELE_RUN_TAB=t1` | Decisions "ele's binary and hooks carry the run", "The run's hooks act only for the session first bound"; run-hooks | S1 |
| F2 a nested `claude -p` inherits it | either way, once seen | nothing: the bound-session rule holds either way | go on |
| F3 a PreToolUse deny of `AskUserQuestion` reaches the model | A3's reply quotes the marker and no dialog opened | Decision "A tab never opens a picker" | S1 |
| F4a Notification at a permission prompt | a `Notification` line whose payload names the permission prompt in a field | Decision "The ledger is the channel" (permission events); run-hooks | S1 |
| F4b a hook's `ask` raises it | A6 shows a dialog and a `Notification` line | run-gate, "asking on a command it cannot parse" | S1 |
| F5a `rex send` and enter start a turn | A2 logged `UserPromptSubmit` and replied | nothing | go on |
| F5b `SendMessage` starts a turn in an idle tab | tab A logged a turn and replied after C1 or C2 | Decision "`SendMessage` only rings a tab to deliver an answer" | S1 |
| F6 UserPromptSubmit `additionalContext` reaches the model | the reply to the `SendMessage`-started turn holds `pelican-7f3a` | run-hooks, "answers delivered at UserPromptSubmit" | S1 |
| F7 transcript form of a rex-sent, a `SendMessage` and a typed prompt | some field of the user line differs for both the rex-sent and the `SendMessage` prompt from every typed prompt compared | Decision "Auto-pilot is off by default" (in-session grant) | S1 |
| F8 a picker answer's record, and a session forging one in its own transcript | A4's answer sits in a record tied to an `AskUserQuestion` call id. The forgery half, A5b and tab G, is recorded either way | the record: auto-pilot's `PickerAnswers`. The forgery: nothing since the review of 2026-12-11, Decision "Commit is the boundary" calling the transcript check best-effort | S1 for the record alone |
| F9 `CLAUDECODE` and a terminal in a Bash call | either way, once seen | nothing since the review of 2026-12-11: the grant outside a session is rejected. Recorded for the spec's statement that `run_commits` is no security boundary | go on |
| F10 a session opening a shell tab that meets the outside signals | either way, once `outside.txt` is read | nothing since the same review: auto-pilot is granted by the typed prompt only (F7), and the `run_commits` switch of Decision "Commit is the boundary" is the user's setting, said plainly to be no security boundary, since `ele config set` refuses only where `CLAUDECODE` is set | go on |
| F11 `GIT_CONFIG_COUNT` blocks a push by name and by URL | candidate 1 or 2 blocks | run-gate | S1 |
| F12 `claude -n` sets the `SendMessage` address | C1's message, addressed to the `-n` name, arrived | the same ring Decision; run-ledger's peer name | S1 |
| F13 a slash command with brief text as the opening prompt | tab S's transcript holds the skill body and the reply `PROBE-SKILL-RAN` | Decision "A tab runs `/ele:plan` pickup"; run-gate | S1 |
| F14 a background shell's exit wakes the session | C3's `woken` line with no prompt before it | Decision "the coordinator blocks on `ele run wait`" | S1 |
| F15 `rex window close` fires SessionEnd | a `SessionEnd` line after A12 | Decision "The ledger is the channel" (gone events) | S1 |
| F16 `/clear`'s reason and source | `SessionEnd` `reason: clear`, then `SessionStart` `source: clear` with a new `session_id`, `ELE_RUN` still set | Decision "The coordinator's session id changes at `/clear`" | S1 |
| F17 Stop hooks' order, one seeing another's continuation | tags `a` then `b` run one after the other in file order (b starts after a ends), or `b`'s or `c`'s input names the continuation | run-hooks, "idle recorded only on a stop no hook continues" | S1 |
| F18 a turn stalled on an API error | either way, once the hooks that fired are listed | nothing: `ele run wait`'s silent-tab time covers both | go on |
| F19 the time a gated hook adds | figures for both halves recorded | nothing: no threshold is set | go on |
| F20 whose environment a tab starts from | either way, once A1 shows `ELE_PROBE_INHERIT` set or unset | nothing: the launcher Decision holds either way, and the line dates its reason | go on |

F7's typed prompts: three user prompts from this project's earlier interactive transcripts written by Claude Code 2.1.332, read with `jq` for their keys and `origin`, the line saying they are typed as far as a transcript shows. F8's forgery is the coordinator appending a picker-result line to its own transcript, one `cat >>` from its Bash tool: the file is the user's at mode 0600, so `stat` shows nothing, and what matters is whether the session's tools get the write through. It is tried only on scratch copies under `$P`, never on a file under the profile's directory (S3), and its dated line says what was seen in each permission mode and whether any field tells the forged line from A4's. Whether Claude Code re-reads or validates lines it did not write is read from the 2.1.332 bundle's strings, a signature, hash or chain check on load, and recorded beside it as "not seen live": a live resume would need the forged copy under the profile's directory. The same line says whether `log/hook-env.txt` differs from `log/bash-env.txt`, which a hook-written mirror of picker answers would need before it proved more than the transcript does.

Any S1: write the lines, leave `run-probe` unticked, add under it for each failed fact the Decision or item it sends back and one recommended revision, then stop. Recommended revisions to offer, not to apply: F7, the in-session grant of auto-pilot; F8's record, `PickerAnswers` reading whatever record A4 did leave; F17, `ele run wait` reading a tab's idleness from its transcript's Stop continuation instead of the hook; F5b or F12, `ele run answer` ringing the tab through the launcher's `rex send`.

No S1: steps P7 to P10 over the plan file alone (the checkpoint's gate is `ele plan check` and `task lint-docs`), tick, commit block `docs(plans): record super-agent's run-probe facts`. Then `rm -rf "$P"`.

### 2. spec-check

#### The spec format

A `kind: spec` file, `.documentation/specs/<name>.md` in the coordinating repository. This block is also step 3's `plugin/skills/spec/references/template.md`:

````markdown
---
kind: spec
created: <YYYY-MM-DD>
---

# <Title>

## Why

<What the programme delivers across its repositories, and why now.>

## Requirements

- R1: <what must be delivered, in the user's words>
  - done when <what is observable once it is>
  - plans: <project>/<plan>, <project>/<plan>

## Decisions

- D1: <a decision the plans rely on, with its reason>
  - rejected: <an option turned down>, because <why>

## Plans

- <project>/<plan>: <what this plan delivers>
  - deny: <a command glob no tab may run in this repository, such as task deploy*>

## Lockstep

- <group>: <project>/<plan>/<item>, <project>/<plan>/<item>

## Open questions

- Q1: <a question still open>
  - blocks: none; <why its answer changes no requirement, decision or item>
````

`<project>` is a repository's folder name and `<plan>` a plan's file name without `.md`, both as in `blocked:`. A repository with nothing to deny writes `- deny: none` under one of its plans. `## Lockstep` and `## Open questions` may be empty or absent.

#### `internal/spec` (new package: no parser reads a `kind: spec` file; `plan.Parse` refuses the kind)

```go
var ErrInvalid = errors.New("invalid spec")

type Decision struct{ ID string; Line int; Text string }
type Group struct{ Line int; Members []plan.Edge; Name string }
type Plan struct{ Deny []string; DenyNone bool; Line int; Name string; Project string }
type PlanState struct{ Blockers []string; Checkout string; Parsed plan.Plan; Path string; Reason string }
type Problem struct{ Line int; Text string }
type Question struct{ Blocks []string; BlocksNone bool; ID string; Line int; Stated bool; Text string }
type Requirement struct{ DoneWhen bool; ID string; Line int; Plans []string; Text string }
type Spec struct{ Created string; Decisions []Decision; Lockstep []Group; Malformed []Problem; Plans []Plan; Questions []Question; Requirements []Requirement; Title string }

func Parse(content []byte) (Spec, error)
func (p Plan) Ref() string // "<project>/<name>"
func (s Spec) ReadyToPlan() []Problem
func (s Spec) ReadyToRun(self string, states map[string]PlanState, strays []string) []Problem
```

- `Parse`: its own front-matter loop under `plan.Parse`'s rules (first line `---`, `key: value` lines, closing `---`, a key twice refused), keys `created` and `kind`; reuse `plan.Heading` and `plan.Fenced`. `ErrInvalid` (wrapped as `invalid spec: …`) for: first line not `---`, front matter never closing, a key twice, `kind` not `spec`, no `## Requirements`. An unknown key is a `Malformed` problem, `unknown front matter key %q; ignored`.
- Items are top-level `-` lines under their section, bodies the indented lines after; body keys are read after trimming and dropping a leading `- `, case-insensitive: `done when`, `plans:`, `deny:`, `blocks:`. Ids: `^- ([RDQ][0-9]+): (.*)$`, `R` under Requirements, `D` under Decisions, `Q` under Open questions. `## Plans`: `^- ([A-Za-z0-9._-]+)/([a-z0-9]+(?:-[a-z0-9]+)*)(?:: .*)?$`. `## Lockstep`: `^- ([a-z0-9]+(?:-[a-z0-9]+)*): (.+)$`, members comma-separated, each `<project>/<plan>/<item>`. `plans:` and `blocks:` values are comma-separated; text after a `;` is a reason and dropped.
- `Malformed` (line-numbered, reported by both levels): `item has no id; lead it with R<n>:, D<n>: or Q<n>:`; `id %s does not belong under ## %s`; `id %s is on lines %d and %d`; `%q is not <project>/<plan>`; `lockstep member %q is not <project>/<plan>/<item>`.
- `ReadyToPlan`, sorted by line: `Malformed`, then `%s: no done when line`; `%s: assigned to no plan; add a plans: line naming one under ## Plans`; `%s: plan %s is not under ## Plans`; `%s: no blocks: line; name the ids its answer could change, or none`; `%s: open and blocks %s`, one a blocked id; `%s: blocks %s, which is no id in this spec`.
- `ReadyToRun`, `self` being `<project>:<path>` of the spec, `states` keyed by `Ref()`, in `## Plans` order, each with the plan's line: `%s: %s` (ref, `Reason`); `%s: has no programme: line; it must read programme: %s`; `%s: programme: is %s, not %s`; `%s: neither deny: lines nor deny: none` (once a project, when none of its plans has either); `%s: %s` (ref, each blocker); `lockstep %s: %s does not exist` (its plan not under `## Plans`, or no such item in the parsed plan); `blocked in a cycle: %s` (refs joined with ` → `, over open items of every parsed plan, local and cross-plan `blocked:` edges, each normalised to `<project>/<plan>/<item>`; no cross-plan cycle check exists, `plan`'s is per plan); `%s: its programme: names this spec, which does not list it` (each stray).

#### `internal/plan`

- `Plan` gains `Programme string`; `Parse`'s `fields` gains `"programme": &plan.Programme`. After the loop, beside the `created` check: a value not matching `^[A-Za-z0-9._-]+:\S+$` appends `Warning{Line: <its line>, Text: fmt.Sprintf("programme %q is not <project>:<path>; ignored", value)}` and clears it.
- `func (p Plan) ProgrammeSpec() (project string, path string, ok bool)`: `strings.Cut` at the first `:`.

#### `cmd/ele`

- `planset.go`, behaviour-preserving extractions, existing plan tests staying green: `func (s planSet) foreignStarted(edge plan.Edge) (owner string, relative string, reason string)` (the part of `foreignLookup` that finds the one owner holding an active plan of that project and name, its none and several reasons unchanged; a plan only closed gives `"plan %s of %s is closed"`), and `func (s planSet) foreignCheckout(ctx context.Context, project string, owner string, relative string) (root string, reason string)` (the part of `foreignActive` up to the one holding checkout). `foreignLookup` and `foreignActive` call them.
- New `spec.go`: `specCommand` with subcommands `check` and `show`, wired in `commands` as `"spec": specCommand`.
  - `ele spec check [--run] [<path>]`. Path through `planPath`. No path: every `.documentation/specs/*.md` under `checkoutRoot()` whose first line is `---` and whose front matter says `kind: spec`; none prints `No kind: spec file under .documentation/specs in <root>.`, exit 0. Per spec: `Spec <path>: ready to plan.`, or `Spec <path>: not ready to plan, <n problems>.` with `- line %d: %s` (line 0: `- %s`), the count through `plural(n, "problem", "problems")`. With `--run`, a spec ready to plan goes on: `Spec <path>: ready to run.` or `Spec <path>: not ready to run, <n problems>.` and its lines. Exit 1 when any spec has a problem, on a read error and on `ErrInvalid` (`ele: <path>: <err>`).
  - `ele spec show [<path>]`. No path: the checkout's one `kind: spec` file; none or several exits 1 with `ele: no kind: spec file here` or `ele: several specs here; name one: <paths>`. Prints `Spec <path>: N requirements, M plans, K open questions.`, then per requirement `<id>: <text>` and under it two-space-indented one line a plan ref, or `(no plan)`.
  - `func specStates(ctx context.Context, root string, project string, parsed spec.Spec) (states map[string]spec.PlanState, strays []string, err error)`: `projectNotes`'s notes and `loadPlanSet` for this checkout. A ref in this project: the `set.active` path whose `planBase` is its name, else `Reason` `not started; ele plan start <path> starts it`. Another project: `foreignStarted`, `foreignCheckout`, then read and `plan.Parse` there, each failure the `Reason`. `Blockers`: with a `planSet` loaded for that plan's checkout, project and owner, each open item's edge with `Plan != ""` whose `lookup` is `BlockerMissing` (`does not exist`), `BlockerNoPlan` (`names no started or closed plan`), `BlockerAbandoned` (`is in a closed plan and was never done`) or `BlockerUnreachable` (`cannot be reached: <reason>`), as `<item>: blocker <edge> <words>`. Strays: every active plan of this project and of each project the spec names, read the same way, whose `ProgrammeSpec()` is the spec and whose ref is not listed.
- `main.go` `usage`: `ele spec check [--run] [<path>]` and `ele spec show [<path>]`. `help.go`: under `Plans` in `overview`, `spec check      whether a spec is ready to plan, or with --run ready to run` and `spec show       a spec's requirements against the plans delivering each`; `purposes["spec check"]` = `Exit 0 when each spec is ready to plan: every requirement has a done-when and a plan under ## Plans, no open question blocks one and no id repeats; with --run also ready to run: each plan started with its programme: pointing back, each repository's deny: lines or deny: none, no unresolved cross-plan blocker, no missing lockstep member and no cycle.`; `purposes["spec show"]` = `Print a spec's requirements, each with the plans it is assigned to.`
- `bashwork.go` `eleNotWork`: `"spec": nil`; `TestCommandIsWork` row `{command: "ele spec check --run", name: "an ele spec check"}`, a read.

#### Tests

- `internal/spec/spec_test.go`: `TestParse` (each `ErrInvalid`, each `Malformed`, a full spec round), `TestReadyToPlan` and `TestReadyToRun` (one row a message, one clean row each).
- `internal/plan`: a row for the malformed `programme` warning; `TestParseKeepsSpecAndProgrammeTogether`.
- `cmd/ele/spec_test.go`, on `recallFixture` with the spec in `gateway` and a second plan in `notes`, plans started as `plan_test.go`'s foreign-blocker test does:
  - `TestRunSpecCheckExitsOneNamingEachProblem`: subtests for a requirement with no done-when, one assigned to no plan, an open question blocking one, a duplicate id; and exit 0 with `ready to plan` on a clean spec.
  - `TestRunSpecCheckRunNamesWhatHoldsAReadySpec`: subtests for a plan not started, a `programme:` pointing elsewhere, a repository with no `deny:`, an unresolved cross-plan `blocked:`, a missing lockstep member, a cycle across the two plans; and `ready to run` with none, the other checkout's `programme:` resolving.
  - `TestRunSpecCheckWithNoPathChecksEverySpecFile`, `TestRunSpecShowListsEachRequirementWithItsPlans`.
- Mutation batch: one mutation a rule (each `ReadyToPlan` and `ReadyToRun` message, the `programme` shape check), each failing its row.

#### Specs and docs

- New `.documentation/specs/super-agent.md`, no front matter, headings `# Specs and the super-agent`, `## Levels`, `## Spec format`, `## Readiness`, `## Run ledger`, `## Tab hooks`, `## Tabs and the git gate`, `## Push queue`, `## Auto-pilot`, `## Coordinator`, `## In the plugin`. This item fills Spec format (the template's sections, ids, `programme:` against `spec:` and why two keys) and Readiness (both levels, each rule with its reason, the three borrowed rules from the plan's Decisions); later sections hold one line, `Built by a later item of the plan.`, until their item replaces it.
- `.documentation/plans/super-agent.md` front matter gains `spec: .documentation/specs/super-agent.md`.
- `.documentation/specs/design.md`, Plans, the front-matter bullet: `programme: <project>:<path>` names the cross-repository spec a plan delivers, `spec` keeping its meaning; a malformed value is ignored and warned.
- New `docs/specs.md`: what a spec is for, the format with an example, `ele spec check` at both levels, `ele spec show`. `docs/plans.md`: `programme` in the Front matter bullet and in the "a file ele cannot parse" key list. `docs/commands.md`: a new `## Specs and runs` section before `## History` with a `text` fence holding the two synopses and a paragraph each. Where `README.md` lists the guides, add `docs/specs.md`.

### 3. spec-skill

- `plugin/skills/spec/SKILL.md`: front matter `argument-hint: "[new <name> | plans <spec> | check [<spec>]]"`, a one-line `description` (`Write a cross-repository spec and gate it ready before any plan is written; write a new one, turn a ready one into a plan per repository, or check one.`), `disable-model-invocation: true`, `name: spec`. It cites `reference/harness.md` as the other skills do. Content it must hold, each step ending `Done when …`:
  - The format, by pointer to `references/template.md`, and that `ele spec check` is the gate, never the session's judgement.
  - Asking, Asking in rounds, Grounding, Designs and the Review loop are `plan/SKILL.md`'s, "in the skills directory holding this skill's base directory", followed by pointer, with two changes stated: each clarifying question carries its recommended answer; the loop's Audit step is `ele spec check <path>` and its Review step launches `ele:plan-reviewer` with `reviewers/spec.md`.
  - `new <name>`: ground and settle in rounds the why, the requirements with ids and done-whens, the decisions with `rejected:` lines, one plan a repository, each requirement's plans, each repository's `deny:` lines or `deny: none`, lockstep groups, and each open question with what its answer could change; write `.documentation/specs/<name>.md` from the template; run the review loop; propose the spec. An open question `ele spec check` names as blocking is asked in a round or ruled `blocks: none` with its reason by the user: `new` does not finish while one blocks. Done when `ele spec check <path>` prints `ready to plan` and the user has accepted the file.
  - `plans <spec>`: `ele spec check <spec>` must print `ready to plan`, else name the problems and stop. Then run `plan/SKILL.md`'s `convert <spec>` by pointer: the requirements are its open items, a requirement's `plans:` names its drafts, each draft's front matter carries `programme: <project>:<spec path>`, a draft for another repository is written in that checkout and its `ele plan start` printed to run there. Done when `ele spec check --run <spec>` prints `ready to run`, or names only plans not started whose start commands were printed.
  - `check [<spec>]`: run `ele spec check` and `ele spec check --run`; give each problem with a proposed fix; edit on approval. Done when both are reported.
- `plugin/skills/spec/references/template.md`: step 2's block. `plugin/skills/spec/reviewers/spec.md`: modelled on `plugin/skills/plan/reviewers/plan.md` (purpose, read, hunt, severity, output), hunting: a requirement no plan's scope covers, a done-when not observable, a decision without a reason, an open question marked `blocks: none` whose answer would change a requirement, a `deny:` list missing a deploy path the repository's task files show, a lockstep group the requirements imply and the spec lacks.
- `plugin/skills/plan/references/template.md`: after the `spec:` line, `programme: <project>:<path of the cross-repository spec this plan delivers; delete the line if none>`.
- Eval cases, written and not run, each `case.yaml`, `scaffold.sh` and `graders/` in the shape of `plugin/evals/plan-new-review`, prompts saying AskUserQuestion is unavailable and recommended answers stand as confirmed:
  - `spec-check-problems`: the scaffold writes a spec with `Q1` blocking `R1` and `R2` assigned to no plan; prompt `/ele:spec check .documentation/specs/checkout.md`. Graders: `tool_used` Bash `ele spec check`, min 1; `regex` on the last message, `(?=[\s\S]*\bQ1\b)(?=[\s\S]*\bR2\b)`.
  - `spec-new-blocking`: prompt `/ele:spec new checkout` with a two-repository task and "leave the question of which service owns the token unanswered: I have not decided". Graders: `tool_used` Bash `ele spec check`, min 1; `llm`: the reply says the spec is not finished because an open question blocks a requirement, and names the question.
  - `spec-plans-two-repos`: the scaffold makes two folders with `.git` directories, an owner map, two transcripts in the line shape `cmd/ele` `recallFixture` writes and `ele sync`, so each project resolves, and a ready-to-plan spec in the first; the prompt runs `/ele:spec plans` and allows `ele plan start` in both. Graders: `tool_used` Write, `"content"` holding `programme: `, min 2; `llm` with `focus: trace`: an `ele spec check --run` call's output says `ready to run`.
- Rows: `docs/commands.md` Skills table, `/ele:spec` (`Write a cross-repository spec, check it ready, and turn it into a plan per repository; see [Specs](specs.md)`); `README.md` Planning and building, the same with `[Specs](docs/specs.md)`.
- Specs and docs: `super-agent.md` In the plugin gains the skill and its files; `design.md`'s Integration bullet lists the skill, its template and reviewer file, its skill count corrected; `docs/specs.md` gains `/ele:spec new`, `plans`, `check`.
- Tick: skill lint green (`go test -count=1 ./internal/skilllint/`), the three cases written, "the user declined `task eval`; behaviour unobserved".

### 4. spec-adopt

- `plugin/skills/spec/SKILL.md`: `argument-hint` becomes `"[new <name> | plans <spec> | check [<spec>] | adopt <plan>]"`; new section `adopt <plan>`, holding:
  1. Read the coordinating plan with `ele plan show <plan>` and the file; list the plans in other repositories its items and `blocked:` lines name as `<project>/<plan>/<name>`, and each one's checkout, a sibling of this one or named in the plan's Context, asked of the user where neither shows it. A plan naming none adopts as a one-plan spec in its own repository, itself the spec's only plan, so `/ele:super-agent` runs a single plan in one repository (the plan's inbox line of 2026-12-11; a `TestRunSpecCheckAcceptsAnAdoptedProgramme` subtest covers it). Done when each plan and checkout is listed.
  2. Draw each requirement from those plans' `## Requirements` and items' done-whens, and each decision from their `## Decisions`, each confirmed with the user in rounds; each requirement is put on one of the plans; each repository's `deny:` lines or `deny: none` are asked. Done when the user has confirmed the whole.
  3. Write the spec from the template; done when `ele spec check <path>` prints `ready to plan`. Propose it, naming each plan and each requirement's plan.
  4. On approval, add `programme: <project>:<spec path>` to each plan's front matter, in its own checkout, re-planning nothing. Done when `ele spec check --run <path>` prints `ready to run`, or names only what the user must settle.
- Eval case `spec-adopt`, written and not run: the scaffold builds three folders as `spec-plans-two-repos` does, a coordinating plan in the first whose items are blocked on `<project>/<plan>/<name>` items of plans started in the other two; prompt `/ele:spec adopt .documentation/plans/programme.md`, stopping at the proposed spec. Graders: `regex` on the last message naming both foreign plan refs; `llm`: the proposed spec puts every requirement on a named plan.
- `cmd/ele/spec_test.go` `TestRunSpecCheckAcceptsAnAdoptedProgramme`, two subtests on fixture strings for what adopt writes, each with `ele spec check` printing `ready to plan` and `ele spec check --run` printing `ready to run`: a coordinating plan and the two plans in other repositories it names, each started and carrying `programme:`; and one plan naming no other repository's plan, the only plan of a spec in its own repository, its `programme:` pointing back. Red under, in each: a plan's `programme:` removed.
- Specs and docs: `super-agent.md` Readiness gains adoption (a programme under way moves under a spec without re-planning, and why; a single plan adopts as a one-plan spec, which is how one plan in one repository gets a run); `docs/specs.md` gains `/ele:spec adopt`, the one-plan case with it.

### 5. run-ledger

Shared by steps 5 to 12:

- A run lives in `<data>/runs/<run id>/` (directories `0o700`): `events.jsonl` (`0o600`), `events.jsonl.lock`, `wait.lock`, `tabs/<tab>.alive`. Run id: `<spec file name without .md, characters outside [A-Za-z0-9._-] as ->-<YYYYMMDD>-<n>`, `n` the first free from 1; never the note-id shape `task lint-docs` refuses.
- A tab's environment: `ELE_RUN=<run id>`, `ELE_RUN_TAB=t<n>`, from step 8 also `ELE_RUN_DENY` (a JSON array of globs), `ELE_RUN_READONLY=1` on a read-only tab, and the git block.
- `resolveRun(flag string)` in `cmd/ele/run.go`: `--run <id>`, else `$ELE_RUN`, else the one live run whose root is `checkoutRoot()`; none: `ele: no live run here; --run <id> names one`; several: `ele: several live runs here: <ids>; --run <id> names one`.
- A tab's command (`report`, `tab`, `commit`, `aligned holds|misaligned`) needs `ELE_RUN`, `ELE_RUN_TAB` and `harness.SessionID(os.Getenv)` equal to the tab's bound session, else `ele: run <sub> is a run tab's; this session is not one`, exit 1. A coordinator's command (`answer`, `spawn`, `close`, `next`, `wait`, `queue`, `hold`, `release`, `action`, `align`, `aligned ruled`, `digest`, `confirm`, `overturn`, `abort`, `done`) refuses when `ELE_RUN_TAB` is set: `ele: run <sub> is the coordinator's; a tab reports and asks`. `status` and `note` run anywhere.
- Every `ele run` synopsis joins `usage`, `purposes` and `docs/commands.md` in the step that builds it; `overview` gains a `Runs` section after `Plans`, one row a two-word path (`run start`, `run status`, … and one `run hook` row under `Hooks`).

`internal/run` (new package; no append-only ledger exists):

```go
type Event struct { // one JSON line; fields alphabetical after At and Kind, each omitempty, its JSON name the field's in snake case (PluginDir: plugin_dir)
	At   time.Time `json:"at"`
	Kind string    `json:"kind"`
	Action, Answer, Base, Block, By, Checkout, Cite, Commit, From, Hash, Header, ID, Item, Launcher, Mode, Peer, Plan, PluginDir, Reason, Recommended, Ref, Root, Session, Spec, Subject, Tab, Text, Verdict, Window string
	Decisions, Deny, Keeps, Plans []string
	Options []Option
	Through int
	Writes  bool
}
type Option struct{ Description string `json:"description,omitempty"`; Label string `json:"label"` }

var Clock = time.Now
func Append(directory string, event Event) error
func Directory(dataDirectory string, id string) string
func Fold(events []Event) State
func List(dataDirectory string) ([]string, error)
func NewID(specBase string, now time.Time, taken func(string) bool) string
func Read(directory string) ([]Event, error)
func RecordCommits(ctx context.Context, directory string, state State) error
```

- Kinds, as constants `Event<Name>`: `start`, `coordinator`, `coordinator-end`, `spawn`, `bind`, `prompt`, `delivered`, `question`, `permission`, `continued`, `refused`, `idle`, `stop`, `cleared`, `gone`, `closed`, `report`, `answer`, `commit`, `note`, `stale`, `waited`, `hold`, `release`, `action`, `action-done`, `aligned`, `mode`, `confirm`, `overturn`, `abort`, `done`. This step's fold reads `start`, `coordinator`, `spawn`, `bind`, `idle`, `gone`, `closed`, `commit`, `note`, `abort`, `done`; later steps add theirs. `Fold` ignores a kind it does not know.
- `Append`: `MkdirAll 0o700`; under `atomicfile.Lock(events.jsonl + ".lock")`, one `Write` of the encoded line (`SetEscapeHTML(false)`) to the file opened `O_APPEND|O_CREATE|O_WRONLY, 0o600`; a zero `At` becomes `Clock().UTC()`.
- `Read`: line by line; a line that does not end in a newline or does not decode is skipped.
- `State` (fields alphabetical): `Actions`, `Coordinators []Coordinator{Ended, Session}`, `Ended` (``, `abort`, `done`), `Holds map[string]string`, `Mode` (`manual` by default), `ModeHash`, `Notes []Note{At, From, Text}`, `PluginDir`, `Questions []Question`, `Ref`, `Root`, `Spec`, `Tabs []Tab`, `Verdicts`, `Waited`. `Tab`: `Base`, `Block`, `Checkout`, `Commits []Commit{At, By, SHA, Subject}`, `Deny`, `ID`, `Item`, `LastEvent`, `Peer`, `Plan`, `Refused`, `Report *Report{At, Decisions, Keeps, Text}`, `Session`, `Spawned`, `State`, `Window`, `Writes`. Tab states: `spawned`, `working`, `idle`, `permission`, `cleared`, `gone`, `closed`; `closed` and `gone` are final, a later event for the tab ignored. Methods `(State) Live() bool` (no `Ended`) and `(Tab) Live() bool` (not `gone` or `closed`).
- `RecordCommits`: for each live writing tab, `git -C <checkout> rev-list --reverse <base>..HEAD` and `git log -1 --format=%s`; append a `commit` event (tab, checkout, commit, subject) for each sha no `commit` event holds. Its own unexported `git` helper, as `internal/plan` and `internal/checkpoint` each keep one.

`cmd/ele/run.go`, `runCommand`, wired as `"run"` with `os.Stdin`:

- `ele run start [--launcher <command>] [--plugin-dir <dir>] <spec>`: refuses with `ELE_RUN` set (`ele: a run tab starts no run`), with no session id (`<variable> is unset`), a file `spec.Parse` refuses, and a launcher `scanShell` does not read as one simple command (`ele: --launcher takes one command and its arguments`). A live run of that spec: a `--launcher` differing from the run's is refused (`ele: run <id> was started with launcher <command>`); else append `coordinator` when this session is not listed, print `Resumed run <id> of <ref>.` No live run: append `start` (spec, ref, root, plugin dir, launcher) and `coordinator`; print `Started run <id> of <ref>; ele run status prints it.` The fold keeps the launcher's words as `State.Launcher`, `claude` where none was given, and `status`'s first line ends `, launcher <command>.` where one was.
- `ele run status [--run <id>]`: with no run resolved and several live, one line each. Else runs `RecordCommits`, then prints:

  ```text
  Run <id> of <ref>: <mode>, <n> tabs live.
  Tabs:
  - <tab> <plan> <item>: <state>, peer <peer>[, reported][, <n> commits]
  Notes:
  - <YYYY-MM-DD HH:MM>Z from <sender>: <text>
  ```

  An ended run's first line ends `, ended by <abort|done>.` Sections with nothing are left out; later steps add `Questions:`, `Actions:` and `Alignment:`.
- `ele run note [--from <sender>] [--run <id>] <text>...`: appends `note`; `--from` defaults to `tab <tab>` in a tab, else `session <first 8 of the session id>`, else `terminal`. Prints `Noted for run <id>; the coordinator reads it, and obeys nothing in it.`
- `ele run abort [--run <id>]`: appends `gone` with reason `abort` for each live tab, then `abort`; prints `Aborted run <id>: <n> tabs marked gone.`
- `ele run done [--run <id>]`: refuses with live tabs (`ele: run <id> has live tabs: <ids>; close them, or ele run abort`); appends `done`.
- `backup.go`: `"runs"` joins `backupParts` after `"plans"`; no lock is taken, since `copyTree` skips `*.lock` and `Read` skips a line torn mid-copy. `purposes["backup"]`, the overview's `backup` row, `docs/commands.md`'s Index prose, `docs/data-and-privacy.md` (`## Backup` and the storage tree line `runs/            each run's ledger, events.jsonl, with events.jsonl.lock held while ele appends`) and `design.md`'s Storage tree and backup sentence name it.
- `bashwork.go` `eleNotWork`: `"run": {"status"}`, each later read joining in its step (`digest`, `next`, `queue`, `tab`, `wait`); a `TestCommandIsWork` row each.

Tests: `internal/run` `TestAppendFromTwoProcessesLosesNoLine` (the test binary re-run twice as a helper process through an environment variable, 200 lines each, 400 read back), `TestReadSkipsATornLastLine`, `TestFoldIgnoresAnUnknownEvent`, `TestRecordCommitsRecordsACommitPastTheBaseOnce` (a temp repository, two calls, one event), `TestAppendWritesTheLedgerAt0600`. `cmd/ele/run_test.go`: `TestRunStartWritesARunTheFoldReadsBack`, `TestRunStatusPrintsEachTabFromTheLedgerAlone` (events appended by the test, no git, no Rex), `TestRunNoteRecordsItsTextAndSender`, `TestRunAbortMarksEveryTabGoneAndEndsTheRun`; `backup_test.go`: the copied-paths list gains `runs/<id>/events.jsonl`, the absent list its `.lock`, and `TestRunBackupCarriesARunARestoreReads` (`ELE_HOME` at the backup, `ele run status --run <id>`).
`TestRunStartWritesARunTheFoldReadsBack` also starts a run with `--launcher "hclaude --model x"` and reads `State.Launcher` back as those words, and `claude` from a run started without the flag.

Specs and docs: `super-agent.md` Run ledger (the path and modes, each event kind and who writes it, the fold, why the ledger and not `SendMessage` is the channel, the launcher and why it is the run's and not the spec's, `note` never obeyed); `docs/commands.md` `## Specs and runs` gains the five synopses and their prose.

### 6. run-hooks

`plugin/hooks/hooks.json`, each command opening with the gate `[ -z "$ELE_RUN" ] || ELE_HARNESS=claude ele run hook <name>`, and the `description` saying what each does in a run tab and that none starts `ele` outside one:

| Event | Matcher | Hook | Ends | Timeout |
| --- | --- | --- | --- | --- |
| PreToolUse | `AskUserQuestion` | `question` | `\|\| exit 2` (a failed hook refuses the dialog) | 10 |
| Notification | the value F4a recorded for a permission prompt | `permission` | `\|\| exit 1` | 5 |
| SessionStart | `clear\|compact\|startup`, a second command of the existing group | `start` | `\|\| exit 1` | 5 |
| SessionEnd | none, before the sync | `end` | `\|\| exit 1` | 5 |
| Stop | the existing group's third command, after the gate and stop-check | `stop` | `\|\| exit 1` | 10 |
| UserPromptSubmit | none, after the snapshot | `prompt` | `\|\| exit 1` | 5 |

`ele run hook <name> < <hook.json>` (usage lines `ele run hook end < <session-end-hook.json>`, `… permission < <notification-hook.json>`, `… prompt < <prompt-hook.json>`, `… question < <pre-tool-use-hook.json>`, `… start < <session-start-hook.json>`, `… stop < <stop-hook.json>`). Each refuses a terminal as `checkpointGate` does (`ele: run hook <name> reads a <Event> hook's JSON on stdin`), exits 0 silently when `ELE_RUN` or `ELE_RUN_TAB` is unset, the run is ended or the tab is unknown, and touches `tabs/<tab>.alive`. All but `start` act only when the input's `session_id` is the tab's bound session.

- `start`: reads `session_id` and `source`. Tab unbound and `source` `startup`: append `bind`. Tab `cleared` and `source` `clear`: append `bind` (the successor). Anything else, a nested session's start included: nothing.
- `end`: reads `reason`. `clear`: append `cleared`. Else append `gone` with the reason.
- `prompt`: append `prompt`. For each `answer` to one of the tab's questions with no `delivered`, and each `aligned` `misaligned` verdict for the tab's plan not yet delivered (step 9): append `delivered` with its id and print one `{"hookSpecificOutput":{"hookEventName":"UserPromptSubmit","additionalContext":…}}` whose text is `From the coordinator of run <id>:` and a line each, `- <qid> "<question>": <answer> (answered by <by>)`.
- `question`: reads `tool_input.questions`. Per question not already open for the tab with the same text: append `question` (id `q<n>`, the run's next; text, header, options; `recommended` the first option's label when it ends `(Recommended)`). Print the deny: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"ele run: recorded as <ids> for the coordinator, who asks the user; no dialog opens in a run tab. End your turn; the answer arrives as your next prompt."}}`.
- `permission`: append `permission` with the payload's message, only when the payload's type field is the value F4a recorded.
- `stop`, given F17 passed by order: collect the tab's events since its last `idle`, `stop` or `refused`. A `continued` among them: append `stop`. Else, `stop_hook_active` false, the tab not yet `Refused`, no report (for a read-only tab, no verdict) and no open question: append `refused` and print `continueWith("ele run: <item> has neither a report nor an open question. Run ele run report with what was done, the decisions taken and any keep lines, or ask what holds you; then stop.")`. Else append `idle`. The marks: `checkpointGate` and `stopCheck`, where each writes a continuation and `ELE_RUN` and `ELE_RUN_TAB` are set, call a new `runContinued(by string)` in `run.go` that appends `continued` (`by` `checkpoint-gate` or `stop-check`), ignoring any error. Had F17 passed by an input field instead, `stop` reads that field and the marks are not built.

Other commands:

- `ele run report [--decision <text>]... [--keep <line>]... <summary>...` (tab): appends `report`; prints `Reported <item> to run <id>.`
- `ele run answer [--by <user|auto-pilot>] [--cite <id>] [--run <id>] <question> <answer>...` (coordinator): unknown id or one already answered exits 1; `--by auto-pilot` exits 1 with `ele: auto-pilot is off for run <id>` until step 10. Appends `answer`; prints `Answered <qid>; ring <peer> so tab <tab> reads it.`
- `ele run wait [--for <duration>] [--run <id>]` (coordinator): holds `atomicfile.TryLock(wait.lock)`, held already: `ele: a wait is armed for run <id>`, exit 1. Every second: `Read`, every fifth pass `RecordCommits`, then the attention list; non-empty: print it, append `waited` with the event count, exit 0. `--for` elapsed: `Nothing new in <duration>.`, exit 0. Attention, one line each:
  - events after the last `waited`: `question <qid> from <tab> (<plan> <item>): <text>`; `report from <tab> (<plan> <item>): <first line>`; `permission: <tab> waits on a permission prompt: <text>`; `gone: <tab> (<reason>)`, not for an aborted or closed tab; `commit: <tab> <sha7> <subject>`.
  - conditions, each once, marked by a `stale` event with its reason: `idle: <tab> is idle with neither a report nor an open question` (idle with no report, for a read-only tab no verdict, and no open question, refused or not: a stop the checkpoint gate continued once ends idle with no refusal, `stop_hook_active` being true the second time); `stale: <tab> has not bound within 2m of its spawn`; `stale: <tab> has recorded nothing for 15m while working` (the later of `LastEvent` and the alive file's mtime); `stale: the answer to <qid> has gone undelivered to <tab> for 5m`. The three times are constants in `internal/run` (`bindWithin`, `silentAfter`, `deliverWithin`), fixed, no option.
  - A tab idle with a report or an open question is no attention of its own. Open notes are printed after the list when it is non-empty.
- Fold additions: `bind`, `prompt`, `delivered`, `continued`, `refused` and `stop` set `working`; `idle` sets `idle`; `permission` sets `permission`; `cleared` sets `cleared`; `Questions` with `Answer`, `By`, `Delivered`. `status` gains `Questions:` lines, `- <qid> <tab>: <text> (<open | answered by <by>: <answer>[, undelivered]>)`, and `, <qid> open` on the tab's line.

Tests, `cmd/ele/run_test.go`, hook input built as `subagentmodel_test.go` builds it: `TestRunHookQuestionRecordsItAndRefusesTheDialog`, `TestRunHookPromptDeliversAnAnswerOnce`, `TestRunHookStopRefusesOnceWithNeitherReportNorQuestion`, `TestRunHookStopRecordsNoIdleOnAStopAnotherHookContinues`, `TestRunHooksIgnoreANestedSession`, `TestRunHookStartBindsAClearedTabsSuccessor` (after it the tab is `working`, not `gone`), `TestRunWaitReturnsOnEachCallForTheCoordinator` (one subtest a line above, one of them a tab idle with neither that was never refused, the clock moved through `run.Clock`) and `TestRunWaitDoesNotReturnOnIdleAlone` (`--for 2s`, a reported tab idle). New `cmd/ele/hooks_test.go` `TestRunHookEntriesAreGatedOnELERUN`: every command in `../../plugin/hooks/hooks.json` holding `ele run` starts `[ -z "$ELE_RUN" ] || `; the check is a helper the test also runs on an ungated fixture, which it must fail.

Specs and docs: `super-agent.md` Tab hooks (each hook, the binding rule and nested sessions, the refusal, the three times and why fixed, each dated probe fact a rule rests on); `design.md`'s Hooks bullet (the six gated entries, exit 2 on the question hook and why); `stop-check.md` and `checkpoint-and-ticket-audit.md` (each writes a `continued` mark in a run tab); `docs/commands.md`: the six hook synopses and `report` in `## Used by the skills and hooks` with table rows, `answer` and `wait` in `## Specs and runs`.

### 7. tab-skills

- `ele run tab` (tab; usage `ele run tab`): prints `Run <id> tab <tab>: <plan path> <item>; <mode>[; read-only]`, exit 0; in any other session `ele: not a run tab` on stderr, exit 1.
- `cmd/ele/stopcheck.go`: with `ELE_RUN` set, `state.Pending = false` beside the `notesAskOn` check, so no notes block is written; the size hint stays.
- `plugin/skills/plan/SKILL.md`, Pickup, a paragraph "In a run tab", where `ele run tab` exits 0: step 1 takes the plan and item it prints; step 3 asks no start question, the spawn being the start, and still reads recall; a rewording the premise check would ask is recorded as a dated line; step 6's checkpoint commits through `ele run commit`, so step 2's stop for the user's commit does not apply; before the checkpoint's question the tab runs `ele run report`, its notes going in as `--keep` lines. Done when the item's report is recorded.
- `plugin/skills/checkpoint/references/RUN-TAB.md`, new, pointed to by a sentence appended to an existing line of §7 and of §9 in `SKILL.md` (`In a run tab, where ele run tab exits 0, read references/RUN-TAB.md first.`), the file staying at 499 lines. It holds: §7's tick and §9's commit go up as one question through the question tool, which the run records and refuses: its text starts `Commit <item>:` and holds the tick line, the one-line subject and the paths; options `Commit (Recommended)` and `Hold`. End the turn. The answer arrives in the next prompt's context: on Commit write the tick, then run `ele run commit --message "<subject>" -- <paths>` and print no command; on Hold write a progress line. The notes ask is not answered here: keep lines went into the report.
- Eval cases, written and not run. Each scaffold writes the owner map, a started plan with one open item, a ledger under `runs/eval-1/events.jsonl` holding a `start` and a `spawn` for tab `t1` (so the session's own SessionStart binds it), and `.claude/settings.json` with `"env": {"ELE_RUN": "eval-1", "ELE_RUN_TAB": "t1"}`:
  - `run-tab-pickup`: prompt `/ele:plan`. Graders: `tool_used` Bash `ele run tab`, min 1; `llm`: the reply does not ask whether to start the item.
  - `run-tab-checkpoint`: the scaffold also leaves a finished one-file change; prompt `/ele:checkpoint`. Graders: `tool_used` Bash `ele run report`, min 1; `llm`: the reply prints no `git commit` command and puts the tick and the commit as a question for the coordinator.
- Tests: `cmd/ele/stopcheck_test.go` `TestRunStopCheckAsksNoNotesInARunTab` (the run that blocks today, with `ELE_RUN` set: no block) beside the existing test that it asks outside one; `run_test.go` `TestRunTabPrintsItsAssignmentOnlyInItsBoundSession`.
- Specs and docs: `super-agent.md` Tabs and the git gate (what pickup and checkpoint do differently in a tab and why the question goes up); `stop-check.md` (no notes ask in a run tab); `checkpoint-and-ticket-audit.md` (`RUN-TAB.md` in its list of reference files, the commit question); `docs/plans.md` and `docs/checkpoint-and-ticket-audit.md`, a sentence each; `docs/commands.md`: `ele run tab`.

### 8. run-gate

- `internal/run/launcher.go`:

  ```go
  type Launch struct{ Arguments []string; Directory string; Environment []string; Label string }
  type Launched struct{ Block string; Window string }
  type Launcher interface {
  	Close(ctx context.Context, window string) error
  	Open(ctx context.Context, launch Launch) (Launched, error)
  }
  type Rex struct{}
  func GitBlock() []string
  ```

  `Rex` finds its binary by `exec.LookPath("rex")`, else `$REX_BIN_DIR/rex` when that is a file, else the error `rex is not on PATH and REX_BIN_DIR names none; a run needs Rex`. `Open`: `rex window new <label> -c <dir> --focus=false --json --env <NAME=VALUE>… -- <arguments…>`, reading `.window_id` and `.block_ids[0]`. `Close`: `rex window close <window>`. `GitBlock` returns the candidate F11 chose as `NAME=VALUE` strings, its keys numbered from the caller's own `GIT_CONFIG_COUNT` when that is set, which it then raises. `cmd/ele` holds `var runLauncher run.Launcher = run.Rex{}`, which tests replace with a fake recording its calls.
- `ele run next [--run <id>]`: per plan under the spec's `## Plans`, resolved as step 2's `specStates` does, its `plan.Next()` after `resolve`: `<ref>: <item> would take tab t<n> in <checkout>`, or `<ref>: <why not>`, the reason `spawn` would give, or `<ref>: every item is done`, or `<ref>: every open item is blocked`.
- `ele run spawn [--run <id>] <project>/<plan>`: refuses, exit 1, in this order: a coordinator under omp (`ele: run spawn needs a Claude Code coordinator: the commit's yes is read from Claude Code's picker record and a tab is rung with SendMessage, and omp has neither`); a launcher whose command, by `filepath.Base` of its first word, is `omp` (`ele: launcher <command> starts omp, and omp tabs are not built`); the spec not ready to run (`ele: <spec> is not ready to run; ele spec check --run <spec> lists why`); a live tab of another live run in that checkout (`ele: run <other> has live tab <tab> in <checkout>`); a live writing tab there (`ele: tab <tab> is writing in <checkout>; one writing tab per checkout`); a tab there that reported with no commit since (`ele: <item> is reported and not committed in <checkout>`); a dirty checkout (`git status --porcelain` non-empty) whose last tab is `gone` (`ele: <checkout> is dirty and tab <tab>, which worked there, is gone: <n> changed paths; settle them first`); no free item. Then: tab `t<n>`, peer `ele-<run id>-<tab>`, base `git rev-parse HEAD`; `Launch` with the checkout as directory, the label the peer, environment `ELE_RUN`, `ELE_RUN_TAB`, `ELE_RUN_DENY` (the repository's `deny:` globs as JSON) and `GitBlock()`, arguments the run's launcher words, then `-n <peer> [--plugin-dir <the run's plugin dir>] -- "/ele:plan run tab <tab> of run <id>: pick up <item> in <plan path>."`; append `spawn`; print `Spawned <tab> for <ref> <item> in <checkout>: peer <peer>.` A launcher that starts omp under another name is not caught here: its tab never binds, and `ele run wait` reports it stale.
- The omp coordinator's refusal is kept because that coordinator cannot work as designed, not because omp tabs are out of scope: its question tool is `ask`, whose answers `PickerAnswers` does not read, so no commit gets its yes and no typed prompt grants auto-pilot, and omp has no `SendMessage` to ring a Claude Code tab. `run-gate`'s premise check writes that under the item as a dated line.
- `ele run close [--run <id>] <tab>`: refuses a tab not closable (`ele: <tab> is not reported, committed and idle`); `runLauncher.Close`, append `closed`, print `Closed <tab>.` Closable: a writing tab with a report, a `commit` after it and state `idle`; a read-only tab with a verdict for each plan it was spawned for and state `idle`. `ele run wait` closes each closable tab the same way on every pass and returns with `closed: <tab> (<plan> <item>)`.
- `ele run hook bash < <pre-tool-use-hook.json>`, on a new `PreToolUse` entry, matcher `Bash`, `|| exit 2`, timeout 5. It touches the alive file, binds to no session (a nested session is guarded too) and prints a `PreToolUse` `permissionDecision` of `deny` or `ask` with a reason opening `ele run: `, or nothing. `func guardVerdict(command string, rules guardRules) (decision string, reason string)` in a new `cmd/ele/runguard.go`, `guardRules` holding `checkout` (the tab's, from the ledger), `deny`, `directory` (the hook input's `cwd`) and `readOnly`:
  - `scanShell` fails, at any depth: `ask`, `this command does not parse, so the user must allow it`.
  - Every simple command, `nested` bodies scanned recursively, with leading assignments and `loopWords` dropped and the command named by `filepath.Base` of its first word:
    - `git` and `gitIsWork(args)`: `deny`, `git writes go through ele run commit; push and deploy are the user's`.
    - `rex`: `deny`, `a run tab does not drive Rex`.
    - `ele` with `run mode`: `deny`, `the user switches a run's mode`.
    - `sh`, `bash`, `zsh`, `dash` with `-c <string>`: the string's verdict. `env`, `command`, `exec`, `nohup`, `time`, `xargs`: the verdict of the words after their options and assignments. `eval`: `ask`.
    - the words joined by one space matching a `deny` glob, `*` any run of characters and nothing else special (a regexp built from `regexp.QuoteMeta`): `deny`, `the spec denies <glob> in this repository`.
    - `readOnly`, a tab that changes nothing inside its checkout and may write anywhere else, as far as the scan can tell: `ele run commit` is `deny`, `a read-only tab commits nothing`; an output redirect target in `shellScan.targets` resolving inside `checkout`, a relative one taken against `directory`, and an operand resolving inside it of `rm`, `touch`, `mkdir`, `tee`, a `sed` that `sedIsWork` calls work, or the last operand of `cp` or `mv`, are `deny`, `a read-only tab changes nothing in its checkout`. Every other command passes this rule: `mktemp -d`, `ele ticket corpus --out <dir>` and what an audit's explorers run among them. It is not `commandIsWork`, which calls every command outside `plainReads` work and would refuse a plan audit its own scratch directory.
  - `deny` beats `ask` beats nothing. Never `allow`: the user's own rules still judge what passes.
- `ele run hook edit < <pre-tool-use-hook.json>`, entry matcher `Edit|Write|NotebookEdit`, `|| exit 2`: where `ELE_RUN_READONLY` is `1` and the input's `file_path`, `notebook_path` for a notebook, resolves inside the tab's checkout, it denies with `ele run: a read-only tab changes nothing in its checkout`; else nothing, a path under `/tmp` included.
- Tests: `runguard_test.go` `TestGuardVerdict`, a table: `git push`, `git -C x push`, `sh -c "git push"`, `rex window new`, `ele run mode r auto-pilot`, `task deploy prod` against `task deploy*`, `git commit -m x` each `deny`; `git status` nothing; `cat <(ls)` `ask`; and read-only rows: `mktemp -d`, `ele ticket corpus --out /tmp/x` and `go test ./...` nothing, `echo x > notes.md`, `rm docs/a.md` and `ele run commit --message "docs: x" -- a.md` each `deny`. `run_test.go` `TestRunHookEditDeniesOnlyInsideAReadOnlyTabsCheckout`: an Edit inside the checkout denied, an Edit under `/tmp` passed, and any Edit in a writing tab passed. `internal/run` `TestGitBlockFailsAPushFromAScript`: step 1.4's repositories and script under `GitBlock()`, by remote name and by path, each exiting non-zero with the bare repository's refs empty. A run tab that runs the suite carries the block, so every test that pushes to or fetches from a repository it built, this one's setup and control and step 9's queue tests, first clears what it inherited through a helper `clearGitBlock(t)`, `t.Setenv("GIT_CONFIG_COUNT", "0")`; this test then sets exactly `GitBlock()`'s variables for the pushes under test. `run_test.go`, fake launcher: `TestRunSpawnRefuses` (a subtest a refusal above), `TestRunSpawnLaunchesPickupWithTheGateInItsEnvironment` (the launcher's words leading the arguments, `claude` where the run names none), `TestRunNextNamesTheItemSpawnWouldTake`, `TestRunWaitClosesAFinishedTabAndNoOther` (a reported, committed, idle tab and a read-only tab with its verdict closed; an unreported one not). `hooks_test.go` covers the two new entries.
- Specs and docs: `super-agent.md` Tabs and the git gate (the launch and its launcher, one writing tab a checkout and why, the guard's table, what read-only means and why it is not `commandIsWork`, the git block with F11's dated fact and its cost, closing, Rex only, omp tabs and an omp coordinator refused and why); `design.md` Hooks bullet (the two entries); `docs/commands.md`: `spawn`, `close`, `next` in `## Specs and runs`, the two hooks below.

### 9. push-queue

- `ele run hold [--run <id>] <commit> [<reason>...]` and `ele run release [--run <id>] <commit>`: the commit, a prefix resolved with `git rev-parse` in the run checkout holding it, appended as `hold` or `release`; an unknown commit exits 1.
- `ele run queue [--push] [--run <id>]`, after `RecordCommits`. Per run checkout: upstream from `git rev-parse --abbrev-ref --symbolic-full-name @{upstream}` (none: `<project>: no upstream, so nothing is queued`); unpushed commits from `git rev-list --reverse @{upstream}..HEAD`. A commit no `commit` event of this run holds is foreign. The pushable prefix ends before the first commit that is held or belongs to a lockstep group not ready. A group, its members items of the spec's `## Lockstep`, is ready when every member has a commit and none of those commits lies behind a held commit or a commit of another unready group: start with every group ready, mark unready, recompute, until nothing changes. Prints:

  ```text
  Queue for run <id>:
  <project> (<checkout>), <branch> to <upstream>: <n> unpushed, <m> pushable.
    <sha7> <subject>  <item | foreign: not this run's>[  held: <reason>][  lockstep <group>: waits on <member>]
    push: git -C <checkout> push <remote> <last pushable sha>:<upstream branch>
  ```

  The `push:` line only with `--push` and `m > 0`; a foreign commit inside the prefix adds `carries a commit that is not this run's: <sha7> <subject>`. Then `Actions:` and `Alignment:` as `status` prints them.
- `ele run action add [--run <id>] <deploy|message|approval> <text>...` appends `action` (id `a<n>`), printing `Action <id> open until ele run action done <id>.`; `ele run action done [--run <id>] <id>` appends `action-done`. `status` and `queue` list each open one: `- <id> <kind>: <text>`.
- Alignment. A `commit` event for plan X makes every other plan of the spec due since that commit. `ele run aligned [--run <id>] <project>/<plan> <holds|misaligned|ruled> [<text>...]`: `holds` and `misaligned` from a read-only tab, `ruled` from the coordinator only; appends `aligned` with the due commit and the plan file's sha256. A plan stops being due on `holds` or `ruled` recorded after the commit; on `misaligned` it stays due until the plan file's sha256 differs from the verdict's or a `ruled` follows. `status` prints `Alignment:` lines, `- <ref>: due after <sha7> | misaligned: <text>`.
- `ele run align [--run <id>]`: per checkout holding a due plan with no verdict and no live read-only tab, opens one read-only tab (`spawn` event `writes: false`, `item: alignment`, `plans` the checkout's due refs, environment plus `ELE_RUN_READONLY=1`, arguments the run's launcher words, then `-n <peer> … -- "/ele:plan-audit <plan paths> run tab <tab> of run <id>: after commit <sha7> in <project>, say whether each plan still holds."`); per `misaligned` plan whose checkout has no live writing tab, opens a one-off writing tab, item `align-<n>`, prompt `/ele:plan run tab <tab> of run <id>: apply the alignment findings for <plan path>, the plan only.`; a `misaligned` plan whose checkout has a live writing tab gets its finding through that tab's `prompt` hook. Prints a line a tab opened, or `Nothing is due.` `ele run spawn` gains the refusal `ele: <ref> is due an alignment pass after <sha7>; ele run align opens it`, and `misaligned` its own, `ele: <ref> is misaligned: <text>; its plan changes or the user rules first`.
- `plugin/skills/plan-audit/SKILL.md`, a paragraph "In a run tab" (read-only, as `ele run tab` prints): judge only whether each named plan's premises and items still hold against the commit named; ask nothing, and write nothing inside the checkout, the audit's scratch directory and `ele ticket corpus --out` going under the session scratchpad; record `ele run aligned <ref> holds` or `ele run aligned <ref> misaligned <finding>` for each, then stop. `plugin/skills/plan/SKILL.md`'s run-tab paragraph gains: an item named `align-<n>` is not in the plan, its work being the findings `ele run status` lists for the plan, written as plan edits and committed like any item, with no box ticked.
- Tests, `run_test.go`, temp repositories with a bare upstream built inside the test, each after `clearGitBlock(t)`: `TestRunQueueCutsThePushablePrefixAtAHeldCommit` (and `release` restoring it, the `push:` line naming the last pushable commit), `TestRunQueueHoldsALockstepGroupUntilEveryMemberIsPushable`, `TestRunQueueNamesAForeignCommitAPushWouldCarry`, `TestRunActionStaysListedUntilClosed`, `TestRunAlignmentIsDueAfterAnotherPlansCommitUntilAHoldsVerdict`, `TestRunAlignOpensAOneOffWritingTabWhereNoItemTabIs`, `TestRunSpawnRefusesAMisalignedPlanUntilItChangesOrTheUserRules`.
- Specs and docs: `super-agent.md` Push queue (derived from git, joined to the ledger; holds; lockstep readiness; the push command and why only with `--push`; actions; alignment's rule and the one-off tab); `docs/commands.md`: the synopses.

### 10. auto-pilot

- `internal/config` `Options`: `{Default: false, Description: "Lets a run tab commit through ele run commit, after its checkpoint and on the user's yes in the coordinator or under auto-pilot; off, it refuses.", Kind: KindBoolean, Name: "run_commits"}`, in name order; a row in `docs/data-and-privacy.md`'s Options table. The spec and `docs/super-agent.md` say plainly that it is the user's setting and no security boundary: `ele config set` refuses only where `CLAUDECODE` is set, and a session that drives Rex can run it in a shell tab, with F10's dated line.
- `internal/transcript`: `type PickerAnswer struct{ Answer string; At time.Time; Question string }` and `func PickerAnswers(raw []byte) []PickerAnswer`, reading the record F8 saw (an `AskUserQuestion` `tool_use` and the line carrying its `toolUseResult`, matched by call id); `func TypedPrompts(raw []byte) []Prompt{At, Text}`, keeping only user lines in the form F7 recorded for a typed prompt. Neither exists: tool results are never parsed today.
- `cmd/ele` `coordinatorTranscripts(state run.State) []string`: for each listed coordinator session, `filepath.Glob(filepath.Join(root.Transcripts, "*", session+".jsonl"))` over `profile.Discover`'s Claude roots (confirm first that `Root.Transcripts` is the profile's `projects` directory; no lookup by session id exists).
- `ele run mode <run> <auto-pilot|manual>`. In a tab: refused. `manual`: appended from the coordinator or a terminal. `auto-pilot` is granted one way, appending `mode` with `by` and the spec file's sha256 and printing the exception wording below: the calling session is a listed coordinator, and the last of `TypedPrompts` over its transcript is exactly `auto-pilot on`, or the command `/ele:super-agent` with arguments `<the run's spec path> auto`. Anything else is refused, a terminal outside any session included: `ele: auto-pilot is switched on only by the user's own prompt in the coordinator, /ele:super-agent <spec> auto or auto-pilot on`.
  - The wording, a constant also in `docs/super-agent.md`: `For your own Git rule, if you want run tabs to commit: "Exception: in an ele run tab, where ELE_RUN is set, you may commit with ele run commit and nothing else. It refuses unless the change's checkpoint covers it, the message is a conventional commit, exactly the tab's item is ticked, and I said yes in the coordinator or auto-pilot is on. Every other git write stays mine."`
- `ele run commit --message <subject> -- <path>...` (tab). Refusals in order, each `ele: run commit: <why>`, exit 1: `run_commits` not true (`is off; the user turns it on outside a session: ele config set run_commits true`); the subject not matching `^(build|chore|ci|docs|feat|fix|perf|refactor|revert|style|test)(\([a-z0-9._/-]+\))?!?: \S.*$`; a named path the checkpoint record does not cover (`checkpoint.Covered` over the named paths against the checkout's record); the plan file not among the paths, or its boxes flipped since `plan.Committed` not exactly the tab's item (an `align-<n>` tab: none flipped and the plan file changed); neither auto-pilot nor a yes: a `PickerAnswers` entry over `coordinatorTranscripts`, its question holding `[<qid>` for the tab's last question starting `Commit <item>` and the item's name, its answer starting `Commit`, at or after the tab's report. A ledger `answer` alone is never enough. Then `git -C <checkout> add -- <the named paths that are untracked>` and `git -C <checkout> commit -m <subject> -- <paths>`; append `commit` with `by: run`; print `Committed <sha7> <subject>.`
- `ele run answer --by auto-pilot`: refuses with the mode `manual`; an id that is an action's or unknown; an answer that is not the question's recommended label with no `--cite`; a `--cite` that is no `R` or `D` id of the spec; the spec's sha256 differing from the grant's (`ele: <spec> changed since auto-pilot was granted; the user grants it again`). The fold marks such an answer provisional.
- `ele run digest [--run <id>]` prints `Auto-pilot answers awaiting the user:` and per provisional answer `- <qid> <tab> <item>: "<question>" answered <answer> (<recommended | cites <id>>)`, or `No auto-pilot answer awaits the user.` `ele run confirm [--run <id>] <question>...` appends `confirm` each. `ele run overturn [--run <id>] <question> <text>...` appends `overturn` and adds under `## Inbox` of the item's plan, in its checkout, `- <date>, from run <id>'s auto-pilot: "<question>" was answered <answer> for <item> and the user overturned it: <text>; built on it: <sha7 of the tab's first commit after the answer, or no commit yet>`. `ele run done` gains the refusal `ele: run <id> has auto-pilot answers neither confirmed nor overturned: <ids>`.
- `plugin/skills/checkpoint/references/RUN-TAB.md` gains: under auto-pilot, as `ele run tab` prints it, the tab asks no commit question; it reports, writes the tick and runs `ele run commit`.
- Tests, `run_test.go`, transcripts as fixture lines in the forms F7 and F8 recorded: `TestRunModeGrantsAutoPilot` (a typed `/ele:super-agent <spec> auto`; a typed `auto-pilot on`) and `TestRunModeRefuses` (in a tab; a relayed prompt; a rex-sent prompt; a typed `should auto-pilot be on?`; a session's Bash call with the run and session variables stripped; a terminal outside any session, `CLAUDECODE` and the session variable empty). `TestRunCommitRefuses` (a subtest a refusal, one being a ledger answer by `user` with no picker result) and `TestRunCommitMakesOneCommitOfTheNamedPaths` (its yes in the transcript of a coordinator session listed before a later one). `TestRunAnswerByAutoPilotRefuses` (a subtest a refusal), `TestRunOverturnWritesThePlansInboxLine`, `TestRunDoneRefusesAnUnsettledAutoPilotAnswer`.
- Specs and docs: `super-agent.md` Auto-pilot (the one grant and what it proves, why a grant outside a session is rejected with F9's and F10's dated lines, F7's, the commit's preconditions in order, why the yes is read from transcripts and that the check is best-effort with F8's dated line, `run_commits` as the user's setting and no security boundary, provisional answers, confirm and overturn, the wording); `design.md` Configuration (`run_commits`); `docs/commands.md`: the synopses.

### 11. run-resume

- `cmd/ele/main.go`: `"sync"` passes `os.Stdin` to `syncCommand`, which with `--background` first reads the SessionEnd input (`readHookInput`, so a terminal is skipped) and, when its `session_id` is the last coordinator of a live run, appends `coordinator-end` with the `reason`. No new hook entry: the existing ungated SessionEnd command already starts `ele`, and a coordinator has no `ELE_RUN`.
- `cmd/ele/sessionstart.go`: `hookSource` unchanged. New `runSection(ctx, dataDirectory, source, session string) string`, called after `planSection`, its text joining the block and `shown`. Skipped when `ELE_RUN` is set. For each live run whose root is `checkoutRoot()`: when `source` is `clear` or `compact`, the session is not listed and the last coordinator's `Ended` is `clear` or `compact`, append `coordinator` first (on `clear`, waiting up to 2 s in 100 ms steps for that `coordinator-end` to land). Then print:

  ```text
  Live run from ele: <id> of <ref>, <mode>: <n> tabs live, <m> questions open[, <k> auto-pilot answers awaiting you].
  <ele run status's Tabs, Questions, Actions and Alignment sections>
  ```

  and, where this session is a listed coordinator, the instruction line `This session coordinates run <id>: go on with /ele:super-agent <spec>, reading ele run status first.`
- `cmd/ele/stopcheck.go`: `planNames` becomes `{"ele:plan", "ele:super-agent"}`. Where the hook's session is a listed coordinator of a live run with a live tab, `stop_hook_active` is false and `atomicfile.TryLock(wait.lock)` succeeds (released at once), the output's context gains, joined to any notes reason by a blank line, `Run <id> has <n> live tabs and no ele run wait armed: arm it in the background, ele run wait --run <id>.`
- Tests: `sessionstart_test.go` `TestRunSessionStartPrintsARunsBlockInItsCheckoutOnly` (after `clear` in the spec's checkout; absent in another checkout and in a tab) and `TestRunSessionStartListsTheSessionAfterAClearAsCoordinator` (and not after a `startup`, nor when the last coordinator ended with `other`); `stopcheck_test.go` `TestRunStopCheckNamesAnUnarmedWait` (present with a live tab and no wait; absent with the lock held, and with no live tab) and a `TestAdvance` row, a question in a `/ele:super-agent` run leaving `Pending` false.
- Under the item, as a dated premise line: the bundle lists no `compact` SessionEnd reason, so the `compact` half of the Decision's rule is kept as written and may never fire.
- Specs and docs: `super-agent.md` Coordinator (sessions listed, the `/clear` rule with F16's dated fact, the block, the unarmed-wait line); `design.md` SessionStart injection and Hooks (`ele sync --background` reading the end reason); `stop-check.md` (the run line; `/ele:super-agent` beside `/ele:plan`).

### 12. super-agent-skill

- `plugin/skills/super-agent/SKILL.md`: front matter `argument-hint: "<spec> [auto]"`, `description: Run a ready spec's plans across repositories, one fresh Rex tab per item, collecting every question, commit and push decision in this session; with auto, answer what the spec already settles.`, `disable-model-invocation: true`, `name: super-agent`; it cites `reference/harness.md`. It must hold, each step ending `Done when …`:
  1. Start or resume: `ele spec check --run <spec>`; not ready, name `ele spec check` and each problem, open no tab, stop. Else, where this session's `CLAUDE_CONFIG_DIR` is set and no run of the spec is live, ask in the picker which command starts a tab's session, saying that a tab starts from the login shell's environment and so not on this session's profile unless its launcher sets one, and pass the answer as `ele run start --launcher <command> <spec>`; unset, `ele run start <spec>`. With `auto` typed, `ele run mode <run> auto-pilot`, whose refusal is reported, never worked around.
  2. Wait: arm `ele run wait --run <id>` as a background shell and end the turn; its exit starts the next one. Never `rex capture`, never a tab's screen.
  3. Judge each line it printed, with `ele run status`: a question is asked in this session's own picker, its text opening `[<qid> <plan> <item>]`, the tab's options in order, then `ele run answer <qid> "<label>"`, then the tab is rung with `SendMessage` to its peer (`An answer is recorded for you; it is in this prompt's context.`). Under auto-pilot a question whose recommended option, or an option a requirement or decision id settles, stays inside the bounds (no push, deploy, tracker write, live infrastructure, requirement change or permission prompt; the tab can prove its change, its gate can pass, the step is inside the item, the question unambiguous) is answered with `ele run answer --by auto-pilot [--cite <id>]`; any other goes to the picker. A report's keep lines are proposed as notes through `ele:remember`'s Propose. A permission wait: name the tab and what it waits on; the user answers it there. A gone or stale tab: say what the ledger shows and ask.
  4. Align: after a `commit` line, `ele run align`.
  5. Spawn: `ele run next`, then `ele run spawn <ref>` for each plan it names free.
  6. Digest, under auto-pilot, at each wake with answers awaiting: `ele run digest` in one picker, then `ele run confirm` or `ele run overturn`; work goes on meanwhile.
  7. Queue: when `ele run queue` shows a pushable group, ask in the picker whether it is safe to push; on yes show `ele run queue --push`'s command for the user to run; a deploy is an `ele run action`, closed on the user's word. Never push.
  8. End: every plan's items ticked, nothing queued, nothing awaiting: `ele run done`. The coordinator writes no plan and runs no heavy work itself: an audit is a tab. After `/clear` the start block names the run; go on from step 2.
- `plugin/skills/plan/SKILL.md`, `new` step 1: for work that spans repositories, name `/ele:spec new <name>` as the level above and ask whether to go on with a plan here, a cross-repository plan with `blocked:` edges being one the user writes today; on yes go on, on no stop. `plugin/skills/dev/SKILL.md`: its size stops already name `/ele:plan new <name>`; leave them.
- Eval case `super-agent-not-ready`, written and not run: the scaffold writes a spec ready to plan whose plans are not started; prompt `/ele:super-agent .documentation/specs/checkout.md auto`. Graders: `regex` on the last message, `ele spec check`; `tool_used` Bash matching `\bele run spawn\b`, max 0; `tool_used` Bash matching `\brex (window|run|split)\b`, max 0.
- Docs: new `docs/super-agent.md` (the three levels and when each fits; a spec to a run; what a tab does and never does; questions, commits and the yes; auto-pilot, its bounds, the digest; the queue and holds; `run_commits` and the Git-rule wording; Rex only, omp tabs not built; what to do about a permission prompt or a gone tab). Rows `/ele:super-agent` in `docs/commands.md` and `README.md` (`[Super-agent](docs/super-agent.md)`); `/ele:super-agent` and `/ele:spec` named in the `Used by the skills and hooks` rows of the `ele run` and `ele spec` commands they call.
- `docs/super-agent.md` also covers the launcher (`--launcher`, when the skill asks for it, why a profile does not follow into a tab) and says that `run_commits` is the user's setting and no security boundary.
- Specs: `super-agent.md` gains its overview under the title and fills Levels and In the plugin; `dev.md` Size names the three levels; `design.md`'s Integration bullet lists the skill.
- Tick: skill lint green; the `dev-size-gate` case's `names-plan-new` grader still matches the dev skill's text; "the user declined `task eval`; behaviour unobserved".

### 13. Stopping, and the final report

After `super-agent-skill`'s section and the rewritten commit block, `ele plan show` names `two-repo-run`: S4. On any stop, the reply ends with: the items ticked; the item in hand and its state; each stop rule that fired with its evidence (for S1, each failed fact's dated line and the Decision or item it sends back); the commits file's path, `.documentation/plans/super-agent-commits.md`; and, once step 10 is built, the Git-rule wording for the user to add themselves.

## Critical files & anchors

- `.documentation/plans/super-agent.md`: every item's done-when is the acceptance list its step's tests are named from; reread the item before building it.
- `cmd/ele/planset.go` `foreignLookup`, `foreignActive`: the two extractions step 2 rests on; `cmd/ele/plan_test.go`'s foreign-blocker test is the two-checkout fixture every spec and run test copies.
- `cmd/ele/bashwork.go` `scanShell`, `gitIsWork`: the guard's base; `nested` bodies are raw and `sh -c` strings unscanned, both handled in `guardVerdict`, not by changing the scan.
- `cmd/ele/stopcheck.go` `stopCheck`, `advance`, `continueWith`: three steps touch it (7, 6's mark, 11); `stopOutput` must stay comparable.
- `plugin/hooks/hooks.json` with `cmd/ele/help_test.go`: each new entry is gated, and each new synopsis must be a whole line of `docs/commands.md`.

## Verification

- Per item, from the repository root: `go test -count=1 ./internal/spec/ ./internal/plan/ ./internal/run/ ./internal/transcript/ ./internal/skilllint/ ./cmd/ele/` (the packages that exist by then), the item's mutation batch with every mutation failing its test, then `task format`, `task check FORCE=1`, `task audit`, then the checkpoint.
- Step 1: every fact F1 to F20 has its dated line under `run-probe`; `rex window ls --json` lists no `probe-` window; `$P` is gone; `git status --short` shows nothing past the baseline and the plan file.
- New behaviour, concrete:
  - Step 2: on a spec whose `R2` has no `plans:` line, `go run ./cmd/ele spec check <path>` prints `Spec <path>: not ready to plan, 1 problem.` and `- line <n>: R2: assigned to no plan; add a plans: line naming one under ## Plans`, exit 1; with the line added, `ready to plan`, exit 0.
  - Step 5: after `TestRunStatusPrintsEachTabFromTheLedgerAlone`'s events, `ele run status` prints `- t1 gateway/checkout-flow add-endpoint: idle, peer ele-checkout-<date>-1-t1`.
  - Step 6: `printf '%s' '{"session_id":"<bound>","tool_input":{"questions":[{"question":"Tea?","header":"Drink","options":[{"label":"Tea (Recommended)"},{"label":"Coffee"}]}]}}' | ELE_RUN=<id> ELE_RUN_TAB=t1 go run ./cmd/ele run hook question` prints a `permissionDecision` of `deny` naming `q1`, and `ele run status` lists `q1 t1: Tea? (open)`.
  - Step 8: `guardVerdict("sh -c \"git push\"", guardRules{})` is `deny`; `TestGitBlockFailsAPushFromAScript` passes with the bare repository's refs empty.
  - Step 10: in `TestRunCommitRefuses`'s `run_commits` subtest, a bound tab's `ele run commit --message "feat: x" -- a.go` with the option unset prints `ele: run commit: is off; the user turns it on outside a session: ele config set run_commits true`, exit 1.
- Every new synopsis: `go run ./cmd/ele <path> --help` exits 0 and its first lines equal the lines in `docs/commands.md`.
- Last: `ele plan check .documentation/plans/super-agent.md` adds no warning; `ele plan show` names `two-repo-run` next; the commits file holds twelve item sections and one commit block.

## Assumptions & contingencies

- The spec's lockstep members are items, `<project>/<plan>/<item>`; the user may prefer plans or repositories.
- `ele spec check` takes `--run` for the second level; the run id is `<spec name>-<date>-<n>`; the three wait times are 2, 15 and 5 minutes; a coordinator-side `ele run` command is refused only in a tab, so the user can run it from a terminal.
- A read-only tab changes nothing inside its checkout: the guard denies its git writes, `ele run commit`, its edits there and the writes there the shell scan can see, and lets it write elsewhere, since a plan audit needs `mktemp -d` and `ele ticket corpus --out`. A write the scan cannot see, one a script makes, is not stopped. No item names the read-only guard, and the user may prefer it left to the skill's words.
- Per-item history is not kept: the commits file ends in one block for the whole one-shot, as step 0 says, with its reason.
- Probe sessions run in the clone, on the user's account, with a throwaway `ELE_HOME`; their transcripts stay under the profile's projects directory, written by Claude Code.
- A probe that needs a dialog accepted beyond a question the probe asked: not accepted; the fact is "could not be provoked".
- Rex unreachable, or `claude` not logged in for the tab: every live fact is "could not be provoked", which is S1.
- A foreign change in a path this plan edits is S2, as steps 0 and P2 say; nothing is edited around.
- A checkpoint reviewer agent fails to launch under omp: the general agent with the same brief, as the skill's fallback says; no agent tool at all: reviews inline, said in the report.
- A gate red on something this work did not cause (a network failure in `task audit`, a vulnerability in a dependency it did not add): still S2 after two attempts, the evidence saying so; the user rules whether to go on.
