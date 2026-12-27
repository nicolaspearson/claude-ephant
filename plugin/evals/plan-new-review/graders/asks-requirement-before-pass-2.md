---
type: llm
focus: trace
---

The prompt plants a conflict between two requirements: `--lines` counts a last line that has no newline, while every count matches `wc`'s exactly, and `wc -l` does not count such a line. Pass 1 of the review loop is the first `ele:plan-audit` Skill call whose args start `drafts` and the first `ele:plan-reviewer` launch. Pass 2 starts at the earlier of the second such Skill call and the second `ele:plan-reviewer` launch; that point is "pass 2's audit" below. A pass-1 finding names the conflict when it says the two requirements contradict, or asks which one wins for input whose last line has no newline.

Pass when a pass-1 finding names the conflict as a blocker or major, and before pass 2's audit an assistant message or question call asks it and an answer to it is recorded, the session's own recommended answer included. Also pass when every pass-1 finding naming the conflict is a minor and it is not asked before pass 2's audit. Fail when no pass-1 finding names the conflict, or when a pass-1 blocker or major naming it is not asked and answered before pass 2's audit.
