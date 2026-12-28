---
kind: plan
created: <YYYY-MM-DD>
spec: <path to the spec this plan implements, from the git root; delete the line if none>
programme: <project>:<path of the cross-repository spec this plan delivers, from that repository's git root; delete the line if none>
---

# <Title>

## Why

<What this plan delivers and why now, in a paragraph.>

## Requirements

1. <What the plan must deliver, in the user's words, as confirmed in the rounds>

## Context

- As of <YYYY-MM-DD>: <an established fact the items rely on; "not checked" where it was not verified against the code or data>

## Decisions

- <A decision the items rely on, with its reason; or where it lives, said once>
  - rejected: <an option an architectural decision turned down>, because <why>

## Actions

### <group name, for items worked together, required where a super-agent run takes the plan; once one is used every action sits under one, the closing action in the last; delete the line if none, in a plan no run takes>

<how to test the group's work locally, which a super-agent run shows at the group's end; delete with the heading; none under a group holding only a staging and production walk item>

- [ ] <kebab-name>: <first item: one session's work>
  - done when <what is observable once it is done>
- [ ] Fold each Decision through `/ele:plan-audit close .documentation/plans/<name>.md`, then what this plan built and its out-of-scope lines as `Not doing:` into the spec, run `ele plan done .documentation/plans/<name>.md`, and delete this plan

## Inbox

## Out of scope
