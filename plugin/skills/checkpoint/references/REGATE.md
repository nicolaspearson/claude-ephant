# Re-gate

§ numbers below are `SKILL.md`'s.

Each rerun round, §6's and any §8 needs, reruns each §2 check that reads a file
edited since the last run started, a fix or a mutation, and each check no log
holds a result for, since a runner stopping at its first failure leaves the
later checks unrun. No other check reruns: one that reads none of the edited
files saw the bytes the record marks. An edit made while a run was going may
have failed or passed a check on bytes that were changing, so that check's
earlier result is read from the rerun instead, and its red line joins §5's
running list only once the rerun is red too.

List the edited files against the mark §4's `gate-run` wrote, `gate.start`, or
the last round's `regate.start`: `git status` cannot tell them, since every file
on the change list is already dirty. Restoring a mutated file moves its mtime,
so mutations are listed too:

```sh
find <root> -newer "$S/<mark>" -type f -not -path '*/.git/*'
```

Add each deletion `git status` shows since. Then the checks that read each file:

- **A check that cannot be split by package**, such as `rumdl check .`, a
  linter or vet over `./...`, a dead-code or `go mod tidy` check: it reads every
  file it matches.
- **A comment-only edit**, in any language: every added and removed line a
  comment to the language's parser, so neither commented-out code nor a `//` or
  `#` line inside a string counts, and none a directive. A docstring is a
  string, not a comment. It reruns the checks over its text alone: each lint or
  formatter check over it, as §2's check list shows, and each test naming its
  path or directory; finding none, no test reruns, since a comment no compiler,
  interpreter or test runner reads changes nothing a test sees. A directive is a
  comment a tool reads: Go's `//go:build`, `// +build`, `//go:generate`,
  `//go:embed`, `//go:linkname`, cgo's preamble and `//export`, and an example's
  `// Output:` line; `/// <reference>`, JSDoc types under `checkJs`, `//
  @ts-ignore`, `// eslint-disable`, `//nolint`, `# type: ignore`, `# noqa`; an
  encoding line or a shebang. It reruns the checks of the tool reading it, and
  one a compiler, interpreter or test runner reads, as each Go directive,
  JSDoc type, shebang and encoding line is, the tests too.
- **Go source**, any other edit: the tests of every package whose `go list -test -f
  '{{.ImportPath}} {{join .Deps " "}}' ./...` line lists the edited file's
  package, its own included; an `X.test` or `X [X.test]` entry means package
  X's tests. Without `-test`, a package importing it only from a test file is
  missed. Where the test run feeds a coverage threshold over the whole module,
  such as a profile written with `-coverpkg=./...`, any such edit reruns the whole
  covered run and the threshold check: a per-package run leaves the profile the
  threshold reads stale.
- **Markdown or other data**: each lint or formatter check over it, as §2's
  check list shows, and each test reading it, found by searching the test sources
  for its path or directory. A test globbing or walking a directory reads every
  file in it. A file whose reading tests cannot be found runs the whole suite.
- **Other source**, any other edit: the checks over its package or module, as the project's
  build defines them.

Run the full gate instead when an edited file's readers cannot be bounded: one
that decides what the build or the checks do, such as `go.mod` or another module
or lock file, a task runner or build file, CI config, or a linter's or
formatter's config; a generator's source; or testdata shared across packages. A
scoped run that misses a reader records bytes no check saw. An edit to a CI or
task file the manifest hashed makes `gate-run` refuse until the list is derived
and stored again as `references/CI.md` says.

Run each round as `ele checkpoint gate-run <root> <scratchpad> --only
<check[=packages]>...`, a check named by its manifest name, with the packages,
comma-separated, where a per-package run covers the edit: it runs each check's
forced form, since a cached pass ran before the fix, per package where the
manifest has a per-package form and no coverage threshold, writes the mark
`regate.start`, appends to `regate.log` a round headed with its checks, and ends
it in its own `gate exit` line. Say in the report which files called for each
check. A full gate rerun is `gate-run` without `--only`, also forced, which
writes `gate.start`, replaces `gate.log` and deletes `regate.log`.

§6's done rule reads each check's latest run: its last entry in `regate.log`,
else `gate.log`, and every round in both logs ends in `gate exit`. A check with
no run in either is not passing.
