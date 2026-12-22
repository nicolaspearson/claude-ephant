# Writing for agents

How to write a file an agent reads: a skill, an agent file, a slash command, a
`CLAUDE.md` or an `AGENTS.md`, a reference file a pointer reaches. A model does not produce the
same output each run; a well-written file makes it take the same steps each
run. ele's skills point here when they write or judge such a file.

## Context pointers

A context pointer is a line always in context that names material outside it
and says when to reach for it: a skill's `description`, a `CLAUDE.md` line
naming a file. The pointer's wording, not the material behind it, decides
whether the agent reaches it. When material the agent must have is missed,
sharpen the pointer first; move the material inline only when sharpening does
not work.

A pointer says what the material is and lists each case that should reach it:

- The leading word comes first, where it does the triggering
- One trigger per case: synonyms naming one case are that case written twice
- Only as much of what the material is as choosing to reach it needs; the
  material says the rest

## The two loads

Each file and pointer spends one of two budgets:

- **Context load**: what sits in the agent's context every turn, a skill
  description or a `CLAUDE.md` line, paid in tokens and attention whether or
  not it fires
- **Cognitive load**: what the user must know, which files exist and when to
  reach for each. Spend it where the user's judgement is wanted, and nowhere
  else

Material behind a pointer costs context load only for the pointer's line.

## The ladder

A file holds steps, what the agent does in order, and reference, the rules and
facts it consults. Each piece sits on one rung:

1. **In-file step**: the sequence the agent runs
2. **In-file reference**: rules beside the steps, read when needed. A flat list
   of peer rules is a fine shape
3. **Disclosed reference**: a separate file a pointer reaches, loaded only when
   the pointer fires, beside the file or anywhere another file can name

Keep in the file what every case needs; disclose what only some cases reach.
Reference left in the file that only some cases need buries the steps, and
whether the agent attends to a buried step becomes chance.

## A completion criterion for every step

Each step ends on a condition saying it is done: in an ele skill, a `Done when`
line naming what is observable once it is done; in a recipe, whose steps are
commands that each show their own result, its last line saying what is
observable once the whole procedure is done.

- **Clear**: the agent can tell done from not done. A vague one, "once
  understood", lets the agent stop early, pulled by the steps still ahead.
  Sharpen the condition first. Hide the later steps only when the condition
  cannot be sharpened and the rush is seen, and only behind a real context
  boundary, a subagent or a hand-off
- **Demanding**: "every changed model accounted for" drives the digging that
  "list the changes" does not. A list of rules carries the same bar as a
  sequence of steps: "every rule applied"

The strongest condition is both checkable and exhaustive.

## Leading words

A leading word is a short word the model already knows well that anchors a
whole behaviour: _tight_ for a fast, deterministic loop, _red_ for a check
that fails on the bug. Repeated as a word, never re-explained as a sentence, it
recruits what the model already holds, in the fewest tokens. In a pointer the
same word, used in the user's prompts, the docs and the code, makes the
material easier to reach. Reach for an existing word before coining one: a
coined word recruits nothing and must be defined.

Look for the passage a leading word retires: a triad spelled out at three
sites, a pointer spending a sentence on one idea.

## Stating the positive

Say what to do: "write one-line comments". Naming the behaviour to avoid puts
it in context and makes it likelier. A prohibition earns its place only as a
hard limit with no positive wording, and even then it sits beside the positive
target.

## One source of truth

Each meaning lives in one place, so changing a behaviour is one edit. A copy
costs tokens, drifts from the original, and ranks the meaning higher on the
ladder than it is. A leading word repeats a word on purpose; a copy repeats a
meaning by accident.

## Sentences that change nothing

Read each sentence and ask whether the model would act differently without it.
One stating what the model already does by default costs load and says
nothing: delete the whole sentence rather than trim it. Whether a sentence
changes anything is a claim about the model, settled by running the file, not
by argument. A word too weak to move the default, _be thorough_, is the same
fault: the fix is a stronger word, _relentless_.

## Credit

Adapted from the `writing-for-agents` skill of Matt Pocock's mattpocock-skills
at commit 4cf254e, `skills/productivity/writing-for-agents/SKILL.md`: its
context pointers, two loads, information hierarchy, completion criteria,
leading words, negation, single source of truth and no-ops. Changed for ele:
its splitting, co-location, sprawl, environment-as-cache, relevance and
sediment parts and its `SKILL-MECHANICS.md` are left out; a completion
criterion is an ele skill's `Done when` line, or a recipe's last line; and a
reviewer applies it as a judgement call naming its evidence, not as a
convention.

mattpocock-skills is released under this licence:

```text
MIT License

Copyright (c) 2026 Matt Pocock

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```
