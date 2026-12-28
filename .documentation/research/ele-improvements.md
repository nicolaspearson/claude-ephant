# What changes would most improve ele's user experience, feature set and performance (ele at commit ed49bbc, Claude Code docs as of 2026-12-27)?

Researched 2026-12-27.

**Answer:** ele is already thorough on its core. It archives transcripts, indexes them with FTS5, keeps approved notes, injects a budgeted start block and gates checkpoints. Its main weaknesses are the cost of its own complexity and its distance from newer Claude Code plugin features. I rank the changes below by my judgment, not by any source.

1. **Cut per-event process cost and shell-form hooks.** `plugin/hooks/hooks.json` runs a shell plus an `ele` process for `UserPromptSubmit` (`ele checkpoint snapshot`) and for `Stop` (gate, stop-check, run hook). Every command is shell-form (`[ -z "$ELE_RUN" ] || ELE_HARNESS=claude ele …`). Claude Code now offers exec-form hooks, `async`/`asyncRewake`, an `if` filter and `onFailure`. ele uses only `onFailure`, and only on three hooks. Candidates are `async` for hooks whose output nothing reads (the SessionEnd sync, `ele checkpoint end`), and exec form where no shell guard is needed. Measure first: the repo holds no hook latency figure. The one measured cost I found is `edit-check`, "one short process per batch" when nothing is opted in.
2. **Ship `ele` through the plugin's `bin/` directory.** `.documentation/specs/design.md` (Integration) admits that "`ele` on `PATH` must be at least as new as the plugin" and that an older binary fails opaquely: usage text, exit 2, a hook error on every reply. Claude Code puts files in a plugin's `bin/` on the Bash tool's `PATH`. Hooks resolve `${CLAUDE_PLUGIN_ROOT}`, and `${CLAUDE_PLUGIN_DATA}` survives updates. This would remove the version-skew class, but it needs per-platform binaries and a build step. A cheaper partial step is an `engines.claude-code` floor in `plugin/.claude-plugin/plugin.json`, which has none, plus a `version` pin. The README's minimum Claude Code version is currently stated only in prose.
3. **Position ele against Claude Code's built-in auto memory.** A grep of the repo's `.md` files for "auto memory" returns zero matches. Claude Code now ships CLAUDE.md, `.claude/rules/` and auto memory ("notes Claude writes itself", per repository, shared across worktrees). A user will ask why ele exists. The design's answer is strong: approved notes, cross-owner isolation, transcript archive and recall beyond `cleanupPeriodDays`. It is documented only as principles. A short "ele vs auto memory vs CLAUDE.md" page, and a decision on whether ele notes should coexist with or feed auto memory, would help adoption and sit well with the docs-for-users rule.
4. **Use skill frontmatter and hook events ele doesn't use.** Only 7 of the 21 skills carry any of `context`, `paths`, `allowed-tools`, `disable-model-invocation`, `hooks`, `effort` or `model` (grep count of `plugin/skills/*/SKILL.md`). Options:
   - `disable-model-invocation: true` on typed-only skills such as `mine`, which the design says "Only the user invokes".
   - `allowed-tools` to cut permission prompts for `ele` calls.
   - `` !`ele context` `` dynamic injection, so a skill reads its state without a model turn.
   - `PreCompact`/`PostCompact`, `TaskCompleted`, `FileChanged` and `InstructionsLoaded`. These events exist; the grep of the specs found no use of them (the design and report spec hits were different tokens), though I did not check each hit.
5. **Evaluate `monitors` for super-agent.** `experimental.monitors` in the plugin manifest starts a persistent background process (`when: "always"` or `"on-skill-invoke:<skill>"`) with output in the task panel and notifications. ele's `ele run wait`/`ele run status` coordinator could use this. The feature is marked experimental and does not start under `-p`.
6. **Weigh super-agent against native agent teams.** Claude Code has agent teams (experimental, off by default): shared task list, inter-agent mailbox, `TeammateIdle`/`TaskCreated`/`TaskCompleted` hooks, one team per session, no nesting, and in-process teammates are stopped on resume. ele's super-agent (runs, tabs, a ledger, a git gate, an auto-pilot) predates or parallels this. It has things teams lack: a persistent ledger, resume across `/clear`, per-tab guards and a commit gate. The risk is maintenance weight, so decide per feature what stays and record it in the spec. Do the same for `/ele:plan` against the built-in task list.
7. **Recall quality.** Recall is FTS5 keyword search only: every word must match, with fixed ranking by kind, then relevance, then recency. Tool output and thinking are not indexed. Cheap improvements within the "no background LLM" principle are prefix or stem matching and a recall hit-rate measurement from existing events. Embeddings would break the single-binary, no-CGO stack and are not recommended without evidence of misses. I fetched no comparable memory tool, so this is judgment only.
8. **Reduce spec and hook complexity.** The `hooks.json` description is a single ~4,000-word string, and `design.md` has paragraphs hundreds of words long. Both are maintenance risks, since the project's own rule is that stale prose reads as current. Prefer checks that run (the doc and skill lints already exist) over more prose.

**Findings:**

- Claude Code hook events now number 35. They include `PreCompact`, `PostCompact`, `PostToolBatch`, `SubagentStop`, `TaskCompleted`, `TeammateIdle`, `FileChanged`, `InstructionsLoaded`, `PreSkillShellCommand` and `PreModelSwitch`. Handler types are command, http, mcp_tool, prompt and agent, and agent hooks are experimental. Source: <https://code.claude.com/docs/en/hooks>, Hook events and Hook types (quoted by a model).
- Hook fields include `async`, `asyncRewake`, `if` (exactly one permission rule, e.g. `Bash(git *)`), `onFailure` (needs v2.1.295 or later), `once` (skill frontmatter only), exec form `args` (no shell), and `additionalContext`. Same source, Capabilities (quoted by a model). The page was truncated at 100,000 of 308,565 characters, so decision-control schemas were not read.
- Skill frontmatter includes `context: fork`, `allowed-tools`, `paths`, `hooks`, `disable-model-invocation`, `disallowed-tools`, `model`, `effort`, `agent` and `background`. Dynamic injection is `` !`<command>` `` or a ` ```! ` fenced block. Source: <https://code.claude.com/docs/en/skills> (quoted by a model).
- The plugin manifest supports `engines` (`claude-code` semver range, v2.1.323 or later), `dependencies`, `userConfig` (including `options`, `sensitive`), `monitors`, `workflows`, `outputStyles`, `lspServers` and `channels`. `bin/` is on the Bash `PATH`. `${CLAUDE_PLUGIN_DATA}` persists across updates. `userConfig` values reach hook processes as `CLAUDE_PLUGIN_OPTION_<KEY>`, not Bash-tool commands. Source: <https://code.claude.com/docs/en/plugins-reference>, Fields, Standard layout, Environment variables.
- Agent teams: experimental, `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1`, limitations as in item 6. Source: <https://code.claude.com/docs/en/agent-teams>, Limitations.
- Claude Code memory: CLAUDE.md or AGENTS.md written by the user, auto memory written by Claude, `.claude/rules/`. Source: <https://code.claude.com/docs/en/memory> (opening and comparison table, quoted by a model). The fetch result was large and I read only its preview.
- ele design facts used:
  - No background LLM and a disposable index (`/Users/nicpearson/Work/Personal/github/claude-ephant/.documentation/specs/design.md`, Principles).
  - FTS5 recall and its ranking (design.md, Recall).
  - Start block budget of 9,500 units, set by Claude Code's 10,000-character hook output limit as of 2026-12-18 (design.md, SessionStart injection).
  - The `PATH` version-skew warning (design.md, Integration).
  - The decision to keep config in `config.json` instead of `userConfig` (design.md, Configuration).
  - Hook inventory and `onFailure` use (`/Users/nicpearson/Work/Personal/github/claude-ephant/plugin/hooks/hooks.json`).
  - The manifest has no `engines` or `version` (`/Users/nicpearson/Work/Personal/github/claude-ephant/plugin/.claude-plugin/plugin.json`).
  - The measurement and sharing tooling (`/Users/nicpearson/Work/Personal/github/claude-ephant/docs/improving-ele.md`).

**Sources:**

- <https://code.claude.com/docs/en/hooks> (WebFetch, first 100,000 characters)
- <https://code.claude.com/docs/en/skills> (WebFetch, first 100,000 characters)
- <https://code.claude.com/docs/en/memory> (WebFetch, preview only read)
- <https://code.claude.com/docs/en/plugins-reference> (WebFetch, full)
- <https://code.claude.com/docs/en/agent-teams> (WebFetch, full)
- Repository files (design.md read lines 1-272 of 418, so Status and stats onward and part of the Mining section were not seen):
  - `/Users/nicpearson/Work/Personal/github/claude-ephant/.documentation/specs/design.md`
  - `/Users/nicpearson/Work/Personal/github/claude-ephant/docs/improving-ele.md`
  - `/Users/nicpearson/Work/Personal/github/claude-ephant/plugin/hooks/hooks.json`
  - `/Users/nicpearson/Work/Personal/github/claude-ephant/plugin/.claude-plugin/plugin.json`
  - Grep counts over `plugin/skills`, `.documentation/specs` and `docs`
- Not read: the super-agent spec and docs, the plans, and the Go source. Super-agent claims rest on the design.md summary only.

**Not confirmed:**

- Whether the hook `if` field applies to non-tool events such as `UserPromptSubmit` and `Stop`. It would be on <https://code.claude.com/docs/en/hooks> beyond the first 100,000 characters read, so the filtering idea in item 1 is unverified.
- Real hook latency for ele per prompt or per stop. No measurement exists in what I read, so item 1 needs benchmarking before work.
- How comparable third-party memory and planning plugins (claude-mem, for example) behave. I fetched no primary source for them, and the repo's `claude-mem` archive folder is only a legacy path. Items 3 and 7 rest on Claude Code's own docs and the repo.
- The remainder of the memory page, for example auto-memory limits or whether plugins can write to it, was in a persisted output I did not read in full. It would be at <https://code.claude.com/docs/en/memory>.
- The agent-teams comparison (item 6) is judgment. I did not read the super-agent spec, so I did not confirm which super-agent features overlap with teams.
