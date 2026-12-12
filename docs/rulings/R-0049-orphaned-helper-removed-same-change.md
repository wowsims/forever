# R-0049: A helper the change orphaned goes in the same change

- Skill: wowsims-review
- Code: `tools/database/item_source_utils.go`
- Pull request: #215
- Evidence: not needed: a repo process rule

If the change itself orphans a helper, mask or empty body, remove it in the same change. A generic helper or empty
extension table (core helpers, override maps, icon override tables) kept for a named upcoming use stays. Give it a
comment that names that use. Ask about anything generic before you remove it.
