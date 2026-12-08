# Tool and path names

ele's skills and agents run in Claude Code and in omp. They name tools and
paths by the left column; each harness's own name is in its column.

| Skills say                         | Claude Code                                                                                            | omp                                                                                                         |
| ---------------------------------- | ------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------- |
| the question tool                  | AskUserQuestion, loaded with ToolSearch when deferred; options, `header`, `preview`                    | `ask`, one HTML form; a question per `fieldset`, a preview as a `<pre>`                                     |
| launch the `ele:<agent>` agent     | Agent tool, `subagent_type: "ele:<agent>"`, `model` and `effort` on launch                             | `task` item `agent: "<agent>"`; ele's extension sets model and effort; pass `model` only where omp accepts a per-call model |
| the general agent                  | `general-purpose`                                                                                      | `task`                                                                                                      |
| load the `ele:<skill>` skill       | Skill tool, `ele:<skill>`                                                                              | read `skill://<skill>`                                                                                      |
| the user types `/ele:<skill>`      | `/ele:<skill>`                                                                                         | `/skill:<skill>`                                                                                            |
| the session scratchpad             | the scratchpad directory Claude Code names                                                             | `"${TMPDIR:-/tmp}/ele-$PI_SESSION_ID"`, made with `mkdir -p` first                                          |
| the session id                     | `CLAUDE_CODE_SESSION_ID`                                                                               | `PI_SESSION_ID`                                                                                             |
| the user's global instructions     | `${CLAUDE_CONFIG_DIR:-~/.claude}/CLAUDE.md`                                                            | `~/.omp/agent/AGENTS.md`                                                                                    |
| the user's skills folder           | each profile's `skills/`                                                                               | `~/.omp/agent/skills/`                                                                                      |
| an agent run in the background     | `run_in_background: true`; its result wakes a later turn                                               | `task` runs async; its result arrives as a message                                                          |
| `/clear`, `/compact`               | as named                                                                                               | as named; `/clear` keeps the session id                                                                     |
