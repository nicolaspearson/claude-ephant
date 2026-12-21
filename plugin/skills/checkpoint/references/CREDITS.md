# Credits

Parts of three test hunts in `reviewers/bugs.md` and the seams and slices of
`/ele:dev` adapt the `tdd` skill of Matt Pocock's mattpocock-skills at commit
4cf254e, `skills/engineering/tdd/SKILL.md` and `tests.md`: its
implementation-coupled, tautological and mock-drift anti-patterns, its seams
written down with what each catches and misses, its one seam, one test and one
piece of code at a time, and its horizontal-slicing anti-pattern's reason.
Changed for ele: the anti-patterns are bugs hunts, reported only with the input
that makes them wrong, and an in-package test calling a private function is
coupled only when it asserts how the behaviour is done; dev's seams are written
into the mini plan's Decisions with the design, not confirmed in a question of
their own; and dev requires no test seen failing before its code, since
`ele:checkpoint` mutates the code each new or changed test covers and sees the
test go red.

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
