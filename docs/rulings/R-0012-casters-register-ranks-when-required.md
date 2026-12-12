# R-0012: Casters register every rank only when the implementation requires it

- Skill: wowsims-abilities-auras
- Code: `sim/core/spelldata/resolve_aura.go`
- Pull request: #246
- Evidence: not needed: a sim design choice

For a caster, register every rank only when the implementation requires it. Melee registers `Highest()` only, apart
from the class book ranks in R-0013.

Label each per-rank DoT or HoT with `spelldata.RankLabel(rank, &owner.Unit)`, so ranks never share one aura. Category
cooldowns already share one timer across ranks, so add no hand `NewTimer()`.
