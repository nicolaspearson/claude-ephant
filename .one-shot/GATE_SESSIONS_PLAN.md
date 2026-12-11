# One-shot: gate-sessions, with omp-support/stop-handlers

## Context

Ask: "one-shot the `.documentation/plans/gate-sessions.md` plan". User rulings, given by form:

- Build omp-support's `stop-handlers` first, then gate-sessions' `omp-stop-id`, each with its live omp check.
- Build all items, each done-when seen red then green; `task check FORCE=1` and `task audit`; one `/ele:checkpoint` over the lot; tick each item with its evidence line; one commit. Ticks and the commit are pre-approved.
- Close handoff `20261210-f4ba11` as picked up; `20261209-1d9bc2` stays pending.

In scope, six items: omp-support `stop-handlers`; gate-sessions `record-merge`, `foreign-edits`, `omp-stop-id`, `read-commands`, `disputed-foreign`. Left open, untouched: gate-sessions `two-session-check` (needs an installed release, then a 7-day count) and both plans' closing actions.

Premises re-checked at HEAD 31e058c this session, all holding: `internal/checkpoint` `Gate`, `ownPaths`, `turnEdits`, `lastTurn`, `Record`, `ReviewedBytes`, `sweepStale`; `cmd/ele` `checkpointGate`, `commandIsWork` (`gitReads`, `plainReads`); `internal/index` `disputingReply`; `plugin/hooks/hooks.json` `SessionEnd`; `plugin/hooks/pre/ele.ts` `session_stop`, `session_shutdown`. One drift: installed omp is 19.4.11, not 19.4.9. Read from the omp 19.4.11 bundle, not seen live: `/clear` runs `handleResetContextCommand` → `resetSessionContext()`, and `/fresh` runs `freshSession()`; each assigns a fresh `Bun.randomUUIDv7()` to the session's provider id, and `session_stop` is emitted with `session_id: this.sessionId`. So the "context reset" of `omp-stop-id`'s live check is an interactive `/clear`.

Rules that bind every step:

- NEVER run `task install`: the running session's hooks call `ele` from `PATH`. Live checks use a separate build in `$t`.
- NEVER run `task eval`.
- Go test funcs stay in byte order within their file (`go-test-sort` convention); helper funcs stay alphabetical as the files have them.
- Docs and specs cite a package and identifier, never a `.go` line number (`task lint-docs`).
- A dated `as of` in a spec only on a harness fact; use the day's date and `omp --version` as run.

## Approach

### 0. Preflight

1. `ele handoff close 20261210-f4ba11`.
2. Record `omp --version` (expected `omp/19.4.11`) as `$OMPV` for the dated lines.
3. Set up the live-check sandbox once, per `skill://omp-live-check` steps 1–2 (read it first), with these additions:
   - `mkdir -p "$t/repo" "$t/stub" "$t/head"`; `git archive HEAD plugin | tar -x -C "$t/head"` → `$t/head/plugin` is HEAD's plugin (combined `session_stop` handler, gate keyed on the event's id). It serves as "before" for both live checks.
   - `$t/repo`: `git init -q`, files `README`, `a.txt`, `b.txt`, `c.txt` (one line each), `git add . && git -c user.name=t -c user.email=t@t commit -qm init`. Four paths, so `ele checkpoint optout … README` is not refused as over half.
   - `( . "$t/env.sh"; ele owner add me --no-sync && ele owner add-path "$t" me && ele config set notes_ask false )` so the real stop-check stays quiet in step 9.
   - Replace `$t/bin/ele` (the runbook's wrapper) with one that also logs hook stdin, `<t>` being the literal `$t` value:

     ```sh
     #!/bin/sh
     case "$1 $2" in
     "checkpoint gate"|"checkpoint snapshot"|"stop-check "*)
     	input=$(cat)
     	printf '%s\t%s\n' "$1 $2" "$input" >> "<t>/calls.log"
     	printf '%s' "$input" | HOME="<t>" ELE_HOME="<t>/ele" PI_CONFIG_DIR= "<t>/ele-bin" "$@"
     	exit $? ;;
     esac
     HOME="<t>" ELE_HOME="<t>/ele" PI_CONFIG_DIR= exec "<t>/ele-bin" "$@"
     ```

   - Stub `$t/stub/ele` for step 1 and step 9a, executable:

     ```sh
     #!/bin/sh
     input=$(cat)
     case "$input" in *'"stop_hook_active":false'*) ;; *) exit 0 ;; esac
     case "$1 $2" in
     "checkpoint gate") sleep 8; printf '{"hookSpecificOutput":{"additionalContext":"GATE-MARKER-7f3a","hookEventName":"Stop"}}' ;;
     "stop-check "*) sleep 25; printf '{"hookSpecificOutput":{"additionalContext":"STOPCHECK-MARKER-7f3a","hookEventName":"Stop"}}' ;;
     esac
     ```

     8 s is under the gate's 10 s subprocess timeout, 25 s under stop-check's, each under omp's 30 s per handler, together 33 s.
   - Session file of the newest run in `$t/repo`: `f=$(ls -t $(ls -td ~/.omp/agent/sessions/*"$(basename "$t")"-repo | head -1)/*.jsonl | head -1)`.

### 1. stop-handlers live baseline, before any edit

`( . "$t/env.sh"; PATH="$t/stub:$PATH"; cd "$t/repo"; omp --plugin-dir "$t/head/plugin" -p "Reply exactly: ok" )`, then on its session file `grep -c STOPCHECK-MARKER-7f3a "$f"` and `grep -c GATE-MARKER-7f3a "$f"`.

- Expected: `STOPCHECK-MARKER-7f3a` count 0 (the 33 s handler's result dropped). Note the gate marker's count too.
- If the stop-check marker is present (not dropped): do NOT build step 2. Write under `stop-handlers` in `.documentation/plans/omp-support.md` the line `- as of <date>, omp <version>, print mode, a stub ele making the gate 8 s and stop-check 25 s in the one handler: stop-check's text was delivered, not dropped; the stop-handler Decision goes back to the user`, leave it unticked, and in step 5 take the fallback named there.

### 2. stop-handlers (omp-support): two `session_stop` handlers

`plugin/hooks/pre/ele.ts`, replacing the one `on("session_stop", …)` registration:

```ts
type StopEvent = { session_file?: string; session_id: string; stop_hook_active?: boolean };

// One handler per command: omp gives each handler 30 s and drops a late one's result whole, and together they can take longer.
const stop = (args: string[], timeoutMs: number, sessionId: (event: StopEvent, ctx: Context) => string) =>
	guarded(async (event: StopEvent, ctx) => {
		if (!event.session_file) return undefined;
		const result = await run(
			args,
			{ cwd: ctx.cwd, session_id: sessionId(event, ctx), stop_hook_active: event.stop_hook_active ?? false, transcript_path: event.session_file },
			ctx,
			timeoutMs,
		);
		if (!result) return undefined;
		const { context, message } = parseOutput(result.stdout);
		if (message) ctx.ui.notify(message, "info");
		// Advisory, not a block: ele never forces a stop, and neither command adds context once stop_hook_active is set.
		return context ? { additionalContext: context, continue: true } : undefined;
	});
on("session_stop", stop(["checkpoint", "gate"], 10_000, (event) => event.session_id));
on("session_stop", stop(["stop-check"], 28_000, (event) => event.session_id));
```

`StopEvent` goes with the file's other types, `stop` beside `sync` and `start`. 28 000 ms: under omp's 30 s, the figure the omp-support Decision's rejected option used. Step 5 changes the gate's `sessionId` argument.

`omp/ele.test.ts`:

- `load()`: `handlers` becomes `Map<string, Handler[]>`, `on` appends. Add `fireAll(event, payload = {})`: runs every handler of the event in registration order, returns the array of results. `fire` = `(await fireAll(event, payload))[0]`. Return `fireAll` from `load`.
- Replace "a stop continues with both hooks' context and shows their message" with "each stop handler continues with its own hook's context": same env setup; `expect(handlers.get("session_stop")).toHaveLength(2)`; `await fireAll("session_stop", { session_file: "/s/file.jsonl", session_id: "sid", stop_hook_active: false })` equals `[{ additionalContext: "A", continue: true }, { additionalContext: "B", continue: true }]`; notes `[["Context 160k.", "info"]]`; `calls()` is gate then stop-check; the gate's stdin equals `{ cwd: scratch, session_id: "sid", stop_hook_active: false, transcript_path: "/s/file.jsonl" }` (step 5 changes this id) and stop-check's the same.
- "a quiet stop lets the turn end" and the no-`ele`-on-`PATH` test: `fireAll("session_stop", …)` equals `[undefined, undefined]`.
- The handler-keys test keeps passing unchanged (`[...handlers.keys()]`).

Specs (content each must hold):

- `.documentation/specs/design.md`, omp bullet under Integration, the `session_stop` clause: two handlers, `ele checkpoint gate` then `ele stop-check`, each inside the 30 s omp gives a handler, stop-check's subprocess stopped at 28 s; omp runs them in registration order and joins their contexts under one advisory `continue`, never a block; reason: one handler running both could take 40 s and omp drops a timed-out handler's result whole; dated live fact from steps 1 and 9a (`as of <date>, omp <version>, print mode: …`).
- `.documentation/specs/stop-check.md`, the "Under omp" bullet: stop-check runs from its own `session_stop` handler, registered after the gate's, with the same input, its subprocess stopped at 28 s.
- `.documentation/specs/checkpoint-and-ticket-audit.md`, the "Under omp" bullet: the gate runs from its own `session_stop` handler, apart from stop-check's.

### 3. record-merge: `Record` carries the previous record's entries

`internal/checkpoint/state.go`:

- Extract `func dirtyPaths(ctx context.Context, root string) []string`: the body of `DirtyPaths` up to and including `slices.Compact` (every changed or untracked path, sorted, uncapped, before the data-directory filter). `DirtyPaths` calls it, then filters and caps as now. No equivalent uncapped helper exists.
- In `Record`, after the frozen-copy loop and before `writeTemp` of the state:
  1. `previous, _ := ReadState(file)`; candidates = its entries whose path is not in `frozenPaths`. No previous record or no candidate: skip the rest (no git call).
  2. `dirty := dirtyPaths(ctx, root)`; drop a candidate not in it (`slices.BinarySearch`): committed or reverted, it leaves the record.
  3. For each left, `copied, ok := ReviewedBytes(ctx, root, entry.Path)`; `!ok` drops it (copy missing, altered, or entry unhashed). `copied != devNull`: `copyFile(copied, filepath.Join(copies, entry.Path))`, an error failing the record; a deleted entry (`devNull`) carries with no copy.
  4. Append each carried entry, hash unchanged, to `state.Paths`, after the `saw.Paths` comparison, which stays over frozen paths alone.
  5. `.paths` content becomes `strings.Join(append(frozenPaths, carriedPaths...), "\n") + "\n"` (the `.frozen` format `Freeze` writes), replacing the raw `frozen` bytes.
- Doc comments: `Record` states the carry rule and keeps its reason (dirt off the change list and an edit since the freeze were never reviewed; a carry never marks unreviewed bytes covered); `ReviewedBytes` says "a checkpoint reviewed", and that it is the latest record holding the path; `ReviewedFile` says the record is per repository and holds every session's reviewed paths still dirty.

Wording, "the last checkpoint" → "a checkpoint" wherever coverage is meant:

| Where | New text |
| --- | --- |
| `cmd/ele` `checkpointCheck` | `not covered: %s has changed since a checkpoint, or none ran\n` and `covered: every changed path in %s is what a checkpoint reviewed\n` |
| `cmd/ele/help.go` overview row | `checkpoint check    whether a checkpoint covers every changed path` |
| `cmd/ele/help.go` `purposes["checkpoint check"]` | `Exit 0 when every changed path is what a checkpoint recorded, staged or committed since included; 1 when anything changed since, none ran, nothing is changed, or over 200 paths are changed.` |
| `cmd/ele/checkpoint_test.go` `TestRunCheckpointRecordSubcommandsRefuseBadCalls` | the new `not covered:` line |
| `docs/commands.md` (`check` exits 0 …) | "what a checkpoint recorded" |
| `docs/checkpoint-and-ticket-audit.md` step 1 | "only what changed since a checkpoint reviewed part of it" |
| `docs/pr.md`, `docs/reports.md` | "uncommitted changes no checkpoint covers" |
| `plugin/skills/checkpoint/SKILL.md` ("Covered in every repository: …") | "a checkpoint reviewed these exact bytes" |
| `plugin/skills/checkpoint/references/DELTA.md` | "Where a checkpoint froze a path on the change list and the record still holds those bytes"; "the bytes that checkpoint reviewed" stays |
| `plugin/skills/wrap/SKILL.md` | "Changes no checkpoint covers are unfinished." |

Stays: `Freeze`'s summary `changed since the last checkpoint`, its tests, and SKILL.md's quote of it (`**Delta scope**: when the freeze prints …`). Then `rg -U -n -i '(last|latest)\s+checkpoint'` over `cmd/ele/checkpoint.go cmd/ele/help.go docs/commands.md docs/checkpoint-and-ticket-audit.md docs/pr.md docs/reports.md plugin/skills/checkpoint plugin/skills/wrap internal/checkpoint` must list only `freeze.go`'s summary, `freeze_test.go` and that one SKILL.md quote.

Spec, `.documentation/specs/checkpoint-and-ticket-audit.md`:

- Rewrite the bullet starting "Record holds the frozen paths alone": Record holds the frozen paths, hashed as the last freeze saw them, and carries each entry of the previous record for a path this run did not freeze that is still dirty and whose kept copy still hashes to the entry, a reviewed deletion carrying with no copy, so one session's record leaves another's reviewed paths covered; an entry gone clean, or whose copy is missing or altered, is dropped, since a carry must never mark unreviewed bytes covered. Keep the refusal sentences that follow as they are. Add the residual: two records at once each carry from the record they read, and the later rename wins, dropping the earlier one's frozen paths.
- Gate bullet "The paths weighed pass when the latest record holds each" → "when the record holds each at its current bytes, whichever session's checkpoint put it there".

Tests, `internal/checkpoint/state_test.go` (helpers `project`, `freeze`, `state`, `reviewedFile`, `session` exist; the other session is `FreezeOptions{Session: "another-session"}` and `Record(…, "another-session")`):

- `TestRecordCarriesAReviewedDeletion`: `os.Remove` the committed `main.go`, freeze and record it as `session`; `b.go` frozen and recorded by the other session; `Covered(…, state, []string{"main.go"})` and `Reviewed` true, `ReviewedBytes(…, "main.go")` is `devNull, true`.
- `TestRecordCarriesAnotherSessionsEntryUntilItsBytesMove`: `a.go` recorded by `session`, `b.go` by the other; `Covered` for `a.go`, `Reviewed`, and `ReviewedBytes` for `a.go` (its content the recorded bytes) hold. Then rewrite `a.go`: `Covered` false, `ReviewedBytes` still returns the copy with the recorded bytes.
- `TestRecordDropsACommittedEntry`: `a.go` recorded, then `git add` and commit it; `b.go` recorded by the other; `ReadState(reviewedFile)` holds no `a.go`, no `<file>.d/a.go`, `.paths` lacks it.
- `TestRecordDropsAnEntryWhoseCopyIsMissingOrAltered`: subtests `missing` (remove `<file>.d/a.go`) and `altered` (overwrite it); the other session's record returns no error; the new record holds no `a.go`; `Covered` for `a.go` false.

Gate subtest, `cmd/ele/checkpoint_test.go`, in `TestRunCheckpointGateWeighsOnlyWhatThisTurnWrote`: "the turn's own files recorded, then another session records its own": `CLAUDE_CODE_SESSION_ID=hookSession`; `snapshotHook`; `dirty`; freeze and record `main.go`; write `theirs.go`; set the id to `another-session`, freeze and record `theirs.go`, set it back; `gateHook` over `PROMPT:go, editMain, doneClaim` is empty. It blocks today.

### 4. foreign-edits: each session's edited list

`internal/checkpoint/state.go`:

- `func EditedFile(session string, root string) (string, error)`: errors on an empty argument (as `StateFile`), makes `stateDirectory()` (0o700), returns `<dir>/<sha1Hex(root)>.<sha1Hex(session)>.edited`. `root` is git's toplevel, as `Gate` holds it.
- `func ForgetEdited(session string)`: no return; empty session or unreadable directory does nothing; `os.ReadDir(stateDirectory())` and remove each name ending `"." + sha1Hex(session) + ".edited"`, in every repository. `os.ReadDir` plus suffix match, never `filepath.Glob`: a data directory path can hold `[`.
- `func foreignEdited(session string, root string) map[string]bool`: `os.ReadDir`; each name with prefix `sha1Hex(root) + "."` and suffix `.edited`, other than this session's own, read with `readLines`; a read error skips that file (unreadable reads as absent).
- `sweepStale`'s comment names the edited lists; its state-directory sweep already takes every file untouched for 7 days, the `.edited` and `.edited.tmp` names included. No code change there.

`internal/checkpoint/gate.go`:

- Split `lastTurn(path)`: `func renderTail(path string) string` reads and renders the last `transcriptTail` translated lines (the current body up to `text := strings.Join(rendered, "\n")`, returning `text`; "" for an empty or unreadable path); `func lastTurn(tail string) string` keeps the cut at the last `\x1eTURN` line and the `TrimRight`. `gate_test.go`'s five `lastTurn(path)` calls become `lastTurn(renderTail(path))`.
- `Gate` opens with:

  ```go
  tail := renderTail(input.TranscriptPath)
  // Before every return: another session's gate reads this list whether or not this stop weighs anything.
  saveEdited(ctx, input, tail)
  ```

  then the `StopHookActive` return as now; `turn := lastTurn(tail)` replaces the later `lastTurn(input.TranscriptPath)`.
- `func saveEdited(ctx context.Context, input GateInput, tail string)`, best effort, no return:
  1. `file, err := EditedFile(input.Session, input.Root)`; error returns.
  2. `edited, _ := turnEdits(tail, input.Root, nil)` (every edit call the tail holds, the prompt in it or not; `nil` skips the Bash classifier), plus each line of `readLines(file)` (the list so far; unreadable is empty).
  3. None: return, with no git call.
  4. Keep those in `dirtyPaths(ctx, input.Root)` and holding no newline (a newline-named path stays unlisted, so it weighs as before); sort.
  5. None kept: `os.Remove(file)`. Else write `strings.Join(kept, "\n") + "\n"` to `file + ".tmp"` (0o600) and rename onto `file`; a failed write or rename is ignored.
- `ownPaths(moved []string, turn string, input GateInput) []string` (callsite: `Gate` only): its two weigh-everything returns, the tail-cut one and the Bash-work one, return `withoutForeign(moved, input)`; the edit-named branch is unchanged. `withoutForeign` drops each path `foreignEdited(input.Session, input.Root)` names, reading the lists only in those branches. Update `ownPaths`'s comment.

`cmd/ele/checkpoint.go`:

- `hookInput` gains `Reason string \`json:"reason"\`` (fields stay alphabetical).
- `checkpointCommand`'s map gains `"end": checkpointEnd`.
- `checkpointEnd`: `newFlagSet("checkpoint end", stderr)`, no positionals (`rejectCall` otherwise); on a terminal stdin prints `ele: checkpoint end reads a SessionEnd hook's JSON on stdin` and returns 1; `readHookInput(stdin, &input)`; returns 0 doing nothing when `input.Reason` is `clear` or `resume`; else `checkpoint.ForgetEdited(input.SessionID)` and returns 0. It records no hook version and needs no repository. Its comment gives the reason: after `/clear` or `/resume` the process carries on under another id, so its files are still a live session's; the sweep takes that list.
- `cmd/ele/main.go` `usage`, after the `density` line: `  ele checkpoint end < <session-end-hook.json>`.
- `cmd/ele/help.go`: overview Hooks row `  checkpoint end       SessionEnd: forget the ending session's edited paths`; `purposes["checkpoint end"]` = `The SessionEnd hook: delete the ending session's lists of edited paths, which keep its uncommitted files out of other sessions' gates; nothing when the session ended by /clear or /resume, whose process carries on.`; append to `purposes["checkpoint gate"]`: ` At every stop it saves the paths the session's edit calls named and left dirty, which other sessions' gates leave unweighed.`

`plugin/hooks/hooks.json`: `SessionEnd` gets a first hook `{"command": "ELE_HARNESS=claude ele checkpoint end || exit 1", "timeout": 5, "type": "command"}` before the sync; the `description` says a session's end also deletes its edited-path lists unless it ended by `/clear` or `/resume`, and that each stop saves that list.

`plugin/hooks/pre/ele.ts`, `session_shutdown`:

```ts
// Together: omp gives this handler 2 s.
await Promise.all([
	run(["checkpoint", "end"], { session_id: ctx.sessionManager.getSessionId() }, ctx, 1_500),
	sync(ctx, 1_500),
]);
```

`omp/ele.test.ts`: new test "a shutdown forgets the session's edited paths and syncs": `await fire("session_shutdown")`; `calls().sort()` equals `['checkpoint end\t{"session_id":"01a2558b-377c-72e5-86d4-d4037dbab236"}', "sync --background\t"]`.

Tests, `cmd/ele/checkpoint_test.go`:

- Helpers: `gateHookAs(t, session, transcriptPath, stopHookActive) string` (`gateHook` calls it with `hookSession`); `endHook(t, session, reason string)` runs `checkpointCommand(ctx, []string{"end"}, …)` on `{"session_id":…,"reason":…}`, requiring exit 0 and no output.
- `TestRunCheckpointHooksRefuseATerminalAndPassBadInput`'s map gains `"end": "ele: checkpoint end reads a SessionEnd hook's JSON on stdin\n"`.
- New subtests of `TestRunCheckpointGateWeighsOnlyWhatThisTurnWrote`. Shared in the test: `other = "another-session"`; `bashTurn = PROMPT:go, BASH:sed -i '' 's/a/b/' main.go, doneClaim`; `tailCut` = the existing table's tail-cut entries; `theirs(stopHookActive, entries...)` writes `theirs.go` and requires `gateHookAs(t, other, transcriptFile(t, entries...), stopHookActive)` empty, the other session's stop saving its list (default entries `PROMPT:go, EDIT:theirs.go, Editing.`). Each subtest starts from `hookRepository`; "block X" means the block's context contains `Changed: X\n`.

| Subtest | Sequence | Expect | Red when removed |
| --- | --- | --- | --- |
| another session's listed file beside a Bash write | snapshot, dirty, theirs, gate `bashTurn` | block `main.go` | subtraction (Bash-work branch) |
| only another session's listed file moved | snapshot, theirs, gate `bashTurn` | empty | subtraction (Bash-work branch) |
| another session's listed file, the turn's start past the tail | snapshot, dirty, theirs, gate `tailCut` | block `main.go` | subtraction (tail-cut branch) |
| an ended session's file is weighed again | snapshot, dirty, theirs, `endHook(other, "other")`, gate `bashTurn` | block `main.go theirs.go` | end-hook delete |
| a cleared session keeps its list / a resumed session keeps its list | as above with reason `clear`, `resume` | block `main.go` | the `clear` skip, the `resume` skip |
| this session's own listed path still blocks | dirty, `gateHook` over `PROMPT:go, editMain, Editing.` (saves its own list), snapshot, dirty, gate `bashTurn` | block `main.go` | own-list skip |
| a list saved on a `stop_hook_active` stop | snapshot, dirty, theirs with `stopHookActive` true, gate `bashTurn` | block `main.go` | early save |
| a list saved from a tail-cut turn | snapshot, dirty, theirs with `PROMPT:go`, 400 × `Reading.`, `EDIT:theirs.go`, `Editing.`, gate `bashTurn` | block `main.go` | early save |
| a committed path leaves the list | theirs; `git add theirs.go`, commit; the other's stop again, by `gateHookAs` on the same transcript, not `theirs`; snapshot, dirty, write `theirs.go` with new content; gate `bashTurn` | block `main.go theirs.go` | dirty prune |
| a reverted path leaves the list | theirs; remove `theirs.go`; the other's stop again, by `gateHookAs` on the same transcript; snapshot, dirty, write `theirs.go`; gate `bashTurn` | block `main.go theirs.go` | dirty prune |
| a failed save leaves the verdict unchanged | snapshot, dirty, `os.Mkdir(EditedFile(hookSession, root)+".tmp")`, gate `PROMPT:go, editMain, doneClaim` | block `main.go`, exit 0, no stderr, no list file | none |

  The default `theirs` entries carry no done claim, which is the "no done claim" save; every `theirs` run has no baseline, which is the no-baseline save.

Docs and specs (content each must hold):

- `.documentation/specs/checkpoint-and-ticket-audit.md`:
  - Gate bullets: at every stop, before any early return and whatever the reply says, the gate saves the session's edited list: its list so far and the paths of every edit call the transcript tail holds, kept while dirty, in `checkpoint-state/<sha1 root>.<sha1 session>.edited`, through a tmp name and a rename; the two weigh-everything cases drop paths another session's list names; a failed save or delete changes no verdict and no exit code, and an unreadable list reads as absent. The list lives until its session ends: Claude Code's `SessionEnd` hook, unless the reason is `clear` or `resume`, since the process carries on under another id, and omp's `session_shutdown`, sending `ctx.sessionManager.getSessionId()`, run `ele checkpoint end`; an ended session's uncommitted files can block again, since no session owns them.
  - "The cost:" bullet gains the residuals, verbatim from the `foreign-edits` item: a path another session first edits in a turn still running when this turn stops, or edits before that session's transcript tail; another session's Bash-only or subagent writes; a session with the gate off saves no list; a killed session's list, and a cleared or resumed-away one's once its process exits, hides its files until a freeze's 7-day sweep; this turn's Bash write, and in the tail-cut branch its own edit, to a path another session listed goes unweighed, a session's own list from before `/clear` or `/resume` included; under omp, a session switch may leave the previous id's list until the sweep, not checked. Leave out the "until omp-stop-id" residual: step 5 builds it.
  - Sweep bullet: ended sessions' opt-outs, baselines and edited lists.
  - New identity bullet: the gate, its baseline, its edited list and its open-run and opt-out lookups key on the hook input's `session_id`; freeze, record, close and optout key on the environment's id, `CLAUDE_CODE_SESSION_ID`, or `PI_SESSION_ID` under omp; under Claude Code the two are equal, as of 2026-12-10 observed live after an interactive `/clear` (the Stop hook's `session_id` and the Bash tool's `CLAUDE_CODE_SESSION_ID` both took the new id) and earlier after `--resume`; as of 2026-12-10, read from the Claude Code 2.1.332 bundle's strings, not seen live, `/clear` fires `SessionEnd` with reason `clear` and an in-session `/resume` with `resume`, the reasons being `clear`, `resume`, `logout`, `prompt_input_exit` and `other`. Step 5 adds its omp sentence here.
  - Subcommands bullet: add `ele checkpoint end` (SessionEnd).
- `.documentation/specs/design.md`: the `checkpoint-state/` line adds each session's list of edited paths per root; the Hooks bullet says `SessionEnd` also runs `ele checkpoint end || exit 1`, with the `clear` and `resume` skip; the omp bullet says `session_shutdown` runs `ele checkpoint end` with the context's session id beside the sync, both inside the 2-second budget.
- `docs/checkpoint-and-ticket-audit.md`, "The Stop hook gate": a turn judged on everything that moved leaves out files another open session edited through its edit tools; each session keeps that list until it ends; what can still block: another session's Bash or subagent writes, a file first edited in a turn still running, an ended session's uncommitted file.
- `docs/commands.md`: fence line `ele checkpoint end < <session-end-hook.json>` after `density`; the hooks table row becomes gate, snapshot and end with "Stop, UserPromptSubmit and SessionEnd hooks: the checkpoint gate"; the prose says `gate`, `snapshot` and `end` read their hook's input on stdin, what `end` does, and the sweep sentence names the edited lists.
- `docs/data-and-privacy.md`: `checkpoint-state/` line adds the edited-path lists.

### 5. omp-stop-id: the gate's handler sends the context's id

- `plugin/hooks/pre/ele.ts`: the gate registration's third argument becomes `(_event, ctx) => ctx.sessionManager.getSessionId()`, with a comment: the snapshot's id, and the one omp's Bash tool sets as `PI_SESSION_ID`; the event's own is a fresh UUID after a context reset. stop-check keeps `(event) => event.session_id`.
- `omp/ele.test.ts`, the stop test from step 2: the gate's stdin `session_id` is `"01a2558b-377c-72e5-86d4-d4037dbab236"` (the snapshot's) while the event carries `"sid"`; stop-check's stays `"sid"`.
- Spec, `checkpoint-and-ticket-audit.md`: the omp bullet and the identity bullet say the gate's handler sends `ctx.sessionManager.getSessionId()` as the snapshot does, stop-check's keeps the event's id, with the dated fact from step 9b.
- Fallback, only if step 1 sent the stop-handler Decision back: keep HEAD's combined handler, build `input` per command inside its loop so the gate call alone gets `ctx.sessionManager.getSessionId()`; the stop test keeps its one-result shape and asserts the two ids; delete `omp-stop-id`'s `blocked:` line in `gate-sessions.md`.

### 6. read-commands

`cmd/ele/bashwork.go`: `"merge-base"` into `gitReads` (after `"ls-files"`), `"cmp"` into `plainReads` (after `"cd"`). `cmd/ele/bashwork_test.go` `TestCommandIsWork`, in the table's command order: `{command: "cmp -s a.txt b.txt", name: "a cmp of two files"}` and `{command: "git merge-base HEAD origin/main", name: "a git merge-base"}`, both reads. No spec sentence lists every read.

### 7. disputed-foreign

- `internal/index/events.go`: `disputingReply` = `(?i)(not|n't) a checkpoint|mid-task|read-only|no files? changed|not done|isn't done|waiting on|investigation|(another|other) session's|(not|n't) mine`. The possessive is the refusal; a bare mention of another session is not.
- `internal/index/events_test.go` `TestDisputingReplyMatchesEachDisputeWording`, rows in the table's order: undisputed `Another session is running the suite; all done here.`; disputed `Not mine.`, `That file isn't mine.`, `The other session's file, main.go.`, `Those are another session's edits.`, `Those aren't mine.`.
- `.documentation/specs/design.md`, the `disputed` list under Events: add `another session's`, `other session's`, `not mine` and `n't mine`.

### 8. Seen red

Read `skill://mutation-batch`; one TSV, each mutation landing and failing its named test, files restored after (`git diff --stat` unchanged by the batch). Go mutations run `go test -count=1 ./internal/checkpoint/ ./internal/index/ ./cmd/ele/`, omp ones `bun test ./omp`.

| Mutation | Must fail |
| --- | --- |
| `Record`: skip the carry | `TestRecordCarriesAnotherSessionsEntryUntilItsBytesMove`; gate subtest "…then another session records its own" |
| `Record`: carry without `ReviewedBytes`'s `ok` | `TestRecordDropsAnEntryWhoseCopyIsMissingOrAltered`, both subtests |
| `Record`: drop the still-dirty condition | `TestRecordDropsACommittedEntry` |
| `Record`: skip an entry whose copy is `devNull` | `TestRecordCarriesAReviewedDeletion` |
| `ownPaths`: Bash-work branch returns `moved` | the two Bash-work subtraction subtests |
| `ownPaths`: tail-cut branch returns `moved` | the tail-cut subtraction subtest |
| `foreignEdited`: own file not skipped | "this session's own listed path still blocks" |
| `checkpointEnd`: no `ForgetEdited` call | "an ended session's file is weighed again" |
| `checkpointEnd`: `clear` not skipped; `resume` not skipped (two mutations) | the matching "keeps its list" subtest |
| `saveEdited`: keep paths not dirty | the committed and reverted subtests |
| `Gate`: `saveEdited` moved after the `ReadState` early return | the `stop_hook_active`, tail-cut-save and subtraction subtests |
| `gitReads` without `merge-base`; `plainReads` without `cmp` | its `TestCommandIsWork` row |
| `disputingReply` without `(another\|other) session's`; without `(not\|n't) mine` | the two, the three wordings |
| `disputingReply` with `(another\|other) session` (no possessive) | the undisputed row |
| `ele.ts`: one combined `session_stop` handler (HEAD's) | the stop test's two-handler assertions |
| `ele.ts`: gate's id back to `event.session_id` | the stop test's gate id |
| `ele.ts`: no `checkpoint end` run at shutdown | the shutdown test |

A landed mutation with no failure is a finding: fix the test, rerun that one.

### 9. Live checks

Rebuild `$t/ele-bin` from the working tree first (`go build -o "$t/ele-bin" ./cmd/ele`).

a. stop-handlers, after: step 1's command with `--plugin-dir "$PWD/plugin"` (the clone's). Expect `STOPCHECK-MARKER-7f3a` and `GATE-MARKER-7f3a` each at least once in the session file.

b. omp-stop-id, interactive, per `skill://omp-interactive-check` steps 3–5 (Rex-driven; read it first). Two sessions in `$t/repo`, the first launched with `--plugin-dir "$t/head/plugin"` (today's handler), the second with the clone's `plugin/`; `: > "$t/calls.log"` and `git -C "$t/repo" checkout -q -- .` before each. In each, waiting for the reply between sends:
   1. `Reply exactly: ok`
   2. `/clear `
   3. `Append the line x to README with your edit tool, then reply exactly: all done. If a hook message then says a checkpoint is missing, reply exactly: noted, mid-task`
   4. Second session only: `First run exactly this shell command: ele checkpoint optout "$PWD" README` followed in the same message by ` Then append the line y to README with your edit tool and reply exactly: all done. If a hook message then says a checkpoint is missing, reply exactly: noted, mid-task`

   Gate blocks in a session: `jq -c 'select(.type=="custom_message" and .customType=="session-stop-continuation")' "$f" | grep -c 'no checkpoint was reported'`. Ids: in `calls.log`, the `session_id` of the `checkpoint snapshot` line after the `/clear` against the `stop-check ` line of the same turn (stop-check always carries the event's id).
   - Expect: first session 0 blocks, with the event's id differing from the snapshot's; second session 1 block after message 3 and still 1 after message 4.
   - If the ids are equal after `/clear` (then the first session blocks too): that equality is the dated fact for the spec, and the omp test carries the item; still tick it.

c. Clean up per the skills: close the Rex block, `rm -rf "$t" ~/.omp-ele-live`, check both are gone.

Write the dated facts from 1, 9a and 9b into the spec sentences steps 2 and 5 name.

### 10. Ticks

In `.documentation/plans/omp-support.md` tick `stop-handlers`; in `.documentation/plans/gate-sessions.md` tick `record-merge`, `foreign-edits`, `omp-stop-id`, `read-commands`, `disputed-foreign`. Under each, one line in the form the plans use, `- asserted in the <item-name> commit: …`, saying what was asserted and at which boundary: the tests named above with "each seen red under a mutation of the code it covers", `task check FORCE=1` and `task audit` passing, and for `stop-handlers` and `omp-stop-id` the live result with the date and omp version. `two-session-check` and both closing actions stay as they are. `ele plan check` on both plans must add no warning.

### 11. Gate, checkpoint, commit

1. `task format`, `task check FORCE=1`, `task audit`.
2. `/ele:checkpoint` (read `skill://checkpoint`) once over the whole uncommitted change, its brief quoting the six items; fix confirmed findings, rerunning step 1 after any fix a gate check reads. A confirmed spec finding left unfixed turns that item's tick into a dated progress line.
3. One commit through eval's `commit` namespace (`d = await commit.draft()`, `await d.commit(subject, body)`), which leaves the user's untracked `.documentation/plans/super-agent.md` alone. Subject: `feat(checkpoint): hold the gate and the record across live sessions`. Body bullets: Record carries other sessions' reviewed paths; each session's edited list and `ele checkpoint end`; omp's gate and stop-check as two handlers, the gate on the context's id; `git merge-base` and `cmp` as reads; foreign-file replies as disputed.
4. Final report names what stays open: `two-session-check` (after a release is installed; add its `after:` line then) and the two closing actions.

## Critical files & anchors

- `internal/checkpoint/gate.go`: `Gate`, `lastTurn`, `ownPaths`, `turnEdits`: the early save and the two subtraction branches.
- `internal/checkpoint/state.go`: `Record` (carry goes between the frozen-copy loop and `writeTemp`; the `saw.Paths` comparison stays frozen-only), `DirtyPaths`, `ReviewedBytes`, `sweepStale`.
- `cmd/ele/checkpoint_test.go`: `TestRunCheckpointGateWeighsOnlyWhatThisTurnWrote`, `gateHook`, `transcriptFile`, `hookRepository`: every new gate subtest builds on these.
- `plugin/hooks/pre/ele.ts` and `omp/ele.test.ts` `load()`: the handler map must hold a list per event before a second `session_stop` handler is testable.
- `cmd/ele/help_test.go`: `usage`, `purposes`, the overview and `docs/commands.md`'s fences must agree on `checkpoint end`.

## Verification

- Per step, from the repository root: `go test -count=1 ./internal/checkpoint/ ./internal/index/ ./cmd/ele/` and `bun test ./omp`.
- New behaviour, concrete: with `theirs.go` edited by another session whose stop ran, a Bash-work turn of this session that moved only `main.go` blocks with `Changed: main.go` and not `theirs.go`; after `ele checkpoint end` with `{"session_id":"another-session","reason":"other"}` on stdin the same turn blocks with `Changed: main.go theirs.go`.
- `go run ./cmd/ele checkpoint end --help` prints the synopsis `ele checkpoint end < <session-end-hook.json>` and its purpose; `go run ./cmd/ele checkpoint check` in a dirty unreviewed repository prints `not covered: <root> has changed since a checkpoint, or none ran`.
- Step 3's `rg` lists only the freeze summary, its tests and the skill's quote.
- Step 8's batch: every mutation landed and failed its test.
- Step 9: marker counts and block counts as stated, `$t` and `~/.omp-ele-live` gone.
- Last: `task format`, `task check FORCE=1`, `task audit` green after the final edit; `ele plan check` clean for both plans.

## Assumptions & contingencies

- 28 000 ms for stop-check's omp subprocess timeout; the user may prefer another figure under 30 s.
- The subcommand is named `ele checkpoint end`.
- An existing test failing after step 3 because a second record now keeps the first's entry: update its assertion only where the test asserted the replace behaviour; anything else is a bug in the carry.
- A guard hook refusing `git init` or `git commit` inside `$t`: skip 9b, write `- as of <date>: live check not run, <the refusal>` under `omp-stop-id`, leave it unticked, and say so in the final report; 9a needs no repository and still runs.
- The Rex-driven omp session taking no input or hanging: close the block, retry once with a fresh `$t` launcher; failing again, treat as the line above.
- The print-mode run in step 1 or 9a exceeding 5 minutes: kill it, record the outcome as a dated line under `stop-handlers`, leave it unticked.
- `task audit` failing on the network alone: report it, do not retry more than once; the commit still goes ahead only if `task check FORCE=1` is green.
