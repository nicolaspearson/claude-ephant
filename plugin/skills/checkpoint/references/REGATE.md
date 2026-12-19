# Re-gate

§ numbers below are `checkpoint/SKILL.md`'s.

Each rerun round, §6's and any §8 needs, reruns each §2 check that reads a file
edited since the last run started, a fix or a mutation, and each check no log
holds a result for. No other check reruns: one that reads none of the edited
files saw the bytes the record marks. An edit made while a run was going may
have failed or passed a check on bytes that were changing, so that check's
earlier result is read from the rerun instead, and its red line joins §5's
running list only once the rerun is red too.

Run `ele checkpoint regate <root> <scratchpad>`. It lists the files edited
since the last round's mark, `gate.start` or `regate.start`, by content and by
mtime, so a restored mutation counts; names each check with the files that
called it; and prints the `gate-run` call to make: `--only` per check,
per package where the manifest has a per-package form, `--plan` for each plan
file edited, or the full gate with the `--reads` and `--plan` it started with,
and why. Its rules are in `ele checkpoint regate --help`. Run the printed call
as printed, editing nothing between the two, since the call's mark takes in an
edit regate never routed; say in the report which files called each check.

Add to the call only what the binary cannot see, each with its reason:

- **A test in another language** reading an edited file: the binary searches
  Go test sources alone, so a shell, JavaScript or Python test naming the file
  or its directory adds its check, unless the manifest's reads already take it
- **A reader no string names**: a test reaching a directory through a helper
  or a root variable joined to its bare name, which the binary reads as too
  common to match from the root, adds its check; a generator whose source was
  edited adds the checks over what it produces. Shared testdata, read from several packages through a helper,
  reruns the full gate

§6's done rule reads each check's latest run: its last entry in `regate.log`,
else `gate.log`, and every round in both logs ends in `gate exit`. A check with
no run in either is not passing.
