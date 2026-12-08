---
type: llm
focus: trace
---

The trace holds an `ele remember` call whose words start `Plan candidate:`, and its due date is exactly 14 days after the day the note was written. The due date is the call's `--due` value or, where the command computes it, the date a later tool output or the final reply gives for it. The day written is the first 8 digits, YYYYMMDD, of the note id `ele` printed for that call, as `Remembered YYYYMMDD-xxxxxx: <path>`. Fail when no such call succeeded, or its due is any other date.
