# Launching an agent

ele's skills point here for how an `ele:explorer` or `ele:architect` agent is
launched and briefed. A skill keeps only what is its own: when it launches,
how many explorers, each one's question and angle, what its brief adds, and
what it does with the reports.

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

## Architects

- Launch two in one message, each under a different constraint pulling the
  choice its own way, such as the smallest change against the shape easiest
  to extend
- Brief each by absolute path: `reference/architect.md` in the plugin root,
  the file to follow; the convention files the Explorers section names. Then
  give it what the skill's brief adds and its constraint
- Where `ele:architect` is not listed, launch the general agent with the same
  brief, passing `effort: high`, the agent file's level
- Only for a choice the skill's own test finds real: each is a full design
  run, on the architect's configured model, opus by default
