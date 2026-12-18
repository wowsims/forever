# R-0050: Saved settings carry proto field numbers, so a new field takes the next free number

- Skill: wowsims-core-mechanics
- Code: `proto/`, `tools/database/buffmanifest/buffs.go`
- Pull request: #1092, #1294, #1685
- Evidence: not needed: a repo process rule

The sim is live in alpha, and saved settings carry proto field numbers. Give a new field the next free number at the end
of its message. Do not drop, move or reuse a field, with the one exception below. Keep every `// NextIndex:` at the
highest used number + 1. A buff manifest row's place in its scope's slice is its field number. Add a new row at the end
of its slice.

A field, enum value or message that only travels within a run (progress, results, a session's calls) is the exception.
No saved payload can hold it, so it may be removed or renamed. Reserve the number and name of a removed field or enum
value. Keep a renamed one's number and reserve its old name. In the same change, raise `current_version_number` in
`proto/common.proto`, since `buf breaking` calls the change breaking. Everything saved settings and sim links carry
(`proto/ui.proto`, `proto/common.proto` and whatever they embed) keeps the strict rule.

The database counts as travelling within a run. Saves and sim links leave `Player.database` out, and the build ships
`db.json` and `db.bin` with the code. So a message only the database and the sim's results hold may be removed or
renamed the same way. Item, enchant, consumable and suffix rows are such messages.
