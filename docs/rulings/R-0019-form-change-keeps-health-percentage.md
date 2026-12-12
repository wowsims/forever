# R-0019: A druid's change of form keeps the current health percentage

- Skill: wowsims-abilities-auras
- Code: `sim/druid/forms.go`
- Pull request: #149
- Evidence: EV-0254

A druid's change of form keeps the current health percentage both ways. A Dire Bear guardian starts the pull at 100%.
Put any new form or max-health form effect inside `keepHealthPercentAcrossForms`.
