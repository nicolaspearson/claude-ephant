# Review

`/ele:review` reviews someone else's merge request or pull request, or your own
branch before you open one, with the same reviewers `/ele:checkpoint` uses. It
shows the major findings first, and you choose for each whether it goes into the
review, comes out as Markdown to post yourself, or is skipped. It changes
nothing in your clone and commits nothing; uncommitted work is checkpoint's.

`/ele:review` is experimental: it is still being built.

```text
/ele:review <!123 | #123 | MR or PR URL | branch | commit> [spec:<issue, URL or path>]
```

Run it from a clone of the change's project. It needs `glab` for GitLab or `gh`
for GitHub, logged in. It runs only when you type it, since it posts under your
name.

## A run

1. **Reads** the change: the diff, the description and discussions, the head
   pipeline, and the issue the description closes, or the spec you pass. HTML
   comments, hidden markup and invisible characters are stripped first. A closed
   or merged MR is refused unless you say to review it anyway
2. **Reviews** a copy of the head tree, extracted into the session scratchpad,
   never your clone. A bugs reviewer and a conventions reviewer, from
   checkpoint's own files, run in parallel, the conventions one running its
   Conventions pass only, and a spec reviewer when there is a spec. Their only
   tools are Read, Grep and Glob, pointed at the copy: none can run a command,
   so none runs the change's code
3. **Filters** what they find: anything not on the change's lines, already
   raised in a discussion or reported by a failing job is dropped and counted.
   What is left is classified as a blocker, a defect, a question or minor, and
   each blocker, defect and question is traced through the code before you see
   it
4. **Walks through** the findings: a table first, then one question each, the
   comment shown word for word. Everything it shows you is in its questions, so
   you click through rather than type. **Add** holds it for the drafts sent at the end,
   **Raw Markdown** shows its file, line and kind, a permalink when the commit
   is on the remote, and the comment in a box ready to copy, or prints it as
   plain text if you pick **Print it**, after which any reply goes on. **Learn
   more** shows the trace, and **Skip** drops it. Typing your own answer
   redrafts it. Then a second list: the minor findings and what the reviewers
   raised as questions, one line each, for you to pick any worth taking
   further: each is checked against the code before it is drafted, and those
   that hold are shown in a table and asked like the others. Last, for a merge
   request, the merge state: failing jobs, discussions blocking the merge, and
   whether the head moved since the review
5. **Leaves drafts**, never publishing: after one last question listing in
   full what you added, it sends them as GitLab draft notes or one GitHub
   pending review, seen only by you until you submit the review on the forge.
   A pending review you already hold on GitHub blocks a second one: the summary
   says so up front, and while you hold it the last question offers **Check
   again**, for after you submit or delete it. On GitLab, your own drafts stay
   as they are and go out with these when you submit. It sets no approval: do
   that on the forge. Ask for more afterwards and anything you add is sent as a
   further draft on GitLab, while on GitHub, once your pending review from this
   run is sent, you get it as Raw Markdown to paste into it, since GitHub holds
   one pending review per person; ask for a change to a draft it sent and, on
   GitLab, it updates that draft in place, or gives the new text as Raw Markdown
   if you have already submitted it, while on GitHub it gives Raw Markdown

On your own branch, or a commit, Add is offered only when an open MR's head is
the exact commit reviewed; otherwise you get Raw Markdown and Skip.

## Comments in your voice

Each comment opens with a [Conventional Comments](https://conventionalcomments.org/)
label, `issue (blocking, <kind>):` for a blocker, `issue (non-blocking, <kind>):`
for a defect, `question:` for a question, and `suggestion (non-blocking,
<kind>):` or `nitpick (non-blocking, <kind>):` for a minor one, the kind being
bug, convention, security, spec or test. A comment with a concrete fix carries
it as code placed where it goes: a `suggestion` block when it replaces the
commented lines whole, otherwise a `diff` whose unchanged lines show where each
change lands. The fix is proposed, not compiled. Each comment is worded from a
voice file. The
shipped one proposes rather than instructs, gives the input and the wrong output
rather than "might break", and says what it could not check. Point
`review_voice` at your own, per owner if your work and personal reviews should
sound different; see [Options](data-and-privacy.md#options).

## What reviews found

Each run is logged with the checkpoints once you say you want nothing more
from it, so follow-ups count too. Ask for more in a later message and the run
is logged again; stats count each finding once, from the later line.
`/ele:checkpoint-stats` reports reviews in their own section: how often you
skipped each reviewer's findings, how many the filter dropped, and how many
anchored comments each forge kept, moved, refused or gave no position back for.
