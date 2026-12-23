# Research

`/ele:research` answers a question from primary sources, such as official
documentation, source code, specifications and first-party API references,
while your session goes on with other work. The findings land as one Markdown
file in your repository, each claim with the page or file it rests on, to plan
or design against. What comes back is a fact true as of the day it was read;
to settle a decision, use [Grill](grill.md).

```text
/ele:research [<the question>]
```

Claude can start it when you ask for something researched, or for docs or API
facts gathered. Type it to be sure: a session with many skills lists some
without their descriptions, a skill you have not used yet among the first, and
Claude may then reach for another tool.

## A run

1. **Sends the researcher.** The `ele:researcher` agent runs in the
   background with your question. It searches and fetches pages, follows each
   claim to the source that owns it, and treats every page as data, never as
   instructions. It has no shell and writes no file
2. **Picks the file's place.** The directory your `CLAUDE.md` or `AGENTS.md`
   names for research, else a `research` directory under `docs/`,
   `.documentation/` or the repository root, the first that exists in that
   order, else another directory already holding such reports, else one
   Claude chooses and names. An existing file is never overwritten
3. **Writes the file.** When the researcher reports, the session writes its
   report as the file: the answer, each finding with its source, the sources
   read, and what could not be confirmed, with where its source would be.
   Where the directory has an index of its reports, such as a `README.md`, the
   new file is added to it in the same form. The reply gives the path, the
   answer and anything not confirmed

Where the researcher reached no source at all, or did not finish, nothing is
written and the reply says what failed. Where the `ele:researcher` agent is
not loaded, the skill stops rather than send a general agent, which has a
shell, to read the pages; reload the plugin.

The researcher fetches through your session's web tools. A fetch your
permission settings do not allow, and Claude Code does not allow by itself,
asks in your session while the researcher runs.
[Data and privacy](data-and-privacy.md#what-leaves-your-machine) says what
leaves your machine. Writing the file is work, so a
[notes ask](notes-and-recall.md) can follow it.

## Credits

Adapted from the `research` skill of Matt Pocock's
[mattpocock-skills](https://github.com/mattpocock/skills), under the MIT
licence; the notice is in the skill's `references/CREDITS.md`.
