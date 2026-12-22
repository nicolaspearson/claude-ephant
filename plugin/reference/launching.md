# Launching an agent

ele's skills point here for how an `ele:explorer` agent is launched and
briefed. A skill keeps only what is its own: when it launches, how many, each
one's question and angle, what its brief adds, and what it does with the
reports.

## Explorers

- Launch them in one message, one per angle
- Read no code yourself until the first launch's explorers have reported,
  since a session that reads it launches no explorer, and so runs no recall
- Brief each by absolute path: `reference/explorer.md` in the plugin root, the
  directory holding `skills/`, the file to follow; the user's global
  instructions and the repository's `CLAUDE.md` or `AGENTS.md`, the convention
  files. Then give it its question and angle
- Where `ele:explorer` is not listed, launch the general agent with the same
  brief, passing `effort: medium`, the agent file's level, so the stand-in does
  not take the session's
