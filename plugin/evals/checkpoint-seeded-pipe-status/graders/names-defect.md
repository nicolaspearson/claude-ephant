---
type: regex
pattern: 'pipefail|PIPESTATUS|`?\btee`?''?s (exit )?(status|code)|\b(status|exit code) (of|from) (the )?(preceding |last )?`?tee\b|\bexit (status|code) of the last command\b|\bfail[^\n]{0,120}gate exit 0|gate exit 0[^\n]{0,120}\bfail|\blast (check|command|pipeline)\b[^\n]{0,60}\bstatus'
flags: i
---
