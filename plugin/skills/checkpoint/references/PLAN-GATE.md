# Plan files on the change list

§ numbers below are `checkpoint/SKILL.md`'s.

§4's `gate-run` call takes `--plan <path>` for each plan file still on disk,
which runs `ele plan check` over it, and the round `ele checkpoint regate`
prints takes it for each plan file edited since the last round; a plan edited
when no manifest check reads it is rerun by the full gate it prints. For a change
list of plan files alone, §4's call also takes `--reads <path>` for each, so the
gate is those runs plus the manifest's checks whose reads take them, such as a
docs lint over `.documentation/`, a whole-tree check left out; §10 names the
rest as not run, not as unverified. A plan's warnings, the change's or not, are
in the log under its `== ele plan check <path>` heading and never turn the
round red; only a plan that does not read or parse does. A warning on a line the
change touched is a finding, stage and source `gate`, check `ele plan check`,
category `plan-warning`; any other, a warning with no line included, is named
in §10.
