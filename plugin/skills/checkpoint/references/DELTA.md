# Delta scope

§ numbers below are `checkpoint/SKILL.md`'s.

The freeze decides delta scope. Where a checkpoint froze a path on the
change list and the record still holds those bytes, the freeze also writes
`checkpoint-<repo>.delta.diff`: each such path against the bytes that checkpoint
reviewed, the rest — and both sides of a rename — against HEAD. It says how many
paths changed since, and the mode it prints is the delta's. A branch freeze
writes no delta.

`0 changed` in every repository: nothing is new to review; say so, run `close`
(`SKILL.md`, Stopping early) in each, and stop. In some only: run `close` in
those, drop them from the checkpoint, and go on with the rest.

The brief (§3) carries the delta diff too, and the rule that findings fall on
lines the delta changes, the full diff being context; a finding outside it is
reported only where the delta's change makes it newly wrong. A spec finding of a
missing requirement falls on no line and is reported whatever the scope.

## Rework

A change the user asks for after §10's report of a checkpoint this session just
recorded is a rework: a new checkpoint, its freeze passing `--start`, since
§11 and §12 ended the run. Its delta diffs each path against the bytes that
checkpoint reviewed, so its reviewers read only what moved. §12 logs it with
`rework` `true`.
