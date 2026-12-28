# Extension points of Claude Code, omp, Codex CLI, Gemini CLI and OpenCode, shared standards, and GPT vs Claude on long procedural instructions

Researched 2026-12-27.

**Answer:** All five tools have project instruction files, skills, subagents, plugin or extension packaging, local session storage and some form of lifecycle hook. They differ in how much of this they share.

- **Shared standards:**
  - Agent Skills (`SKILL.md`) is the one real shared standard. Claude Code, Codex, Gemini CLI and OpenCode say they follow it, and omp reads the same folders.
  - `AGENTS.md` is the shared instruction-file standard. It is now stewarded under the Linux Foundation. Codex, OpenCode and omp read it natively. Claude Code reads it only when there is no `CLAUDE.md`. Gemini CLI reads it only after a `context.fileName` setting.
- **Not shared:**
  - Hook contracts. Claude Code, Codex and Gemini CLI use similar stdin JSON, exit code 0 or 2 and JSON-on-stdout hooks, but with different event names. omp and OpenCode use in-process TypeScript instead.
  - Subagent file format. Claude Code, Gemini CLI, OpenCode and omp use Markdown with frontmatter. Codex uses TOML.
  - Session storage. Claude Code and omp use JSONL, OpenCode uses a database, and Gemini CLI and Codex are only partly confirmed (see Not confirmed).
  - Plugin manifests, except that omp deliberately reads Claude Code's marketplace format.
- **Prompting guides:** Anthropic's current guides say recent Claude models follow instructions precisely and literally. OpenAI's GPT-4.1, GPT-5 and GPT-5.1 guides say GPT models follow instructions closely, and contradictions in a prompt hurt them. I found no first-party statement comparing the two families on long procedural instructions. Neither vendor's guide says "model X follows long procedures better than model Y", so any such conclusion is an inference.

## Findings

### Claude Code

- **Hooks:**
  - The page lists 35 events, including `SessionStart`, `UserPromptSubmit`, `PreToolUse`, `PermissionRequest`, `PostToolUse`, `SubagentStart`, `SubagentStop`, `Stop`, `PreCompact`, `InstructionsLoaded` and `SessionEnd`.
  - Command hooks get JSON on stdin with `session_id`, `transcript_path`, `cwd`, `permission_mode` and `hook_event_name`.
  - Exit 0 means success and any JSON on stdout is applied. Exit 2 blocks on events that can block. Any other code is a non-blocking error.
  - JSON output fields are `continue`, `stopReason`, `suppressOutput`, `systemMessage`, a top-level `decision` and `reason`, and a nested `hookSpecificOutput` that needs `hookEventName`.
  - There are five hook types: `command`, `http`, `mcp_tool`, `prompt` and `agent` (agent hooks are marked experimental). (<https://code.claude.com/docs/en/hooks>, "Hook events", "Output contract", "Hook types", quoted by a model; only the first 100,000 characters of a 308,565-character page were read)
- **Skills and commands:**
  - Skills live at `~/.claude/skills/<name>/SKILL.md`, `.claude/skills/<name>/SKILL.md`, in nested directories, in managed settings, or in a plugin. They have optional frontmatter such as `disable-model-invocation` and `model`.
  - "Claude Code skills follow the Agent Skills open standard ... Claude Code extends the standard with additional features."
  - "Custom commands have been merged into skills." `.claude/commands/` files still work.
  - A field outside the standard makes a claude.ai upload or Skills API package fail with a hard error. (<https://code.claude.com/docs/en/skills>, "Skill locations", "Frontmatter fields", "Relation to the Agent Skills standard", quoted by a model)
- **Subagents:**
  - They are Markdown files with YAML frontmatter, in `.claude/agents/`, `~/.claude/agents/`, a plugin's `agents/`, or passed with `--agents`.
  - The `model` field accepts `sonnet`, `opus`, `haiku`, `fable`, a full model ID or `inherit`.
  - Model resolution, first match wins: the per-invocation `model` parameter, the definition's `model`, `CLAUDE_CODE_SUBAGENT_MODEL`, then the parent's model. `CLAUDE_CODE_SUBAGENT_MODEL_FORCE=1` overrides all of these. (<https://code.claude.com/docs/en/sub-agents>, "File locations", "Frontmatter fields", "How the model is chosen"; that page's summary was model-paraphrased, not quoted, and only 100,000 of 113,893 characters were read)
- **Ask tool:**
  - `AskUserQuestion` takes a `questions` array of 1-4 questions.
  - Each question has `question`, `header` (max 12 characters), `options` (2-4, each with `label` and `description`) and `multiSelect`.
  - The caller answers with an `answers` map, keyed by question text, plus an optional freeform `response`.
  - It is not available in subagents started through the Agent tool. (<https://code.claude.com/docs/en/agent-sdk/user-input>, "Question format", "Response format", "Limitations")
- **Plugins:**
  - The manifest is `.claude-plugin/plugin.json` and is optional. Only `name` is required.
  - The standard layout is `skills/`, `commands/`, `agents/`, `hooks/hooks.json`, `.mcp.json`, `.lsp.json`, `output-styles/`, `workflows/`, `themes/`, `monitors/` and `bin/`.
  - A `CLAUDE.md` at the plugin root is not loaded as context.
  - Plugin components are namespaced as `plugin:component`. (<https://code.claude.com/docs/en/plugins-reference>, "Fields", "Standard layout")
- **Transcripts:**
  - They are stored at `~/.claude/projects/<encoded-cwd>/<session-id>.jsonl`.
  - `CLAUDE_CONFIG_DIR` relocates them.
  - The hook payload's `transcript_path` points at the file. (<https://code.claude.com/docs/en/agent-sdk/sessions>, "Resume by ID" tip)
- **Instruction files:**
  - `CLAUDE.md` loads from managed, user, project and local scopes (`./CLAUDE.md`, `./.claude/CLAUDE.md`, `./CLAUDE.local.md`, `~/.claude/CLAUDE.md`).
  - `AGENTS.md` is read only when no `CLAUDE.md` or `CLAUDE.local.md` exists in the working directory or above. If both exist, only `CLAUDE.md` is read, so a `CLAUDE.md` must import `AGENTS.md` to get both.
  - This needs Claude Code v2.1.277 or later.
  - `AGENTS.local.md`, `AGENTS.override.md` and `.agents/` content are not read. (<https://code.claude.com/docs/en/memory>, "AGENTS.md", read from a saved copy of the page)

### omp (oh-my-pi, can1357/oh-my-pi)

I took omp to mean oh-my-pi, a fork of Pi. The brief did not say which project it meant.

- **Hooks and extensions:**
  - The legacy "hooks" subsystem is a factory function that registers handlers with `pi.on(...)`. Its events include `session_start`, `tool_call`, `tool_result`, `context`, `before_agent_start` and `session_shutdown`.
  - `tool_call` can return `{block, reason, input, additionalContext}`.
  - The docs say to prefer Extensions for new integrations.
  - An extension is a TypeScript or JavaScript module with a default factory. It registers tools, commands, shortcuts and flags.
  - Extension events cover the session lifecycle, `input`, `before_agent_start`, `before_provider_request`, turns, tools and compaction.
  - This is in-process TypeScript, not stdin/stdout JSON. (<https://raw.githubusercontent.com/can1357/oh-my-pi/main/docs/hooks.md> and `extensions.md`, quoted by a model; the `extensions.md` read stopped at 100,000 of 148,390 characters)
- **Skills:**
  - Discovery is `<skills-root>/<name>/SKILL.md`, one level deep.
  - The README says project skills are found under `.claude`, `.codex`, `.opencode` and `.agents`.
  - The `agent-plugins` provider validates `name` and `description` against the Agent Skills specification. The other providers are looser.
  - omp-specific frontmatter includes `globs`, `alwaysApply` and `hide`. (<https://raw.githubusercontent.com/can1357/oh-my-pi/main/docs/skills.md>; <https://github.com/can1357/oh-my-pi>)
- **Subagents:**
  - They are Markdown files in `~/.omp/agent/agents/` and `.omp/agents/`.
  - `.claude/agents` and `.codex/agents` are deliberately skipped.
  - Required fields are `name`, `description` and the body. `model` accepts a selector, a comma-separated list or an array, and role aliases such as `@review` that resolve through `modelRoles`.
  - Precedence is `task.agentModelOverrides[name]`, then the agent's `model`, then the parent's model. (<https://raw.githubusercontent.com/can1357/oh-my-pi/main/docs/task-agent-discovery.md>)
- **Ask tool:**
  - The README lists `ask`, "HTML form follow-ups (radios, checkboxes, selects, text) for interactive runs". (<https://github.com/can1357/oh-my-pi>)
- **Plugins:**
  - The marketplace is "compatible with the Claude Code plugin registry format". It reads `.omp-plugin/marketplace.json`, falling back to `.claude-plugin/marketplace.json`.
  - Plugin IDs use `name@marketplace`. (<https://raw.githubusercontent.com/can1357/oh-my-pi/main/docs/marketplace.md>)
- **Transcripts:**
  - They are JSONL at `~/.omp/agent/sessions/<encoded-cwd>/<timestamp>_<sessionId>.jsonl`.
  - The file starts with a 256-byte title slot, then a `type: "session"` header.
  - Entries form an append-only tree with `parentId` and a mutable leaf pointer. (<https://raw.githubusercontent.com/can1357/oh-my-pi/main/docs/session.md>)
- **Instruction files:**
  - It reads `~/.omp/agent/AGENTS.md`, `.omp/AGENTS.md`, `.claude/CLAUDE.md`, standalone `AGENTS.md` and `CLAUDE.md` walking up to the repo root, and `.agents/AGENTS.md`.
  - Priority is native, then claude, agents, agents-md, claude-md, with one file kept per directory depth.
  - It does not read `~/.claude/CLAUDE.md`. (<https://raw.githubusercontent.com/can1357/oh-my-pi/main/docs/context-files.md>)

### OpenAI Codex CLI

The OpenAI docs URLs under `developers.openai.com/codex/...` returned 308 redirects to `learn.chatgpt.com`. The redirect target was server-supplied and I did not independently verify the domain. The facts below come from `learn.chatgpt.com`, quoted by a model.

- **Hooks:**
  - Events are `PreToolUse`, `PermissionRequest`, `PostToolUse`, `PreCompact`, `PostCompact`, `UserPromptSubmit`, `SubagentStop`, `Stop`, `PreModelRequest`, `PostModelRequest`, `Interrupt`, `SessionStart`, `SubagentStart` and `SessionEnd`.
  - Config is `hooks.json` (system `/etc/codex/hooks.json`, user `$CODEX_HOME/hooks.json`, trusted project `.codex/hooks.json`) or an inline `[hooks]` table in `config.toml`.
  - Each hook gets one JSON object on stdin with `session_id`, `transcript_path`, `cwd`, `hook_event_name` and `model`.
  - Exit 0 is success and exit 2 blocks, with the reason on stderr.
  - Common JSON fields are `continue`, `stopReason`, `systemMessage` and `suppressOutput`. A `PreToolUse` deny returns `hookSpecificOutput.permissionDecision = "deny"`. `Stop` and `SubagentStop` need JSON on stdout.
  - Non-managed hooks must be reviewed and trusted before they run. (<https://learn.chatgpt.com/docs/hooks>)
- **Skills:**
  - `SKILL.md` needs `name` and `description`. Optional directories are `scripts/`, `references/`, `assets/` and `agents/openai.yaml`.
  - Locations are `.agents/skills` (repo), `$HOME/.agents/skills`, `/etc/codex/skills` and system-bundled.
  - Skills "build on the open agent skills standard". (<https://learn.chatgpt.com/docs/build-skills>)
- **Subagents:**
  - They are TOML files in `~/.codex/agents/` or `.codex/agents/`, one agent per file. Required fields are `name`, `description` and `developer_instructions`.
  - `model`, `model_reasoning_effort`, `model_reasoning_summary` and `model_verbosity` can be set per agent.
  - A value in the agent file beats a spawn value, which beats the `[agents]` defaults, which beats the parent's value. (<https://learn.chatgpt.com/docs/agent-configuration/subagents>)
- **Plugins:**
  - A plugin can bundle skills, MCP servers, browser extensions and hooks. It is distributed through a marketplace.
  - The page only points to a developer guide for the manifest, so the manifest format is not confirmed. (<https://learn.chatgpt.com/docs/plugins>)
- **Instruction files:**
  - It reads `AGENTS.override.md`, then `AGENTS.md`, with at most one file per directory, concatenated from the root down.
  - `project_doc_fallback_filenames` adds other names. The default order is `AGENTS.override.md`, `AGENTS.md`, `TEAM_GUIDE.md`, `.agents.md`. (<https://learn.chatgpt.com/docs/agent-configuration/agents-md>)

### Gemini CLI

The Gemini CLI docs pages state "Gemini CLI was replaced by Antigravity CLI on June 18th, 2026" (the extensions page and the custom-commands page both say so). I did not check what Antigravity CLI supports, so everything below describes Gemini CLI only.

- **Hooks:**
  - There are 11 events: `SessionStart`, `SessionEnd`, `BeforeAgent`, `AfterAgent`, `BeforeModel`, `AfterModel`, `BeforeToolSelection`, `BeforeTool`, `AfterTool`, `PreCompress` and `Notification`.
  - Hooks use stdin JSON in and stdout JSON out. The script "must not print any plain text to stdout" other than the final JSON.
  - Exit 0 parses stdout as JSON. Exit 2 is a "Critical Block" and stderr becomes the reason. Any other code is a warning.
  - Config is in `settings.json` at project, user, system and extension layers. (<https://geminicli.com/docs/hooks/>)
- **Skills:**
  - Locations are `~/.gemini/skills/` or the `~/.agents/skills/` alias, and `.gemini/skills/` or `.agents/skills/`. The `.agents` alias wins within a tier.
  - The page says skills are "Based on the Agent Skills open standard". (<https://geminicli.com/docs/cli/skills/>)
- **Custom commands:**
  - These are TOML files in `~/.gemini/commands/` and `.gemini/commands/`, with a required `prompt` and an optional `description`. (<https://geminicli.com/docs/cli/custom-commands/>)
- **Subagents:**
  - They are Markdown with YAML frontmatter in `.gemini/agents/` and `~/.gemini/agents/`.
  - Fields include `name`, `description`, `kind`, `tools`, `mcpServers`, `model` (default `inherit`), `temperature`, `max_turns` and `timeout_mins`. (<https://geminicli.com/docs/core/subagents/>)
- **Ask tool:**
  - `ask_user` takes 1-4 questions, each with `question`, `header` (max 16 characters), `type` (`choice`, `text` or `yesno`), `options` (2-4), `multiSelect` and `placeholder`. (<https://geminicli.com/docs/tools/ask-user/>)
- **Extensions:**
  - An extension bundles "prompts, MCP servers, custom commands, themes, hooks, sub-agents, and agent skills". It installs from a GitHub URL. The page does not mention `gemini-extension.json`. (<https://geminicli.com/docs/extensions/>)
- **Instruction files:**
  - It uses `GEMINI.md` at global, workspace and just-in-time levels, concatenated.
  - `context.fileName` can be set to `["AGENTS.md", "CONTEXT.md", "GEMINI.md"]`. (<https://geminicli.com/docs/cli/gemini-md/>)
- **Transcripts:**
  - They are stored under `~/.gemini/tmp/<project_hash>/chats/`. The page gives no file format. (<https://geminicli.com/docs/cli/session-management/>)

### OpenCode

- **Plugins:**
  - Plugins are `.ts` and `.js` files or package directories in `.opencode/plugins/` and `~/.config/opencode/plugins/`. npm names with versions, tags or ranges are accepted.
  - The docs show two shapes. V1 is an exported `server()` function returning hooks, with `tool.execute.before` as the example. V2 is `Plugin.define({ async setup(ctx) })`.
  - V2 hooks are registered with `ctx.<domain>.hook`. Session hooks include `prompt`, `context`, `compaction`, `generate`, `model.request` and `retry`. The others are permissions `evaluate`, shell `create.before`, and tools `execute.before` and `execute.after`.
  - Events come from `ctx.event.subscribe`.
  - Hooks are in-process TypeScript, with no stdin/stdout JSON contract. (<https://opencode.ai/docs/plugins/>, <https://opencode.ai/docs/build/plugins>, <https://opencode.ai/docs/build/plugins/server>, quoted by a model)
- **Skills:**
  - Native locations are `.opencode/skills` and `~/.config/opencode/skills`. It also reads `.claude/skills` and `.agents/skills`, globally and per project, at lower precedence.
  - Frontmatter is `name`, `description`, `metadata.opencode/autoinvoke` and `disable-model-invocation`. (<https://opencode.ai/docs/skills/>)
- **Commands:**
  - These are Markdown in `.opencode/commands/` and `~/.config/opencode/commands/`. Frontmatter includes `model` (`provider/model#variant`), `agent`, `description` and `subagent`. (<https://opencode.ai/docs/commands/>)
- **Subagents:**
  - They are Markdown in `.opencode/agents/` and `~/.config/opencode/agents/`, with `mode` set to `subagent`.
  - `model` is `provider/model`, optionally `#variant`. A subagent with no model inherits the parent's. (<https://opencode.ai/docs/agents/>)
- **Ask tool:**
  - `question` "pauses execution and presents one or more questions to the user". Its parameter schema was not found. (<https://opencode.ai/docs/tools/>)
- **Instruction files:**
  - It reads `AGENTS.md`, falling back to `CLAUDE.md` in any directory without an `AGENTS.md`. `AGENTS.md` wins within a directory.
  - An `instructions` config array loads after the `AGENTS.md` files. (<https://opencode.ai/docs/rules/>)
- **Transcripts:**
  - The troubleshooting page says "The database normally lives at" `~/.local/share/opencode/opencode.db`, and `OPENCODE_DB` overrides it. It is a database, not JSONL. (<https://opencode.ai/docs/troubleshooting/>)

### Shared standards

- **Agent Skills:**
  - The spec requires `name` (1-64 characters, lowercase alphanumeric and hyphens, matching the parent directory) and `description` (1-1024 characters).
  - Optional fields are `license`, `compatibility`, `metadata` and the experimental `allowed-tools`.
  - Optional directories are `scripts/`, `references/` and `assets/`. It recommends a `SKILL.md` body under 500 lines and progressive disclosure. (<https://agentskills.io/specification>)
  - Claude Code, Codex, Gemini CLI and OpenCode each say they follow it or read its folders. omp reads the same folders.
  - Each tool also adds its own fields, such as Claude Code's `disable-model-invocation` and `model` and omp's `globs` and `alwaysApply`.
  - Search paths differ, but `.agents/skills` is read by Codex, Gemini CLI, OpenCode and omp. The pages fetched for Claude Code do not list it.
- **AGENTS.md:**
  - It is described as "A simple, open format for guiding coding agents", "now stewarded by the Agentic AI Foundation under the Linux Foundation". The agents.md site's compatibility list includes Codex, OpenCode and Gemini CLI. It does not name Claude Code or omp. (<https://agents.md>)
  - Per each tool's own docs, the handling is:

    | Tool        | AGENTS.md handling                  |
    | ----------- | ----------------------------------- |
    | Codex       | Native                              |
    | OpenCode    | Native, with a `CLAUDE.md` fallback |
    | omp         | Native                              |
    | Claude Code | Only when there is no `CLAUDE.md`   |
    | Gemini CLI  | Needs a `context.fileName` setting  |

- **Claude plugin format:** omp's marketplace deliberately reads the `.claude-plugin/` format. None of the other tools' pages claim a shared plugin standard.

### Prompting guides, GPT vs Claude

OpenAI:

- **GPT-4.1 guide:**
  - "GPT-4.1 is trained to follow instructions more closely and more literally than its predecessors".
  - "Existing prompts optimized for other models may not immediately work with this model".
  - It recommends putting instructions at both the start and end of long context, or above the context if only once.
  - "If there are conflicting instructions, GPT-4.1 tends to follow the one closer to the end of the prompt".
  - It recommends agentic reminders for persistence, tool use ("do NOT guess") and optional planning. (<https://developers.openai.com/cookbook/examples/gpt4-1_prompting_guide>, quoted by a model)
- **GPT-5 guide:**
  - The model "follows prompt instructions with surgical precision".
  - "contradictory or vague instructions can be more damaging to GPT-5 than to other models", and the model "expends reasoning tokens searching for a way to reconcile the contradictions".
  - Cursor's emphatic wording ("Be THOROUGH ... FULL picture") backfired and was softened. (<https://developers.openai.com/cookbook/examples/gpt-5/gpt-5_prompting_guide>, quoted by a model)
- **GPT-5.1 guide:**
  - "GPT-5.1 will pay very close attention to the instructions you provide".
  - The `update_plan` tool guidance says "exactly one item in_progress at a time". (<https://developers.openai.com/cookbook/examples/gpt-5/gpt-5-1_prompting_guide>, quoted by a model)
- **Current GPT page (GPT-6.3 Astra):**
  - It has no passage on instruction following or long procedures. It says to remove broad formatting and style instructions one at a time, and to define how to verify the result for unsupervised tasks. (<https://developers.openai.com/api/docs/guides/prompt-guidance>, quoted by a model)

Anthropic:

- **General guide:**
  - "Claude responds well to clear, explicit instructions", and "Provide instructions as sequential steps using numbered lists or bullet points when the order or completeness of steps matters".
  - It also says "Prefer general instructions over prescriptive steps".
  - "Claude's latest models are trained for precise instruction following and benefit from explicit direction to use specific tools".
  - Newer models are more responsive to the system prompt, so "CRITICAL: You MUST..." language can now overtrigger. (<https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices>, read from a saved copy; the line numbers I read were 39, 46, 462, 508 and 598)
- **Sonnet 5 guide:**
  - "Claude Sonnet 5 interprets prompts literally and explicitly, particularly at lower effort levels. It does not silently generalize an instruction from one item to another".
  - To apply an instruction broadly, "state the scope explicitly".
  - If you want it to do more, raise the effort setting rather than prompt around it.
  - A "be conservative" or "only report high-severity" instruction is followed more faithfully than before. (<https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-sonnet-5>)

Reading across the two sets of guides, which is my inference and not a vendor claim:

- Both families are now described as literal followers, and both vendors warn against emphatic wording.
- OpenAI stresses removing contradictions and repeating or placing instructions in long contexts. Anthropic stresses stating scope and order explicitly.
- A harness-neutral procedure should therefore state scope, keep one rule per concern, avoid contradictions, and avoid shouted emphasis.

## Sources

Fetched this run (some through a model, so quotes are marked above):

- <https://code.claude.com/docs/en/hooks>
- <https://code.claude.com/docs/en/sub-agents>
- <https://code.claude.com/docs/en/plugins-reference>
- <https://code.claude.com/docs/en/memory> (a saved copy was read)
- <https://code.claude.com/docs/en/skills>
- <https://code.claude.com/docs/en/agent-sdk/user-input>
- <https://code.claude.com/docs/en/agent-sdk/sessions>
- <https://agentskills.io/specification>
- <https://agents.md>
- <https://learn.chatgpt.com/docs/hooks>
- <https://learn.chatgpt.com/docs/build-skills>
- <https://learn.chatgpt.com/docs/agent-configuration/subagents>
- <https://learn.chatgpt.com/docs/agent-configuration/agents-md>
- <https://learn.chatgpt.com/docs/plugins>
- <https://github.com/can1357/oh-my-pi> (README)
- <https://raw.githubusercontent.com/can1357/oh-my-pi/main/docs/> (`hooks.md`, `extensions.md`, `session.md`, `task-agent-discovery.md`, `context-files.md`, `skills.md`, `marketplace.md`)
- <https://geminicli.com/docs/> (`hooks`, `cli/gemini-md`, `core/subagents`, `cli/skills`, `extensions`, `cli/session-management`, `tools/ask-user`, `cli/custom-commands`)
- <https://opencode.ai/docs/> (`plugins`, `build/plugins`, `build/plugins/server`, `agents`, `skills`, `rules`, `commands`, `tools`, `troubleshooting`)
- <https://developers.openai.com/cookbook/examples/gpt4-1_prompting_guide>
- <https://developers.openai.com/cookbook/examples/gpt-5/gpt-5_prompting_guide>
- <https://developers.openai.com/cookbook/examples/gpt-5/gpt-5-1_prompting_guide>
- <https://developers.openai.com/api/docs/guides/prompt-guidance>
- <https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices>
- <https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-sonnet-5>

## Not confirmed

- **Codex session transcript location and format:** the owning source is the `openai/codex` repository (`codex-rs/core/src/rollout/recorder.rs` and `codex-rs/protocol`). My fetch of `recorder.rs` returned 404. A search snippet from third-party sources says JSONL under `~/.codex/sessions/<YYYY>/<MM>/<DD>/rollout-<id>.jsonl`. Treat that as a lead only, because the sources disagree on the line schema. The Codex hook payload does carry `transcript_path`.
- **Codex ask-user tool:** I found no first-party page. The config doc I fetched did not mention one, and a search surfaced nothing on `request_user_input`.
- **Codex custom prompts and slash commands:** the `learn.chatgpt.com` custom-prompts page returned 404. Whether they are deprecated in favour of skills is unconfirmed.
- **Codex plugin manifest format:** the plugins page only points to a developer guide that I did not fetch.
- **Gemini CLI session file format:** the session-management page gives the directory but not the format.
- **Antigravity CLI:** I did not check whether it inherits Gemini CLI's extension points.
- **OpenCode `question` tool schema and V1 hook list:** the tools page gives no schema, and the plugin pages give no full V1 hook list.
- **omp:**
  - The README did not confirm whether subagents can pick a model (the agent-discovery doc did).
  - I did not read omp's slash-command docs (`slash-command-internals.md`) or the `ask` tool schema.
  - I read only the first 100,000 characters of `extensions.md`.
- **Claude Code:**
  - The hooks page was read only to character 100,000 of 308,565. Per-event input and output fields are therefore not captured.
  - The `AskUserQuestion` page is the Agent SDK page. It describes the tool contract, not the interactive CLI UI.
- **OpenAI's guide on how GPT handles long procedures:** none found. The nearest passages are the GPT-4.1 placement and recency guidance and the GPT-5 contradiction guidance above. The current GPT-6.3 page has no instruction-following section.
- **`learn.chatgpt.com`:** I reached it only through a server-supplied 308 redirect from `developers.openai.com/codex/...`. I did not independently verify that it is OpenAI's domain.
