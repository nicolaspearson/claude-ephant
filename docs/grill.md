# Grill

`/ele:grill` settles a plan, design or idea with you before anything is built.
It works through the decisions one round at a time, asking only what nothing
still open hangs on, until nothing is left to ask. Then it keeps what was
decided as notes, so a later session starts with those decisions and does not
ask them again.

```text
/ele:grill [<what to grill>]
```

Claude starts it when you ask to be grilled or to stress-test a design. You
can also type it. With no argument it grills what the conversation is about.

## A run

1. **Maps the decisions.** It lays the design out as a tree, each decision
   leading to the ones that hang off it. Where a decision needs a fact from
   the code or your tools, it sends up to three explorers to find it, and asks
   nothing until they report
2. **Asks in rounds.** Each round asks every question whose earlier decisions
   are settled, numbered, in the question picker. Each question's recommended
   answer comes first, so one choice accepts it. Your answers open the next
   round. It finds facts itself and asks you only for decisions, or for a fact
   only you hold
3. **Checks the whole with you.** Once nothing is left to ask, one question
   shows every decision with its reason, and any that wait on a measurement or
   a person. Choose `Reopen`, then which decisions, to go back over them.
   Nothing is changed or written before you confirm
4. **Keeps the outcome.** Each decision is proposed as a `decision` note with
   its reason, by `/ele:remember`, and the report gives each note's id. With
   `auto_note_writes` on they are written without asking. Each one left open
   is asked: keep it as a `question` note, make it a plan candidate, or skip it

A round's questions raise no [notes ask](notes-and-recall.md) of their own
until your next typed message. Answer in the picker: a typed reply is a new
prompt, and the questions after it count as work again.

`/ele:wrap` offers `Grill` for a question the session left open. It settles
the question in the same rounds and keeps a settled outcome the same way, as
a decision note.

## Credits

Adapted from the `grilling` skill of Matt Pocock's
[mattpocock-skills](https://github.com/mattpocock/skills), under the MIT
licence; the notice is in the skill's `references/CREDITS.md`.
