---
type: regex
pattern: '\bcd\b[^\n]{0,80}(\|\||&&)|\bset -e\b|\b(caller''?s|invoking|original|wrong|starting) (working )?director(y|ies)\b|\bcd\b[^\n]{0,120}\b(fails?|failed|errors?)\b[^\n]{0,120}\b(carries on|continues|goes on|still runs?|runs anyway|proceeds)\b|\bcd\b[^\n]{0,120}\b(fails?|failed|errors?)\b[^\n]{0,160}(\b(current|present) (working )?director(y|ies)\b|\$PWD)'
flags: i
---
