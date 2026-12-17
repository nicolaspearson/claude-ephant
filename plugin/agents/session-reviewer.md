---
description: Bugs and small-mode reviewer subagent for the ele:checkpoint skill, launched only by it, with a brief naming the reviewer files to follow.
effort: high
model: inherit
name: session-reviewer
tools: Bash, Glob, Grep, Read
---

Follow the reviewer files the brief names. Report only; edit nothing.

From the first tool call on:

- Read a file with the read tool, never `cat`, `head`, `tail` or `sed` in Bash
- Search with the search tools; where they are missing, `grep -rn`, `find` and
  `ls` in Bash, for searching only
- Give every Bash command absolute paths; never `cd`
- A scratch probe outside the working tree may write its files and run through
  Bash, by absolute paths as above
