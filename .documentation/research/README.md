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
- [synthesis.md](synthesis.md): a second pass over the three, with verdicts
  on their load-bearing claims, what they missed, where they conflict, one
  ranked list and their open questions merged.

## Sources

| Source                   | Where                                                                                              | Version read          | Licence | Used by                       |
| ------------------------ | -------------------------------------------------------------------------------------------------- | --------------------- | ------- | ----------------------------- |
| pstack                   | `/Users/nicpearson/Work/External/github/plugins/pstack`                                            | 0.15.51               | MIT     | pstack, determinism, consolidation, synthesis |
| pstack write-up          | <https://flaviocopes.com/pstack/>                                                                  | read 2026-12-16       | n/a     | pstack §6, determinism, synthesis |
| Matt Pocock skills       | `/Users/nicpearson/Work/External/github/skills`                                                    | 4cf254e, 65 commits past the 1.3.2 tag | MIT     | consolidation, synthesis |
| Matt Pocock skills, installed | `~/.claude/plugins/cache/claude-plugins-official/mattpocock-skills/1.3.1`                     | 1.3.1                 | MIT     | consolidation, synthesis |
| claude-code-best-practice | `/Users/nicpearson/Work/External/github/claude-code-best-practice`                                | 9d8d16f9              | MIT     | consolidation, synthesis |
| Claude Code docs         | <https://code.claude.com/docs/en/>                                                                 | read 2026-12-16, Claude Code 2.1.345 | n/a | synthesis |
| ele                      | this repository                                                                                    | 90b42ae, 32ce8cf and 380e5de | GPL-3.0-or-later | all                  |
| ele's data               | `ele events`, `ele checkpoint stats`, `ele usage`, `logs/checkpoints.jsonl`, guard-hook logs, `~/.claude/projects` transcripts, and for synthesis `~/.claude-hyve/projects` | 2026-09-09 to 2026-12-16 | n/a | determinism, consolidation, synthesis |
| User conventions         | `~/.claude/CLAUDE.md`, `~/.claude-hyve/CLAUDE.md`, `~/.claude/conventions/`                        | read 2026-12-16       | n/a     | determinism, consolidation, synthesis |
