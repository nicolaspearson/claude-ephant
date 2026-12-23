# Credits

`/ele:diagnose` adapts the `diagnosing-bugs` skill of Matt Pocock's
mattpocock-skills, at commit 4cf254e,
`skills/engineering/diagnosing-bugs/SKILL.md`: the glossary and ADR read, the
redaction rule, the feedback loop before any hypothesis with its ways to build
one and its completion criterion, reproducing and minimising, three to five
ranked falsifiable hypotheses, one-variable probes under a tagged prefix, the
performance baseline, the regression test at a correct seam with a missing
seam as the finding, the cleanup, and, from its script, signing in left to
the user. ele drops the source's
`hitl-loop.template.sh`, which needs an interactive terminal, and asks a
human-only step through the question tool instead; bisects over commits
exported to the scratchpad in place of `git bisect run`, so git stays
read-only; drops the ask for temporary production instrumentation where no
loop can be built; and writes no commit or pull request text, which the
checkpoint owns. The explorer, the premise attack, the stand-in check of a
loop against what only the user sees, the hypotheses file each code-changing
probe cites, the question that shows the ranked list, each probe's id and
prediction carried in its own call, the restore of every probe's change and
of a mutation that forced a red, the three endings, the closing reply quoting
the file and the checkpoint are ele's own.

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
