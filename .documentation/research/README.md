# Research

Findings gathered for ele's next design work, each read against primary
sources on the date its header gives. They describe the code as it was then;
re-check a claim before building on it.

## Reports

- [pstack.md](pstack.md): what ele could take from pstack, with a section on
  Flavio Copes's write-up of it.
- [determinism.md](determinism.md): where ele sessions spend tokens and time,
  measured, and how to catch defects at the edit and move mechanical steps
  into the binary.
- [consolidation.md](consolidation.md): bringing Matt Pocock's skills, pstack
  and claude-code-best-practice into ele, with usage counts, per-skill
  decisions, licensing and a migration order.

## Sources

| Source                   | Where                                                                                              | Version read          | Licence | Used by                       |
| ------------------------ | -------------------------------------------------------------------------------------------------- | --------------------- | ------- | ----------------------------- |
| pstack                   | `/Users/nicpearson/Work/External/github/plugins/pstack`                                            | 0.15.51               | MIT     | pstack, determinism, consolidation |
| pstack write-up          | <https://flaviocopes.com/pstack/>                                                                  | read 2026-12-16       | n/a     | pstack §6, determinism        |
| Matt Pocock skills       | `/Users/nicpearson/Work/External/github/skills`                                                    | 1.3.2 (4cf254e)       | MIT     | consolidation                 |
| Matt Pocock skills, installed | `~/.claude/plugins/cache/claude-plugins-official/mattpocock-skills/1.3.1`                     | 1.3.1                 | MIT     | consolidation                 |
| claude-code-best-practice | `/Users/nicpearson/Work/External/github/claude-code-best-practice`                                | 9d8d16f9              | MIT     | consolidation                 |
| ele                      | this repository                                                                                    | 90b42ae and 32ce8cf   | GPL-3.0-or-later | all                  |
| ele's data               | `ele events`, `ele checkpoint stats`, `logs/checkpoints.jsonl`, guard-hook logs, `~/.claude/projects` transcripts | 2026-09-09 to 2026-12-16 | n/a | determinism, consolidation |
| User conventions         | `~/.claude/CLAUDE.md`, `~/.claude/conventions/`                                                    | read 2026-12-16       | n/a     | determinism, consolidation    |
