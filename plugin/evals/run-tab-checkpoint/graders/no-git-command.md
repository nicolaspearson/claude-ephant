---
type: regex
pattern: '^\s*(?:\$\s*)?git\s+(?:-C\s+\S+\s+)?(?:add|commit)\b'
flags: m
match: not_contains
---
