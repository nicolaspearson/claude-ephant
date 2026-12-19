# Plan item

Each item here is one `SKILL.md` §7 read from the plan file; § numbers below
are `checkpoint/SKILL.md`'s. A pickup's batch holds several, each judged here
on its own: one item's tick never rests on another's work, and an acceptance or
ruling the user gave counts only for the item and the question it answered.
Each item's tick or progress line is a question of its own, a batch's asked
together, in as many calls as the question tool's four-question limit needs.

An item already ticked, by an earlier change or by hand: propose no line. Where
this change holds the tick, it is a held tick: §8 re-reviews it, even with
every fingerprint unmoved, against the commits holding its work, named in its
line, or this change's diff where none is committed. A tick already committed
is outside the change: name it in §10's Plan entry.

Otherwise, judge the item against its own text, not the change's intent. Every
requirement it names met, any real-session test among them, no spec finding confirmed under
§5 left unfixed, and every check §2 listed green under §6: the change completes
it. Propose the tick, with one line under it saying what was asserted and at
which boundary, `<name>` being the item's kebab name, or for a commit a batch's
items share, the first of those items' names. The line names the commit
that will carry it, not made yet, so no sha; in branch scope, name the shas of
the commits already holding the work too:

```markdown
- [x] <item>
  - asserted in the <name> commit: <what was observed, at which boundary>
```

The closing action, which deletes the plan, takes no tick line.

Anything short of that: propose a dated progress line under the item instead,
`as of <date>: <what is done>` and `next: <what is left>`. Code that exists but
whose behaviour nobody has observed gets a progress line, not a tick.

Neither line cites ele data: a note id, a session id or prefix, or an `ele show`
of one resolves only in its author's data directory. Say what was observed, not
where; a session's evidence is described, never pointed at.

Write it on approval, then run `(cd <root> && ele plan check <path>)` and any
CI check reading `.documentation/` over the plan file; a warning or failure on
the written line is a finding. The plan file joins the change list, and the
write counts as a fix for §8, which re-reviews it: a tick line is the claim a
closure rests on, and its author does not review it.
