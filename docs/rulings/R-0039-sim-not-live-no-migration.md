# R-0039: The sim is not live, so breaking saved settings needs no migration

Replaced by: R-0050

- Skill: wowsims-core-mechanics
- Code: `proto/common.proto`
- Pull request: #149
- Evidence: not needed: a repo process rule

The sim is not live, so a change that breaks saved APLs or settings needs no migration, only a note in the PR body. A
removed proto field leaves no `reserved` line, and new fields refill freed numbers. Every `// NextIndex:` is the highest
used number + 1.
