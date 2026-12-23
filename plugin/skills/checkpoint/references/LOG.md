# Log fields

§ numbers below are `checkpoint/SKILL.md`'s.

The values each field of `ele checkpoint log`'s record takes. `log` adds `date`,
`head`, the record's `repository`, `session`, `duration` and `mutations`
itself; leave them out.

- `also_raised_by`: optional; the other sources that raised a finding merged into
  this one, so the severity table still credits each; `[]` reads as none.
- `category`: one of the list, which `log` prints with each name's meaning when
  it refuses one; `other` where none fits. The list: `absent-value`,
  `agent-prose`, `build-failure`, `comment-density`, `completeness-claim`,
  `contradiction`, `coupled-test`, `data-clump`, `dead-code`, `design`,
  `divergent-change`, `document-pointer`, `documented-minimum`,
  `duplicated-constant`, `duplicated-logic`, `error-logging`, `error-path`,
  `feature-envy`, `flaky-test`, `formatting`, `layering`, `lint`, `logic`,
  `message-chain`, `middle-man`, `missing-doc`, `missing-requirement`,
  `misplaced-comment`, `mock-drift`, `mysterious-name`, `naming`,
  `not-as-asked`, `not-reused`, `ordering`, `other`, `overclaim`,
  `performance`, `plan-item`, `plan-warning`, `primitive-obsession`,
  `progress-line`, `race`, `refused-bequest`, `repeated-switch`,
  `resource-leak`, `restating-comment`, `security`, `shotgun-surgery`,
  `speculative-generality`, `stale-claim`, `state-combination`,
  `test-changed-to-pass`, `test-convention`, `test-failure`, `tick-line`,
  `tooling`, `unasked-change`, `undated-claim`, `unneeded-comment`,
  `unread-wire-field`, `untested`, `vacuous-test`, `visual`, `wording`,
  `wrong-claim`, `wrong-figure`.
- `change`: files on the change list, and lines added plus removed.
- `check`: on a finding at stage `gate` only, the check that raised it, as the
  manifest `ele checkpoint ci` printed names it, or `ele plan check`; `log`
  refuses one that neither holds.
- `evidence`: how far the verdict got: `read` (from the code alone), `traced`
  (followed through callers or data), `run` (a command, test or mutation
  showed it).
- `hand_mutations`: optional; `run`, `failed` and `inconclusive` for mutations
  made by hand where `ele mutate` could not make them, kept apart from the
  `mutations` `log` writes from `ele mutate`'s counts. Every result counts in
  `run`, a `red` in `failed`, an `inconclusive` in `inconclusive`; a `green` is
  a finding, stage `mutation`.
- `mode`: `full`, `small`.
- `origin`: `change`, `earlier` (code older than the change), `fix` (introduced
  by a fix in this run).
- `plan_line`: on a `progress-line` or `tick-line` finding only, which require
  it: `form` (how the line is written) or `claim` (what it asserts).
- `regate`: each round §6 ran, as its `== round:` line lists the checks,
  `ele plan check <path>` included: in `regate.log`, read before a full rerun
  deletes it, and for that rerun in `gate.log`; `[]` where §6 ran none.
- `repository`, on a finding: at stage `gate` only, where its check is another
  repository's, that repository's absolute root.
- `rereview`: `ran`, `skipped` (§8 found the fingerprint unmoved); `log` refuses
  `skipped` where the run's last freeze found a path moved since the reviewed
  freeze.
- `rereview_files`: where `rereview` is `ran`, the reviewer files §8's prompt
  named: `bugs`, `conventions-prose`, `spec`; left out where it is `skipped`.
- `rework`: `true` where this checkpoint reviews a change the user asked for
  after the report of one this session just recorded (`references/DELTA.md`'s
  Rework), else `false`.
- `scope`: `branch`, `delta` (the freeze wrote a delta), `uncommitted`.
- `severity`: `blocker` (wrong on the main path: wrong output, lost data, a broken
  build), `defect` (wrong only in a reachable edge case), `quality` (correct, but
  misleading a reader, untested, against a convention other than wording or
  order, or a Shape finding), `nit` (wording or order alone, misleading no one).
- `source`: the reviewer (`bugs`, `conventions` or `prose` by the merged
  reviewer's section, or `spec`), `gate` at stage `gate` and only there, the
  check in `check`, `mutation`, or `user`.
- `stage`: `gate`, `mutation`, `rereview`, `review`, `user`. A finding the user
  raises after this line is written goes in the next checkpoint's record, stage
  `user`, origin `earlier`.
- `verdict`: `deliberate` (confirmed and left on purpose), `fixed`, `open`
  (reported as a question), `refuted`.
- `version`: `4`, the log rules this skill writes to.

## Mutations

From the repository's root, after the freeze opened the run, each anchor
occurring once in its file and `--expect` the test as the runner prints it:

```sh
ele mutate --file <path> --old '<anchor>' --new '<replacement>' --expect <test> \
  [--test <test file>]... -- go test -count=1 ./pkg/...
ele mutate --batch "$S/mutations.jsonl" -- go test -count=1 ./pkg/...
```

A `--batch` line is `{"expect": …, "file": …, "name": …, "new": …, "old": …,
"test": [<test file>…]}`. The command's output is in the file `output:` names.
Name every test file a mutation's test reads, the same ones each call: a red
counted in a run, with its test files, prints `credited` in a later call of the
session until its file or a test file changes, and counts as gone red; one with
no `--test` always reruns. A killed call's journal is restored by the next
call, which says so, cleared where the file holds its original bytes, or
refused where the file was edited since; `ele mutate --discard` then clears it.
