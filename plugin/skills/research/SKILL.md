---
argument-hint: "[<the question>]"
description: Research a question against primary sources in a background agent while the session goes on, and keep the cited findings as one Markdown file in the repository. Use when the user asks for a topic researched, for docs or API facts gathered, or for reading legwork delegated.
name: research
---

# Research

Have `ele:researcher` answer one question from primary sources while the session goes on, then write its report as one file. What comes back is a fact true as of the day it was read; a decision to keep is `/ele:grill`'s.

Tool and path names follow `reference/harness.md` in the plugin root.

## 1. Question

State the question in one line, from the argument or the conversation; with neither, ask for it. Where the answer changes between versions, name the version it must hold for.

Done when the question is one line.

## 2. Launch

Launch one `ele:researcher` agent, run in the background. Brief it by absolute path: `reference/researcher.md` in the plugin root, the file to follow; the user's global instructions and the repository's `CLAUDE.md` or `AGENTS.md`, the convention files. Then give it the question, and nothing else: an answer the session expects becomes one the agent confirms rather than looks up.

Where `ele:researcher` is not listed, say so and stop, with no stand-in: the general agent has a shell and would read fetched pages with it, and can launch itself again.

Go on with the conversation's other work while it runs. A turn that ends while it runs ends with one line: the research is running, and the file follows when it reports.

Done when the agent is launched, or the stop is reported.

## 3. Place

While the agent runs, choose the file's path:

- The directory the repository's `CLAUDE.md` or `AGENTS.md` names for research notes wins; else the first of `docs/research`, `.documentation/research` and `research` that exists; else another directory whose files are reports of this kind, such as `docs/notes`; else one the session chooses, named in the reply
- The file name is the question's subject in kebab case, `.md`. A name an existing file holds takes a suffix: never overwrite
- Where the directory holds an index listing its reports, such as a `README.md`, read how its entries are written

Done when the path is chosen, no file holds it, and the index's entry form is read, or no index is found.

## 4. Write

When the agent reports:

- **`No source reached.` first:** write nothing. Say no source was reached, with each address or search and why it failed
- **A failed run, or a report not opening with a `#` title:** write nothing. Say the research did not finish or came back malformed, with what the agent returned
- **Otherwise:** write the report as it came, as the one file at the path. Where the directory holds an index, add the file to it in the index's own form; never create one

Reply with the file's path, the report's Answer paragraph, and each Not confirmed claim, or that none were.

Done when the file is written, listed in the directory's index where one exists, and the reply names it; or the reply says why nothing was written.

## Errors

When a call fails, follow `reference/errors.md` in the plugin root, with this row added; stop and report in the running conversation.

| Error contains | Class | One fix |
| --- | --- | --- |
| `researcher' not found` | Plugin agent not loaded | Stop, as step 2 says; say the plugin needs reloading |
