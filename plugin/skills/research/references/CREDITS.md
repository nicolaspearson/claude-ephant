# Credits

`/ele:research` adapts the `research` skill of Matt Pocock's
mattpocock-skills, at commit 4cf254e,
`skills/engineering/research/SKILL.md`: a background agent that answers a
question from primary sources, following each claim to the source that owns
it, and one Markdown file with each claim's source, kept where the repository
keeps such notes or a place chosen and named; and, from its documentation,
`docs/engineering/research.md`, research as facts with a shelf life against
grilling's decisions. ele launches its own
`ele:researcher`, which has no shell, no file writes and no agent launches,
in place of an untyped background agent, which the source's documentation
records launching itself again; has the session write the file from the
agent's report; stops where that agent is not listed rather than launch
another; looks for the place in a fixed order before choosing one; and adds
the `No source reached.`, failed-run and Not confirmed handling and the index
line.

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
