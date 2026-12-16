# pstack: what ele could take from it

Read as of 2026-12-16: pstack 0.15.51 (`plugin.json` `version`) at
`/Users/nicpearson/Work/External/github/plugins/pstack`, against ele at `main`
90b42ae (`ele version` prints `v1.6.1-0.20261216023553-90b42ae165ce`) with an
uncommitted super-agent change in the tree. pstack paths are relative to its
root; ele paths to this repository's root. Every "ele lacks" claim below was
grepped for across `*.md`, `*.go`, `*.ts` and `*.json` (excluding `dist/`) and
checked against `ele --help` on that date. Re-run the grep before building on
one.

## 1. What pstack is

**Model.** One router skill plus situational skills and one-rule principle
skills, sold as "write less, but higher quality code" so that parallel agents
can be trusted (`README.md`, opening section). It has no memory, no binary and
no hooks: every part is a Markdown skill, an agent file or a script a skill
calls (`.cursor-plugin/plugin.json` registers only `skills` and `agents`).
Built for Cursor; Claude Code runs it through a name-mapping file
(`docs/harness/claude-code.md`).

**Parts and how they fit.**

- **Router.** `skills/poteto-mode/SKILL.md` matches a task to one of 22
  playbooks under `skills/poteto-mode/playbooks/`, copies the playbook's steps
  into the todo list, and calls other skills as steps fire (`## Playbooks`).
  It carries the Non-negotiables trigger list (`## Non-negotiables`), an inline
  principles index (`## Principles`), an autonomy policy (`## Autonomy`:
  reversible work proceeds unasked, pause only for irreversible writes) and
  subagent rules (`## Subagents`: fresh subagent per round, explicit model per
  role, "a second opinion is the same prompt on another vendor's model").
- **Worker contract.** Every spawned agent's kickoff starts with "Read
  `<path>/worker.md`" (`skills/poteto-mode/SKILL.md`, `## Non-negotiables`);
  `skills/poteto-mode/worker.md` fixes the bar ("The bar in your kickoff is the
  whole bar"), forbids question tools, and fixes the PR shape.
- **Agents.** `agents/poteto-agent.md` (delegate that reads poteto-mode first)
  and `agents/comment-sicko.md` (read-only comment hater with a short keep
  list, `MUST KILL` flags for our-code surprises).
- **Playbooks**, each a step list ending in Opening a PR
  (`playbooks/opening-a-pr.md`): investigation, bug-fix, perf-issue,
  hillclimb, runtime- and trace-forensics, feature, refactoring, prototype,
  visual-parity, authoring-a-skill, eval, babysit, shipping, autonomous-run,
  autopilot-full, autopilot-stack, session-pickup, pause-safely,
  multi-phase-plan, worktree-cleanup (`README.md`, "the twenty-two playbooks").
- **Fan-out skills.** `skills/arena` (N candidates on one brief, a cross-vendor
  judge, pick a base, graft from losers), `skills/swarm` (N workers over slices
  or a race, `PASS`/`ISSUES`/`BLOCKED`), `skills/interrogate` (adversaries in
  worktrees; "a finding survives only when a run proves it"), and
  `skills/architect` (two shapes, pick the one with single owners).
- **Understanding skills.** `skills/how` (one read-only explainer subagent),
  `skills/why` ("answer from the record, not the code": commits and PR
  discussions), `skills/teach` (how + why, built up diagram by diagram),
  `skills/recall` (rebuild context from the user's transcripts plus the shared
  record, with an output contract of status-tagged threads verified with
  `git`/`gh`), `skills/ketchup` and `skills/ketchup-video` (catch up on this
  chat since the user's last message, every waiting call decidable from the
  reply alone).
- **Verification skills.** `skills/blast-radius` (find "the one fact it's safe
  because of" and prove it by running code, on a five-step evidence ladder,
  `### How sure are you`), `skills/benchmark-checklist` (seven questions a
  measured number must survive), `skills/tdd`, `skills/create-verification-skill`
  and `skills/maintain-verification-skill` (generate and keep honest a
  project-local `verify-<app>` skill with Launch, Doctor, Drive, Evidence,
  Cleanup and a feature map), `skills/create-formal-verification-skill`,
  `skills/maintain-formal-verification-skill` and `skills/statechart` (TLA+ or
  Lean, drawn as Mermaid).
- **Audit-trail skill.** `skills/show-me-your-work`: an append-only TSV
  decision log (`## The format`), audited against the transcript at the end of
  the run (`## Audit the log against the transcript`), then read by a
  reviewer on another vendor whose flags open the reply's "Attention" section
  (`## Cross-model review of the trail`).
- **Self-improvement skills.** `skills/reflect` (mine this transcript for
  durable lessons, route each to an edit on an existing skill),
  `skills/correct` (mine commits, reverts and reviews for repeated agent
  mistakes, fix each class at the highest level that works, keep a rule to
  enforcer table), `skills/no-prose` (replace enforceable prose with checks,
  ablate the rest blind), `skills/automate-me` (mine transcripts into a
  personal `<name>-mode` skill).
- **Prose skills.** `skills/unslop` (numbered AI-tell rules),
  `skills/technical-writing` (Diátaxis plus Google style plus STE),
  `skills/no-comments` (runs Comment Sicko), `skills/bro`,
  `skills/in-your-own-words`, `skills/sharpen`, `skills/reframe`.
- **Principles.** 24 `skills/principle-*` skills, one rule each, which
  poteto-mode indexes and must cite with "the specific choice it changed"
  (`skills/poteto-mode/SKILL.md`, `## Non-negotiables`;
  `docs/guide/08-principles.md`).
- **Config.** `skills/setup-pstack` writes a per-role model and budget rule,
  `~/.cursor/rules/pstack-models.mdc` (`### 5. Write the rule`), with a budget
  ladder that lowers every role's effort (`### 3. Budget, map, and confirm`).
- **Scripts.** `skills/poteto-mode/scripts/watch-pr/` (a TypeScript PR and
  stack watcher), `skills/poteto-mode/scripts/worktree-audit.sh` (classifies
  worktrees by merge state, uncommitted work and the newest chat that touched
  each), `skills/show-me-your-work/scripts/log.sh`.
- **Automation pack.** `automations/benny/`: two dormant Cursor automations
  that triage Slack reports and reproduce and draft-fix confirmed bugs, both
  failing closed (`automations/benny/FOR_AGENTS.md`, `### shared rules`).
- **Guide.** `docs/guide/01-setup.md` to `10-recipes-and-pitfalls.md`.

## 2. Side-by-side map

| pstack capability | ele's nearest equivalent |
| --- | --- |
| Router `skills/poteto-mode` (playbook match, todo list) | None as a router. ele skills are picked by Claude from their descriptions, several typed-only (`README.md`, closing paragraph of `## Skills at a glance`) |
| Worker contract `skills/poteto-mode/worker.md` | Agent files read a reference file named in the brief (`plugin/agents/*.md` descriptions); run tabs enforced by hooks (`plugin/hooks/hooks.json`, `ele run hook bash`/`edit`/`question`) |
| `playbooks/bug-fix.md`, `feature.md`, `refactoring.md` | `/ele:dev` (`plugin/skills/dev/SKILL.md`, `## 1. Intake` to `## 7. Wrap`) |
| `playbooks/multi-phase-plan.md`, `skills/figure-it-out` | `/ele:plan`, `/ele:spec` (`plugin/skills/plan/SKILL.md`, `plugin/skills/spec/SKILL.md`) |
| `playbooks/session-pickup.md`, `playbooks/pause-safely.md` | `/ele:handoff`, plan pickup (`plugin/skills/handoff/SKILL.md`, `plugin/skills/plan/SKILL.md` `## Pickup`), dev's `## Stopping mid-task` |
| `playbooks/autopilot-full.md`, `autopilot-stack.md`, `skills/swarm` | `/ele:super-agent` and `ele run *` (`plugin/skills/super-agent/SKILL.md`; `ele run --help` group) |
| `playbooks/babysit.md`, `shipping.md`, `scripts/watch-pr` | None; user policy forbids git writes outside `ele run commit` |
| `playbooks/opening-a-pr.md` | `/ele:pr` (`plugin/skills/pr/SKILL.md`), which drafts only |
| `playbooks/eval.md` | `task eval` and `plugin/evals/` (`CONTRIBUTING.md`, `## Evals`); no control arm |
| `playbooks/hillclimb.md`, `perf-issue.md`, `skills/benchmark-checklist` | None (grep `hillclimb`, `benchmark`, `noise floor`: no skill hit) |
| `playbooks/worktree-cleanup.md`, `scripts/worktree-audit.sh` | None; ele files worktree sessions under the main repository (`docs/owners.md`, "In a linked worktree") |
| `skills/arena`, `skills/architect` | `/ele:dev` `## 4. Design`: two `ele:architect` agents under different constraints |
| `skills/interrogate` | `/ele:checkpoint` reviewers plus `## 5. Verify`, where the parent traces or reproduces a bugs finding before fixing; reviewers run nothing (`## 3. Brief`, "Report only") |
| `skills/blast-radius` | `/ele:pr`'s Merge Danger "Blast Radius" field (`plugin/skills/pr/SKILL.md`); no evidence ladder |
| `skills/how` | `ele:explorer` (`plugin/agents/explorer.md`, `plugin/reference/explorer.md`) |
| `skills/why` | `/ele:recall` over sessions (`plugin/skills/recall/SKILL.md`); nothing maps a line or commit to the session that wrote it |
| `skills/recall` | `/ele:recall` (search and `ele show`), the start block, `ele context`; no status-tagged brief |
| `skills/ketchup` | Planned: rex-mode's `rex-catchup` item, `/ele:catchup` (`.documentation/plans/rex-mode.md`); `ele run digest` for runs; wrap's "Yours before /clear" line (`plugin/skills/wrap/SKILL.md`, `## 5. Report`) |
| `skills/show-me-your-work` | The archived transcript itself, `ele run report --decision`, plan `## Decisions`, dev's mini plan |
| `skills/reflect` | `/ele:recipe` (new skills only; Find excludes what "is not already a skill", `## 1. Find`), `/ele:wrap` |
| `skills/correct`, `skills/automate-me` | None. `/ele:mine` judges only `checkpoint-runs` and `review-cycles` (`ele mine --help`); `/ele:flag` marks moments; the repo-only `/self-audit` audits ele itself (`CONTRIBUTING.md`, `## Self-audit`) |
| `skills/no-prose` | `task lint-docs` and the skill lint (`CLAUDE.md`, `## Docs`); no ablation |
| `skills/create-verification-skill`, `maintain-verification-skill` | `/ele:recipe` and `/ele:recipe audit`, static only (`plugin/skills/recipe/references/AUDIT.md`, "Nothing is run but `command -v`, a help, a version command or `man`") |
| `skills/tdd` | `/ele:checkpoint` `## 5. Verify`: "Every new or changed test goes red once, in this run" |
| `skills/no-comments`, `agents/comment-sicko.md` | `ele checkpoint density` and `plugin/skills/checkpoint/reviewers/conventions-prose.md` |
| `skills/unslop`, `skills/technical-writing` | `plugin/reference/report-voice.md`, `review-voice.md` |
| `skills/setup-pstack` | `model_*` options (`README.md`, `## Options`); effort fixed per agent file (`docs/data-and-privacy.md`, "An option changes a subagent's model, not its effort") |
| `skills/poteto-help` | `docs/commands.md` `## Skills and slash commands`; no help skill (grep `/ele:help`: none) |
| Principles skills | The user's global CLAUDE.md and the repository's CLAUDE.md, read by every reviewer (`plugin/skills/checkpoint/SKILL.md`, `## 2. Gather`) |
| `skills/statechart`, formal verification | None (grep `TLA+`, `formal verification`: none in ele) |
| `automations/benny` | `/ele:ticket-audit`, `/ele:ticket-claims` for tracker hygiene; no Slack or automation layer |
| `references/bugbot-triage.md` learned patterns | checkpoint's "Settled — do not re-raise" covers this session's and notes' rulings only (`## 2. Gather`, `## 3. Brief`) |

## 3. Ideas

Ranked by value against cost. The first five are the ones to take.

### 3.1 `/ele:correct`: mine the archive for corrections the user keeps repeating

- **What.** A typed skill that finds classes of correction the user has made
  twice or more across sessions ("I said…", "no, …", a reverted edit, a
  `flag bad`), and proposes a fix for each at the highest level that holds:
  architecture, then a type, then a lint or CI check whose error names the
  fix, then a test, and only last a line in CLAUDE.md. It keeps a table of
  each CLAUDE.md rule and what enforces it, so a rule with no enforcer that is
  corrected again shows as a repeat.
- **From.** `skills/correct/SKILL.md` (`## Fix each class at the highest level
  that works`, `## Keep the rule table`); mining shape from
  `skills/automate-me/SKILL.md` (`### 1. Mine their history`: slices,
  "Patterns seen in 2+ slices are high-confidence").
- **Gap.** pstack mines one workspace's chats; ele holds every session of
  every profile and owner, indexed. Yet `ele mine` takes only
  `checkpoint-runs|review-cycles` (`ele mine --help`), and `/self-audit`
  audits ele's own hooks, not the user's repeated corrections
  (`CONTRIBUTING.md`, `## Self-audit`). Grep `correction` finds only
  report-voice and ticket-audit wording.
- **Form.** Skill plus an ele evolution: a third mining analysis,
  `ele mine corrections`, reusing the digest, classifier-hash and cache
  machinery (`docs/improving-ele.md`, `## Mining`), so judgments survive a
  reindex and a later prompt judges beside the old one.
- **Size.** L: one Go unit type and its digest, a classifier prompt, a skill,
  evals.
- **Risk.** Model calls on the user's account, so typed-only, like `/ele:mine`.
  Owner scoping: corrections never cross owners (`.documentation/specs/design.md`,
  `## Principles`, "Nothing crosses owners unless asked"). Enforcers land in
  the repository in its own language (user's global CLAUDE.md, "Tooling
  placement"); each proposal goes out as a plan candidate through
  `/ele:remember`, not edited in unasked. The rule table must not cite ele
  data in a plan (`CLAUDE.md`, `## Plans`).

### 3.2 Amend a recipe the session ran and had to correct

- **What.** When a session invoked one of the user's own skills and then
  deviated from it, a step failing, a flag gone, a command reworded, `/ele:wrap`
  proposes the edit to that skill, as a diff, beside its new-recipe offer.
- **From.** `skills/reflect/SKILL.md`: "route each to an edit on an existing
  skill", keeping a finding only if it "will still hold in six months", with
  Accepted, Rejected and Backlog shown before any edit.
- **Gap.** `/ele:recipe` Find skips a procedure that "is not already a skill"
  (`plugin/skills/recipe/SKILL.md`, `## 1. Find`); `/ele:wrap` offers only a
  new recipe (`plugin/skills/wrap/SKILL.md`, `## 2. Collect proposals`,
  Recipe); `/ele:recipe audit` catches a missing command or flag but not a
  wrong step or order, and runs nothing (`references/AUDIT.md`). Grep `amend`,
  `existing skill`: none.
- **Form.** Skill evolution: a recipe `amend` mode, fed by
  `ele events --kind skill --session <id>` to list the user skills the session
  ran; wrap gains an Amend proposal kind.
- **Size.** S to M.
- **Risk.** Plugin skills are out of scope, as in audit ("Plugin skills are
  left out"). A one-off workaround must not become a rule: require that the
  session's version was seen to work, as Find already requires. Always asked,
  like a recipe (`## 3. Ask`).

### 3.3 Vet every measured number before a reviewer passes it

- **What.** A short rule set, from benchmark-checklist's seven questions,
  that checkpoint's spec reviewer applies to the brief's Observed field, and
  that `/ele:pr`'s and `/ele:write-report`'s reviewers apply to any number in
  a draft: name the limiter, both sides tuned alike, no physical limit broken,
  errors counted, repeated and alternated with median and range, end-to-end
  share, the work actually ran. A number failing one is reported
  "inconclusive", never as a result.
- **From.** `skills/benchmark-checklist/SKILL.md` (`## The questions`,
  `## Report`); `skills/principle-explain-the-number/SKILL.md`.
- **Gap.** Grep `benchmark`, `median of`, `noise floor`: the only hits are
  `ele checkpoint density`'s peer median and one timing in a plan. The report
  reviewer checks claims against evidence (`plugin/agents/report-reviewer.md`
  description) but has no rule for what makes a measurement evidence.
- **Form.** A shared reference file under `plugin/reference/`, cited from
  `plugin/skills/checkpoint/reviewers/spec.md`, `plugin/skills/pr/reviewers/pr.md`
  and `plugin/skills/write-report/reviewers/report.md`.
- **Size.** S.
- **Risk.** Small. Must not turn a one-off timing the user asked for into a
  demand for five runs: keep benchmark-checklist's ballpark exception ("one run
  is enough. Still check questions 4 and 7").

### 3.4 `ele why <path>[:<line>]`: the session behind a line

- **What.** `git blame` the line, take the commit's time and repository, and
  list the indexed sessions that edited that path (Edit, Write or a Bash write)
  in the window before the commit, with the prompt that asked for it and an
  `ele show --around` pointer. The skill side answers "why is this like this?"
  from the conversation that decided it, beside the commit message.
- **From.** `skills/why/SKILL.md`: "Answer from the record, not the code …
  mark your own inferences as inferences, and say what the record does not
  answer."
- **Gap.** `ele recall --kind tool <file>` matches any mention, reads
  included (tried 2026-12-16 with `runspawn.go`: every hit was a `sed -n` or
  `grep`). Grep `blame` in cmd, internal, plugin and docs: only the run guard's
  read list and explorer's allowed commands.
- **Form.** ele command, plus a section in `/ele:recall`.
- **Size.** M.
- **Risk.** A squash or rebase moves commit times away from session times:
  match on path and window, and say when nothing matched. Sessions of another
  owner stay hidden unless asked.

### 3.5 A proof lane for checkpoint findings, and the evidence behind each verdict

- **What.** Two parts. (a) In full mode, each bugs finding §5 cannot settle by
  reading goes to one subagent in a worktree that writes a failing test or a
  repro script against the frozen change, so `open` becomes `fixed` or
  `refuted` on a run. (b) The log records how far each verdict got on
  blast-radius's ladder: read the line, walked the failure, ran it.
- **From.** `skills/interrogate/SKILL.md` ("Prove each finding with a run …
  Leave out anything you did not run"); `skills/blast-radius/SKILL.md`
  (`### How sure are you`, steps 1 to 5).
- **Gap.** Reviewers "run no gate, test suite or build"
  (`plugin/skills/checkpoint/SKILL.md`, `## 3. Brief`); the parent traces "or
  reproduce[s]" (`## 5. Verify`) with no record of which. The log's `verdict`
  field holds `deliberate`, `fixed`, `open`, `refuted` and nothing on evidence
  (`plugin/skills/checkpoint/references/LOG.md`).
- **Form.** Skill evolution of `/ele:checkpoint` plus one log field, read by
  `ele checkpoint stats`.
- **Size.** M for (b) alone, L with (a).
- **Risk.** Cost and time on every full checkpoint: trigger (a) only for
  `open` bugs findings. Review must stay as is: running another author's tree
  is ruled out (`.documentation/specs/review.md`, "Not doing: running the
  tree's code to reproduce a finding"). Worktree isolation is needed because
  reviewers share the tree and its gate log.

### 3.6 Fold ketchup's rules into the planned `/ele:catchup`

- **What.** Give `rex-catchup` ketchup's contract: read-only; open with what
  waits on the user; each waiting call has a pick, its evidence and its risk,
  decidable from the reply alone; never a count in place of the list; numbers
  checked against their source.
- **From.** `skills/ketchup/SKILL.md` (`## Gather what changed`, `## Write the
  reply`).
- **Overlap.** `.documentation/plans/rex-mode.md`, item `rex-catchup` ("says
  in at most 5 lines what happened … what waits on the user"). Its 5-line cap
  conflicts with ketchup's "Never cut items or shrink them to stay under a word
  count"; the cap could apply to the story and not to the waiting calls.
- **Form.** An inbox line on rex-mode, not a new skill.
- **Size.** S.

### 3.7 Carry recurring refuted findings into the brief, with a confidence level

- **What.** Findings the user's checkpoints refuted repeatedly in one
  repository, same reviewer and same shape, become a per-repository pattern
  marked candidate, recurring or strong; strong ones join the brief's
  "Settled — do not re-raise" with their reason, and security, data and
  migration findings never do.
- **From.** `skills/poteto-mode/references/bugbot-triage.md` (`## Learned
  pattern format`, `## Ask by default`).
- **Gap.** Settled holds this session's rulings and the project's notes
  (`plugin/skills/checkpoint/SKILL.md`, `## 2. Gather`); `/self-audit` reports a
  reviewer refuted a third of the time but changes no brief (`CONTRIBUTING.md`,
  `## Self-audit`).
- **Form.** ele evolution: a read over the checkpoint log, surfaced by
  `ele checkpoint stats` and gathered in §2.
- **Size.** M.
- **Risk.** Suppressing a real finding. Keep pstack's "When in doubt, ask"
  categories out entirely.

### 3.8 A topic brief from recall, with thread states checked live

- **What.** `/ele:recall` gains a brief mode for "where did I leave off on X":
  a capsule of at most five bullets, one line per thread tagged
  `[merged #N]`, `[open PR #N]`, `[in flight <branch>]`, `[reverted #N]` or
  `[planned]`, each tag read from `git` or `gh`/`glab` at the time of the brief,
  then problems and one next move.
- **From.** `skills/recall/SKILL.md` (`## Output contract`, step 5 "Verify
  against live state").
- **Gap.** `/ele:recall` returns cited hits and expands them
  (`plugin/skills/recall/SKILL.md`, `## Search`, `## Expand`); the start block
  shows notes and handoffs. Nothing joins hits into thread states.
- **Form.** Skill evolution.
- **Size.** S to M.
- **Risk.** A status tag is a claim about code that goes stale; the brief is
  dated and never saved as a note (`.documentation/specs/design.md`,
  `## Principles`, "never a description of the code").

### 3.9 Eval a skill change against its control

- **What.** `task eval` runs a case on the clone's plugin and on the installed
  or `HEAD` plugin, same case, same `k`, and reports both, so a skill edit
  shows as a change in pass rate rather than a pass. Optionally a
  leave-one-out run on a long skill section to see whether it earns its bytes.
- **From.** `skills/poteto-mode/playbooks/eval.md` (step 1 "Pair the variant
  against an unmodified control arm", ablation, `k >= 2`);
  `skills/no-prose/SKILL.md` (`## 3. Run a blinded ablation eval`).
- **Gap.** `CONTRIBUTING.md` `## Evals` runs one plugin per invocation; grep
  `ablation`, `negative control`, `pass^k`: none. The user-level
  `eval-case-tally` skill tallies runs of one variant.
- **Form.** Task target and a CONTRIBUTING section.
- **Size.** M.
- **Risk.** Doubles model calls; `task eval` runs only when the user asks
  (`CLAUDE.md`, `## Evals`).

### 3.10 A verification shape for recipes that drive an app

- **What.** When `/ele:recipe` drafts a procedure that drives an app or
  browser, its draft carries Doctor (is this instance worth driving), Evidence
  (where proof goes, which must survive cleanup) and Cleanup (kill only what
  the run started) sections.
- **From.** `skills/create-verification-skill/SKILL.md` (`## 2. Generate the
  skill`, `## 4. Prove the generated skill before handing it over`).
- **Gap.** Recipe Draft's template is front matter, purpose, numbered steps
  and a done line (`plugin/skills/recipe/SKILL.md`, `## 2. Draft`). Grep
  `feature map`, `verification skill`: none. The user's own skill list holds
  many such recipes (Chrome checks at 412 and 1440, local-stack checks).
- **Form.** Skill evolution.
- **Size.** S.
- **Risk.** A procedure teammates or CI must run belongs in the repository,
  which Find already says.

### 3.11 A hillclimb skill

- **What.** One metric, a frozen harness vetted by 3.3's rules, one hypothesis
  per iteration, keep or revert, a row per attempt, stop on a predicate that
  pairs a target with a floor on attempts.
- **From.** `skills/poteto-mode/playbooks/hillclimb.md`.
- **Gap.** Grep `hillclimb`: none.
- **Form.** Skill; rows in the scratchpad, kept changes left uncommitted.
- **Size.** M.
- **Risk.** pstack commits each accepted win; under the user's git policy the
  working tree holds them and the commits are printed. Rare need: the user's
  timing work runs through repository recipes.

### 3.12 Per-agent effort options

- **What.** `effort_<agent>` beside each `model_<agent>`, or one budget that
  lowers every agent a step.
- **From.** `skills/setup-pstack/SKILL.md` (`### 3. Budget, map, and confirm`).
- **Gap.** "An option changes a subagent's model, not its effort"
  (`docs/data-and-privacy.md`).
- **Form.** ele evolution of the `subagent-model` hook.
- **Size.** S.
- **Risk.** Reverses a stated decision; `CLAUDE_CODE_EFFORT_LEVEL` already
  overrides every level. Low value.

### 3.13 `ele worktrees`

- **What.** List each linked worktree of the current repository with its merge
  state, uncommitted count and the newest indexed session whose `cwd` was
  inside it.
- **From.** `skills/poteto-mode/scripts/worktree-audit.sh` (header comment:
  "the most recent chat that operated in it");
  `skills/poteto-mode/playbooks/worktree-cleanup.md`.
- **Gap.** ele resolves a worktree to its main repository for the project name
  (`.documentation/specs/design.md`, `## Transcripts`), and no command lists
  worktrees.
- **Form.** ele command, read-only; deletion stays the user's.
- **Size.** S to M.
- **Risk.** Off ele's core. Only worth it if the user runs many worktrees.

## 4. Not worth taking

- **The router and its playbooks** (`skills/poteto-mode`). ele's skills are
  chosen by description and several are typed-only by design (`README.md`);
  a router skill duplicates Claude Code's own routing and adds a layer every
  prompt pays for.
- **The autonomy policy and worker rule "Never call a tool that shows a person
  a question"** (`skills/poteto-mode/SKILL.md` `## Autonomy`;
  `skills/principle-never-block-on-the-human`). It conflicts with the user's
  git, tracker and cluster rules (global CLAUDE.md, "Git", "Issue trackers",
  "Cluster access"). Run tabs already route questions to the coordinator
  (`ele run hook question`).
- **Babysit, Shipping, Autopilot-full merging, `watch-pr`**
  (`playbooks/babysit.md`, `shipping.md`, `autopilot-full.md`). Each rebases,
  pushes, replies on threads or merges; the user forbids git writes outside
  `ele run commit` and every tracker write needs approval. Claude Code ships
  `/steward` and `/ship` for PR watching.
- **Pause safely's `wip:` commit** (`playbooks/pause-safely.md`, step 3). A git
  write; `/ele:handoff` and plan pickup already carry the place without one.
- **Session pickup** (`playbooks/session-pickup.md`). ele does it better: a
  handoff opens the next session, and ele reads any transcript by id.
- **show-me-your-work's TSV** (`skills/show-me-your-work`). ele already keeps
  the whole transcript, `ele run` keeps a ledger, plans keep Decisions; a
  hand-written log beside them is a second record to drift. Its transcript
  audit is what ele's report and PR reviewers already do against session
  evidence.
- **Arena's cross-vendor judge** (`skills/arena`, `## Phase C`). Claude Code's
  `Agent` tool takes only Claude models, so the judge is the same vendor; the
  adapter itself drops Gemini seats (`docs/harness/claude-code.md`, Models).
  `/ele:dev` already weighs two architects.
- **Swarm** (`skills/swarm`). `/ele:super-agent` covers the cross-repository
  case; within a session the Agent tool fans out without a skill.
- **Comment Sicko and `/no-comments`**. Checkpoint's conventions-prose reviewer
  and `ele checkpoint density` hold the user's own comment rules, which differ
  from Comment Sicko's keep list (the user keeps a comment for "a bug being
  prevented").
- **unslop, technical-writing, bro, in-your-own-words, sharpen, reframe**.
  ele's voices (`plugin/reference/report-voice.md`) cover prose; the rest are
  one-paragraph prompts the user can type, and dev's Intake already restates
  the task.
- **Principle skills**. The user's global CLAUDE.md is their principles file,
  and every reviewer reads it. A second rule set would compete with it.
- **tdd**. Checkpoint's "Every new or changed test goes red once, in this run"
  is stricter.
- **Formal verification and statechart**. Off ele's purpose. If wanted, a
  separate tool or user skill, not ele.
- **Benny** (`automations/benny`). Cursor Automations and Slack only, and it
  creates tracker tickets unattended, which the user's tracker rule forbids.
- **ketchup-video, make-bot-ui, typescript-best-practices, visual-parity,
  setup-pstack's model detection**. Cursor-only, language-specific, or already
  covered by `model_*` options.
- **poteto-help**. `docs/commands.md` and the README tables serve; a help
  skill would add a description to every session's skill list for a rare ask.

## 5. Open questions

1. 3.1: should `ele mine corrections` judge across all of an owner's projects
   at once, or one project per run? Cross-project finds the user's habits;
   per-project finds a repository's traps.
2. 3.1: where does the rule-to-enforcer table live: in each repository's
   CLAUDE.md as pstack does, in ele's data directory, or only in the skill's
   report?
3. 3.2: should a recipe amendment also be offered outside `/ele:wrap`, from the
   Stop hook's notes ask?
4. 3.5: is the extra subagent per `open` bugs finding worth it? The checkpoint
   log can say how many `open` bugs findings a month there are before building.
5. 3.6: should `/ele:catchup`'s 5-line cap apply to the waiting calls, or only
   to what happened?
6. 3.4: should `ele why` count a session whose `cwd` was a worktree of the
   repository, given that ele files those under the main repository's name?

## 6. Secondary source: Flavio Copes's write-up

[pstack](https://flaviocopes.com/pstack/), a blog post by Flavio Copes, read
2026-12-16. It is a user's account of pstack, not the pstack repository, so it
is evidence of how pstack is used and not of what pstack does.

- It gives no measured savings in time, tokens or quality, and claims nothing
  about determinism. Its one figure is relayed from the pstack author: 9,000
  skill runs in one week.
- It says token use "goes faster than in a normal chat", recommends small
  budgets and shorter panels, and recommends skipping the workflow for small
  edits. `determinism.md` §5 tested the small-edit advice against ele's
  checkpoint log and did not support it.
- It names three practices bearing on determinism: the router copies a
  playbook "verbatim" into the task list; proof is matched to the change (run
  the command, drive the UI, replay migrations), never "it compiles"; and
  project-specific verification skills are generated under `.claude/skills/`.
