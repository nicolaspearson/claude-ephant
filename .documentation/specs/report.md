# Report

`/ele:write-report` drafts one report of what a session researched, changed and
found, for one reader outside the session: a client, a stakeholder or a
teammate. It writes in one configured voice, asks for the medium and shapes the
content to what that medium can carry, and has every claim checked against the
session's evidence before the user sees the draft. It drafts only: it never
sends, and it records nothing about whether a report went out. It drafts a
pull or merge request body too, as Pull request format says.

An ele plugin skill, not a user skill under `~/.agents/skills`: its evidence is
ele's notes, plans, checkpoint state and recall, which a user skill would reach
only through a CLI it does not ship with, and its voice option follows
`review_voice`.

## Evidence

- By default, this session: the conversation, the commits and working-tree diff
  of the repositories in scope, plan items ticked and checkpoint verdicts
- A wider scope the user names ("since Monday") is pulled through `ele recall`
  and `ele show`
- The repositories in scope are the working directory's and each one the
  session's edits or commits name

## Checkpoint

The checkpoint is not run over the report: it reviews a frozen git diff, and a
report written outside the repository is in none. It gates what the report says
of the code instead:

- A repository in scope with uncommitted changes gets `ele checkpoint check`.
  The check exits 1 alike for unreviewed changes and for none, so it runs only
  where something is changed
- Where it fails, the skill offers `/ele:checkpoint` first. Declined, the
  report writes those changes as "changed, not yet reviewed", never as done
- Committed work is reported by its commit, and a repository with no change set
  has nothing to gate

## The ask

One AskUserQuestion call asks what the invocation has not already said:

- the medium
- what the reader must do: decide, approve, act or know. It shapes the opening
  line
- whether the reader is inside the team or outside it. Outside turns on the
  reviewer's leak check; it changes nothing else

One reader, one voice: the voice writes for someone who was not in the session
and does not know the codebase, teammates included. There is no setting for
what the reader already knows, since the corrections a stand-alone report needs
(define a term before using it, no session history) hold for every reader.

## The core

The report is written once, independent of medium, in the voice:

- the bottom line
- the ask, with its owner
- the findings, each with its evidence and an `as of` date
- what changed
- options and a recommendation, what won't work included
- what is open

The core covers the whole span: every change, finding and open item the
evidence holds, whatever the reader must do. The reader's action picks the
bottom line and the ask; the rest gets a line each under the findings, what
changed or what is open, since a reader deciding one question still needs to
know of a bug the same work found. A claim with no evidence stays out all the
same.

The core is a file in the session's scratch directory, outside every repository
in scope, each claim carrying its evidence pointer: a commit, a diff hunk, a
command's output, a note, the user's words quoted, or a fetched source's URL.
The diff, log and recall output and each fetched source's text it drew on are
saved beside it, with the `git show` of each commit and the text of each
command output and note a claim points to. The reviewer sees no conversation
and runs no command, so what it checks against has to be on disk.

A web source is saved as the page's own text, downloaded with `curl` and made
text with pandoc, never the fetch tool's words: the fetch tool is a model
answering about a page, and its quotes can be wrong. The download stays outside
the evidence, so the reviewer reads text, not raw HTML. Where the download
fails, is not text, has no pandoc to make it text, is a sign-in or bot check,
or lacks the claim's passage,
the fetch tool's word-for-word quote is saved instead, marked on its first line
as quoted by a model; the reviewer lists a claim resting on one as a question,
and the closing reply names its source for the user to open before sending.

## Media

Each medium is one profile under the skill's `references/`, rendering the core:
its length, the markup it allows, what tables and links become, and how it is
read. A render may shorten or reshape a claim, never add one, and keeps every
item the core holds, options and the recommendation included, each at least a
line. A WhatsApp render still over its cap goes as a Markdown file instead,
rendered and reviewed afresh. The reviewer reports an item a render dropped,
and a commit or hunk in the saved evidence the core never mentions. One core
with one
profile per medium, not a template per medium, since the same facts written up
once per medium could disagree.

The Slack and WhatsApp markup below is as of 2026-11-13, from vendor docs:

- Slack, as pasted into the composer: `*bold*`, `_italic_`, `~strike~`, code,
  quotes and lists; no headings or tables. How pasted Markdown links, headings
  and tables convert is not checked
- WhatsApp: `*bold*`, `_italic_`, `~strike~`, inline code, `-` and `1.` lists
  and `>` quotes; no headings, tables or `[text](url)`, and at most 4,096
  characters, the cap its API puts on a message; the app's own cap is not
  checked
- Markdown file
- HTML file, self-contained: CSS inline, no external font or local asset. Where
  pandoc makes it, it runs without its `smart` extension, which turns `...`,
  `--` and straight quotes typographic
- PDF, printed from the HTML by headless Chrome, else weasyprint, each found by
  `command -v` and the macOS application path. With neither, the HTML is
  delivered and the reply says so. The reviewer reads a PDF through the HTML
  it was printed from, since its Grep skips a binary file

No chart: no report the skill was designed from held one. Content steps down
from a table, where the medium has one, to a list, to one sentence with the
figure.

The media are a fixed set in the plugin; a new one is a new profile file.

## Voice

- `plugin/reference/report-voice.md`: the shipped default, generalised from a
  client voice the plugin's author writes in, with no person, client or project
  named, since the plugin is public. Each rule carries a Write and a Not example,
  as the review voice does. The client voice it comes from stays where it is,
  unchanged; the voice a report is written in is this file or the user's own
  `report_voice` file. Left out of it: the source's list of the documents it
  governs and who reads them, its name for the client, and its account of the
  project's own decisions file, since all three are one project's; its
  "em-dashes sparingly", since the typed-punctuation rule below bans them. Its
  lowercase `id` rule is folded into one spelling per term
- Option `report_voice`, an absolute or `~`-prefixed path, default empty,
  meaning the shipped file. Set per owner, as `review_voice` is, so work and
  personal reports can sound different. The report voice is like the review
  voice in this mechanism, a file set per owner with a shipped default, not in
  its style. The pull request format drafts in it too, a PR body being a
  report to a reviewer. A separate option, not `review_voice`
  reused, since the review voice's Conventional Comments labels and its "we"
  for the team's code do not fit a reader outside the team; and not a second
  section in the review voice file, since one path would then hold two voices
  and the skill would have to find its half
- A report reads as typed by the user: its punctuation is what a keyboard
  types. No em or en dash, ellipsis character, arrow, curly quote or other
  typographic character; each is written in its typed form, `...`, `->`, `-`,
  `"`. The rule is the voice file's, shipped and user's alike, and the reviewer
  checks it on every render, since a model drifts back to those characters

## Reviewer

`ele:report-reviewer` reads the core and its evidence files before the user
sees anything, the brief naming each by absolute path:

- each claim backed by its evidence and dated, and every "all" or "none"
  counted
- a research claim checked against the saved source text, never the live page,
  which may have changed since the session read it
- each render's fit to its medium: length, markup and typed punctuation
- no secret, for any reader
- for an outside reader, no internal host, file path, ticket id the reader
  cannot open, or other client's name

Each finding quotes the claim with its evidence or its absence. Findings are
fixed in the core, which is reviewed once more. An unbacked claim is dropped,
never softened. A finding still open after the second review is shown to the
user beside the draft.

As of 2026-11-17, an interactive Claude Code session ran every reviewer launch
in the background, its report waking the session a turn later, while a
headless one waited for it; the interactive Agent tool offered no flag to keep
a launch in the foreground, though one other agent type ran there, so whether
a plugin agent can ask for it is not checked. A turn that ends while its
review runs says so in one line, and that the block follows when the review
returns, so the user starts no second report first: a second command typed
earlier put two reports' blocks in one reply. One report runs at a time, a
pull request body counting as one, so no two are drafted at once: a report
started while an earlier one is in progress, its turn still running or its
review running, does no work and asks to be run again once the earlier one is
delivered, or, arriving mid-turn as the user's own queued request, runs once
a file report is delivered, in the same turn;
after a Slack or WhatsApp block or a pull request body, which must close its
turn, it is named for the user to run next. A report that stopped holds nothing
up, or a rerun after step 2's checkpoint offer would still be refused once that
checkpoint is done; a rerun before then waits for it, as for any checkpoint
the session started over the changes in scope, since its own step 2 would meet
the same unreviewed changes. The user's word to run anyway overrides either
hold. As of
2026-11-17, a command typed while a report's turn waited on a question reached
the session mid-turn, so the rule covers a report still being drafted, not
only one in review.

## Delivery

The skill never sends. Slack and WhatsApp text is the turn's closing reply in a
copyable block: as of 2026-10-26, text before a further tool call in the same
turn did not reliably reach the user, an observation `/ele:review` rests on too
and not made again since. A file is written to a path the user
confirms, defaulting to `~/Downloads/<slug>-<date>.<ext>`.

The skill writes no ele note, since only the user knows whether a report was
sent. The Stop hook exempts it as it does `/ele:recipe`: its own
AskUserQuestion and file write raise no notes ask, and work before it stays
pending. Not a proposal skill like `/ele:wrap` and `/ele:handoff`, since a
proposal clears all the work before it, and a fix or finding the report
describes would then never be asked about.

## Pull request format

The pull request format drafts the body of a pull or merge request for the
branch in the working directory: a Summary, Evidence and Merge Danger, filled
from the branch's diff, the plan ticks it carries and the test and gate runs
the session made. It drafts only: it prints the body and the command that
would open the request, and never runs a forge write. It is one of
`/ele:write-report`'s formats, not a skill of its own, since it shares the
skill's reviewer, voice and one-report-at-a-time rule; its steps live in
`plugin/skills/write-report/references/pull-request.md` and replace the
skill's numbered steps, as one
section of a medium profile could not, since its scope, evidence and delivery
differ from a report's.

- Chosen when a PR or MR body is asked for in words, invoked as
  `pr [<base>]`, or picked as the medium at the ask. Picked at the ask, its
  checkpoint step takes the report's checkpoint outcome for the working
  directory's repository rather than asking again
- The skill is model-invocable for this format alone: its description asks
  for a run when a PR or MR body is asked for and leaves any other report to
  the user's typed command, and a model-started run for anything else says a
  report runs from the typed command, and stops. Asking for a PR description in plain words is the common case,
  and the format writes nothing the user has not seen; a report stays typed.
  Not `disable-model-invocation`, which would end the plain-words case
- Its evidence is ele's: `ele checkpoint base`, `ele checkpoint check`, plan
  tick lines and the `report_voice` option

### Scope

- The range is `<base>..HEAD`, `<base>` the argument, else the merge-base
  with `origin/HEAD`, else, with no `origin/HEAD`, `ele checkpoint base`; plus
  the working tree's changes where `git status --porcelain` lists any
- The default branch comes before `ele checkpoint base` because a request
  targets it: a branch pushed with `-u` is its own upstream, so
  `ele checkpoint base`'s merge-base is HEAD there and every pushed commit
  would drop out of the body
- A range with no commit and a clean tree has nothing to describe: the format
  says so, naming the base, and stops
- Not doing: commit messages: `/ele:checkpoint`'s step 9 already prints a
  subject

### Checkpoint

- Uncommitted changes get `ele checkpoint check`, run only where status lists
  something, since it exits 1 alike for unreviewed changes and for none. Exit
  1 offers `/ele:checkpoint`; declined, Evidence calls those changes "changed,
  not yet reviewed"
- Committed work is not gated, as for a report: the user's rules checkpoint
  before every commit, no ele command says whether a commit was checkpointed,
  and offering a branch checkpoint when the session holds no review of the
  commits would fire on nearly every run after the work's own. The body calls
  a commit reviewed only where a plan tick line in the range or the session
  shows a review of it

### Evidence

Saved into the skill's scratch directory, one file per piece: the range's diff
and log, the working tree's diff with new files, the diff of
`.documentation/plans/` whose added ticks say what the range asserts done, each
test or gate run the session made, the checkpoint check's result, a review of
a commit the conversation shows, and the steps a pull or merge request's CI
runs, release and scheduled jobs left out. A claim with no file is left out
of the body. The CI file is written wherever a CI config exists, saying so
where no job qualifies, so the reviewer can hold a "Left to CI" line against
it.

- The Gate line names the last gate run over the range at the commit it ran
  at, "with uncommitted changes" where the tree held some, or says "Gate: not
  run in this session", or, where a later edit made every run stale, "Gate:
  not run since <path> changed"
- The "Left to CI" line names the steps `.github/workflows/` or
  `.gitlab-ci.yml` runs that the session's gate left out, since a green local
  gate is not a green CI. Not "Not run in CI", which reads as steps CI skips.
  No CI config, or no gate run, no line

### Body

- Summary: short prose for a reviewer who knows the codebase but not the
  session, and the least visual that shows the change: pseudocode for a rule,
  a call tree, a file tree, a Mermaid sequence diagram, a `diff` of a shape the
  reviewer knows, or the new block itself. One visual is the norm and two the
  most. Guidance the format follows, not a check
- Evidence: before and after, a screenshot where the change is seen and the
  session took one, else the test that failed and now passes; then the Gate
  and "Left to CI" lines
- Merge Danger: Door, two-way when a revert restores the old behaviour and
  one-way when it cannot, and Blast Radius, the widest reach the diff supports
- The repository's `GLOSSARY.md`, where one exists, gives the names the body
  uses
- The voice is `report_voice`'s file, else `plugin/reference/report-voice.md`.
  No `pr_voice` option: a PR body is a report to a reviewer, and an option
  costs config, tests and docs rows
- No "Generated with Claude Code" line, overriding Claude Code's PR
  attribution: the body goes to the reviewer as the user's text
- Not doing: a medium profile rendered from the core. A body's sections are
  fixed and read by a reviewer of the code, not the reader the core is
  written for

### Review

- `ele:report-reviewer` reads the body and the evidence files before the user
  sees the draft, briefed with `plugin/skills/write-report/reviewers/pr.md`:
  each claim backed, the Gate and "Left to CI" lines against the gate run
  files and `ci.txt`, no commit called reviewed without a plan tick or
  `reviews.txt` line, every behaviour change in the range covered, a Door and
  Blast Radius the diffs support, no footer, no secret, no typed punctuation.
  The reviewer file keeps its base name, `pr.md`: internal/transcript
  `reviewerFile` records a launch's reviewer by base name, so recorded
  launches of `pr.md` keep counting as this reviewer's
- The format saves what the reviewer cannot see, since it sees no
  conversation: each gate run with the tree's state when it ran and the
  range's paths edited after it, the checkpoint check's result and the
  offer's outcome in `checkpoint.txt`, and in `reviews.txt` a review of a
  commit the conversation shows
- Findings are fixed in the body, which is reviewed once more; an unbacked
  claim is dropped, never softened, and one still open after the second
  review is shown beside the draft, as for a report
- A reviewer Question, a claim its evidence leaves open, is shown beside the
  draft and not acted on: an edit after the last review would reach the user
  unreviewed, so an edit made anyway is reviewed once more, and what that
  review finds is shown, not fixed

### Delivery

- The closing reply holds the body in a fence of `~` longer than any `~` run
  inside it, so its own code blocks survive a copy, and the body file holds it
  unfenced. It closes its turn, as a Slack block does
- The forge comes from `remote.origin.url`: `gh pr create --body-file` for
  GitHub, `glab mr create --description-file` for GitLab, the file's path alone
  for any other. The command is printed, never run: every tracker write is the
  user's to authorise
- The create command opens a request only from a pushed branch other than the
  target, so the format reads the branch, `origin/HEAD` and the upstream, each
  read printing nothing rather than failing where there is none, and prints
  above it what the user runs first, in order: `git switch -c` on the default
  branch or a detached HEAD, before any commit, since the switch carries
  uncommitted changes and a commit first would land on the default branch; a
  line to commit uncommitted changes through `/ele:checkpoint`, since a
  request opened before the commit lacks them; then `git push -u origin` after
  a switch or where the branch has no upstream of its own, another branch's or
  a gone one included, else `git push` where there is anything to push. It
  runs none: git writes are the user's
- Not doing: updating the body of an already open PR or MR: drafting the
  first body is the need shown
- Not doing: a host rule for a self-hosted GitLab whose host lacks `gitlab`:
  such a user still gets the body file's path, and a host test means reading
  `glab`'s config

### Attribution

Adapted from the `pr` skill of Matt Pocock's mattpocock-skills 1.3.1, under
MIT. The notice travels in `plugin/skills/write-report/references/CREDITS.md`,
since the skill lint allows no other file at the skill's top level, the same
way internal/ticket's difflib carries its PSF licence beside it. The Summary
visuals menu is written fresh, not adapted: the source's `CREDITS.md` credits
its menu to Dex Horthy's `show-me` skill, whose licence was not checked.

## In the plugin

- `plugin/skills/write-report/SKILL.md`, its profiles under `references/`,
  the pull request format's `references/pull-request.md` and
  `references/CREDITS.md`
- `plugin/agents/report-reviewer.md`, `ele:report-reviewer`: one thin agent
  `/ele:write-report` launches for a report and for a pull request body, each
  briefing it with a reviewer file of its own, on sonnet, with Glob, Grep and
  Read only. It reads fetched web text and diff evidence, commit messages and
  changed files included, so text written to steer it could reach it; with no
  tool that runs a command, nothing it is steered to can run, as with
  `ele:review-reader`. Not Bash limited in prose to read-only git and
  `wc -m`: that limit is a request nothing enforces, and an injected page could
  run any command through it. `/ele:write-report` saves the `git show` of each
  commit a claim points to beside the evidence, and gives each render's
  character count in the brief; the pull request format saves the range's
  diff and log. The reviewer files are
  `plugin/skills/write-report/reviewers/report.md` and
  `plugin/skills/write-report/reviewers/pr.md`
- `plugin/reference/report-voice.md`, the shipped voice
- A docs page of its own, `docs/reports.md`, as `/ele:review` has
- The eval case `plugin/evals/write-report-whatsapp`: a WhatsApp report of one
  committed change, graded on the reviewer's launch and on the reply's `text`
  block alone, which must hold the change's figure and stay within the medium.
  The session reads its evidence through git; as of 2026-11-17 (claude
  2.1.311) the sandbox's macOS `/usr/bin/git` shim fails on its xcrun cache,
  and the case has passed only where another git is installed
- The eval case `plugin/evals/write-report-pr`: a branch one commit ahead of
  a GitHub `origin/main`, a PR description asked for in plain words, graded
  on the trace (the skill loaded, the reviewer launched, no `gh pr create` or
  `glab mr create` run however invoked) and on the reply's `~~~` block, which
  must hold the three sections, a `Gate:` line, Door and Blast Radius, and no
  "Generated with Claude Code"
- Not doing: Microsoft Teams and email as media. Neither was among the media
  the skill was designed from
- Not doing: charts in HTML and PDF. No report the skill was designed from held
  one
- Not doing: media the user adds from a folder of their own. One profile file
  in the plugin is enough per medium
- Not doing: sending a report, or recording that one was sent. The skill
  drafts, the user sends
- Not doing: a setting for what the reader already knows. One stand-alone voice
  covers every reader
