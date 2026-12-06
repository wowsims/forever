# R-0015: Devouring Plague is learnable by every race and Inner Focus restarts its cooldown

- Skill: wowsims-abilities-auras
- Code: `sim/priest/devouring_plague.go`, `sim/priest/talents_discipline.go`
- Pull request: #246
- Evidence: pending

Devouring Plague is learnable by every race.

When the Inner Focus buff is used or runs out, Inner Focus restarts its own cooldown, though the game files state no
cooldown-on-event bit. `OnExpire` calls `CD.Use`.
