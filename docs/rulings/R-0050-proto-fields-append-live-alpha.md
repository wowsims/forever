# R-0050: Saved settings carry proto field numbers, so a new field takes the next free number

- Skill: wowsims-core-mechanics
- Code: `proto/`, `tools/database/buffmanifest/buffs.go`
- Pull request: #1092, #1294
- Evidence: not needed: a repo process rule

The sim is live in alpha and saved settings carry proto field numbers: a new field takes the next free number at the end
of its message, and no field is dropped, moved or reused, with the one exception below. Every `// NextIndex:` is the
highest used number + 1. A buff manifest row's place in its scope's slice is its field number, so a new row goes at the
end of its slice.

A field, enum value or message that no saved payload can hold, because it only travels within a run (progress, results,
a session's calls), may be removed or renamed. A removed field or enum value reserves its number and name, a renamed
one keeps its number and reserves its old name, and the same change raises `current_version_number` in
`proto/common.proto`, since `buf breaking` calls the change breaking. Everything saved settings and sim links carry
(`proto/ui.proto`, `proto/common.proto` and whatever they embed) keeps the strict rule.
