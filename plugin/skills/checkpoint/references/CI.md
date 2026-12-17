# The CI check list

§ numbers below are `SKILL.md`'s.

Read the CI config — `.gitlab-ci.yml`, `.github/workflows/`, and the task
targets they call — and list its checks: typecheck and build, lint, tests with
their coverage thresholds, generated-code drift. Write them to a scratchpad
file and store them with `ele checkpoint ci <root> --store <file>`, which prints
the list back. Later checkpoints read it from `ele checkpoint ci <root>` with no
CI file read, until a file it hashed moves.

```json
{
  "checks": [
    {"command": "task lint", "forced": "task lint", "kind": "lint", "name": "lint", "whole_tree": true},
    {"command": "go test ./...", "forced": "go test -count=1 ./...", "kind": "test", "name": "test", "per_package": "go test -count=1 {packages}", "reads": ["*.go", "go.mod", "go.sum"]},
    {"command": "rumdl check .", "forced": "rumdl check .", "kind": "lint", "name": "markdown", "reads": ["*.md"]}
  ],
  "directories": [".github/workflows"],
  "files": [".github/workflows/ci.yml", "Taskfile.yml"]
}
```

- `name`: unique, with no space, comma or `=`; `gate-run --only` and the gate
  logs use it
- `kind`: `build`, `format`, `lint`, `test` or `other`
- `command`, as CI runs it, and `forced`: the same check past any cache,
  `-count=1` for `go test`, or the same text where no cache applies; every
  `gate-run` round runs `forced`
- `reads`: what the check reads, each entry a glob matched as bash's `[[ == ]]`
  matches, `*` crossing `/`, or a directory ending in `/`; or `"whole_tree":
  true` in its place for a check over everything, such as a vet over `./...`.
  `gate-run --reads` runs only the checks whose `reads` take a path given, so a
  narrow `reads` is what lets a change to plan files alone skip the rest
- `coverage`: true where a coverage threshold over the whole run makes any
  rerun of it whole
- `per_package`: where the check splits by package, its forced form with
  `{packages}` where the packages go
- `files`: every CI and task file read; `directories`: each CI directory, its
  listing hashed so a workflow added beside the others re-derives the list.
  `.gitlab-ci.yml` and `.github/workflows` are hashed whether named or not

A check CI runs that cannot run here stays on the list, named
`unverified-<name>`, kind `other`, `"whole_tree": true`, its command and forced
form `echo "unverified: <why>"`, so every later full gate's log names it. Its
`exit 0` is no pass: §10 reports it as unverified.
