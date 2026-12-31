# Reports

`/ele:write-report` drafts one report of what a session researched, changed and
found, for one reader outside it: a client, a stakeholder or a teammate. It asks
where the report is going, shapes it to what that medium can carry, and has
every claim checked against the session's evidence before you see it. It sends
nothing: Slack and WhatsApp text comes back ready to paste, and a file is
written where you say.

```text
/ele:write-report [medium] [for whom] [what they must do] [since when]
/ele:write-report pr [<base>]
```

A report runs only when you type it. Say as much as you like when you do; it
asks for the rest in one question, where you can also pick a
[pull request body](#pull-request-bodies) as the medium. A pull request body is
the exception: Claude starts it when you ask for a PR or MR description.

## A run

1. **Checks the code it will describe.** In each repository the session
   touched, uncommitted changes no checkpoint covers are offered
   to `/ele:checkpoint` first. Decline, and the report calls them "changed, not
   yet reviewed", never done
2. **Asks** what the invocation did not say: the medium, what the reader must
   do (decide, approve, act or know), and whether they are inside your team or
   outside it. A pull request body picked as the medium asks nothing more and
   goes on as [Pull request bodies](#pull-request-bodies) says
3. **Saves the evidence** into the session scratchpad: each commit a claim
   points to, the diff with new files included, each command output and note
   it rests on, and the text of each web page it cites, downloaded again. A
   page it cannot download as text, such as one behind a sign-in or drawn by
   script, gets the fetch tool's quotes instead, marked as a model's, and the
   closing reply names it for you to open before you send
4. **Writes the core** once, in your report voice: the bottom line, the ask
   with its owner, the findings each with its evidence and date, what changed,
   the options with a recommendation, and what is open. It covers everything
   the session found, whatever the reader must do: their action picks the
   opening and the ask, and the rest gets a line each. A claim with no evidence
   is left out
5. **Renders** it for the medium:

   | Medium   | What it carries                                                                     |
   | -------- | ----------------------------------------------------------------------------------- |
   | Slack    | Every item, a line each; bold lines for headings, lists for tables, bare links      |
   | WhatsApp | At most 4,096 characters, else a Markdown file; bold headings, lists, bare links    |
   | Markdown | The whole core: headings, tables, links                                             |
   | HTML     | The Markdown, in one self-contained file: styles inline, nothing fetched when open |
   | PDF      | The HTML, printed by Chrome or `weasyprint`                                         |

   No charts. Punctuation is what a keyboard types: `-`, `...`, `->` and
   straight quotes
6. **Reviews** the draft before you see it. A reviewer with Read, Grep and Glob
   only, so a web page written to steer it cannot run anything, checks each
   claim against the saved evidence, each render against its medium, and
   for an outside reader that no internal host, path, ticket or other client's
   name gets through. A secret is cut whoever the reader. Findings are fixed and
   the draft reviewed once more; an unbacked claim is dropped, never softened,
   and one still open is shown to you beside the draft. The review may run in
   the background: a turn that ends while it runs says so, and the block
   follows on its own when the review returns. One report runs at a time, a
   pull request body counting as one: the first carries on, and a report you
   start while it is still being drafted starts by itself once a first file
   report is written, or is named for you to run next under a first Slack or
   WhatsApp block or pull request body; one you start after its turn has ended,
   while its review runs, asks you to run it again. A report that stopped for
   a checkpoint goes ahead when you run it again once that checkpoint is
   done; run while any checkpoint over the same changes is still going, it
   says it waits. Tell it to run anyway and it does
7. **Delivers** it. Slack and WhatsApp text is the closing reply, in a block to
   copy. A file goes to the path you confirm, by default
   `~/Downloads/<slug>-<date>.<ext>`, and a PDF is opened for you

## Reports in your voice

The shipped voice writes as one person to a reader who was not there: the
current state with no session history, the assumption inside each question so
yes is enough, every figure dated, and limits stated plainly. Point
`report_voice` at your own, per owner if your clients and your teammates should
hear different voices; see [Options](data-and-privacy.md#options). The same
file is the voice of [pull request bodies](#pull-request-bodies).

## Pull request bodies

Asked for a PR or MR description, or typed as `/ele:write-report pr [<base>]`,
it drafts the body of a pull or merge request for the branch you are on: what
changed, the evidence that it works, and what a merge risks. It fills each
from what the session holds, the branch's diff, the plan items it ticks and
the tests and gate you ran, and leaves out any claim it has no evidence for.
It opens nothing: you get the body and the command to open the request
yourself. With no `<base>` it describes the branch since it left your default
branch, `origin/HEAD`.

1. **Checks the code it will describe.** Uncommitted changes no checkpoint
   covers are offered to `/ele:checkpoint` first. Decline, and the body calls
   them "changed, not yet reviewed". Committed work is taken as committed: the
   body calls a commit reviewed only where a plan tick or the session shows
   the review
2. **Saves the evidence** into the session scratchpad: the branch's diff and
   log, the plan ticks it adds, each test and gate run the session made, what
   the checkpoint check found and any review the session made, and the steps
   your CI config runs
3. **Writes the body** in your report voice, with the names your repository's
   `GLOSSARY.md` uses where it has one:

   | Section      | What it holds                                                                                                           |
   | ------------ | ----------------------------------------------------------------------------------------------------------------------- |
   | Summary      | What changed and why, with one small picture of it: a call tree, a file tree, a diagram or a short diff                 |
   | Evidence     | Before and after, a `Gate:` line for the last gate run and the commit it ran at, and "Left to CI" for steps only CI runs |
   | Merge Danger | Door, one-way or two-way, and Blast Radius, how far a bad merge reaches                                                 |

4. **Reviews** the draft before you see it, with the same Read, Grep and Glob
   reviewer, so a commit message written to steer it cannot run anything. It
   checks each claim against the saved evidence: the `Gate:` and "Left to CI"
   lines against the runs and your CI config, any commit called reviewed, and
   that the Summary covers every change. Findings are fixed and the draft
   reviewed once more; an unbacked claim is dropped, never softened, and one
   still open is shown to you beside the draft, as is
   any question the reviewer leaves for you to settle
5. **Hands it over.** The closing reply holds the body in a `~~~` block to
   copy, and `gh pr create --body-file <file>` for a GitHub remote or
   `glab mr create --description-file <file>` for a GitLab one. Where the
   branch is your default branch or a detached HEAD, has no upstream of its
   own, has unpushed commits or uncommitted changes the body describes, what
   you need first is printed above it in order: `git switch -c`, a reminder to
   commit, then `git push`; it runs none of them

The body carries no "Generated with Claude Code" line.

The pull request format is adapted from the `pr` skill of Matt Pocock's
[mattpocock-skills](https://github.com/mattpocock/skills), under the MIT
licence; the notice is in the skill's `references/CREDITS.md`.

## What it leaves behind

The core or the body, the saved evidence and the renders stay in the session
scratchpad until it goes. Nothing is written to ele's data, and no note is kept: only you
know whether the report was sent. A report raises no notes ask of its own, but
work the session did before it still does.

To build HTML it needs `pandoc`; without it the HTML is written by hand. A PDF
needs Chrome or `weasyprint`; with neither, you get the HTML and are told why.
