# R-0015: Devouring Plague is learnable by every race and Inner Focus restarts its cooldown

- Skill: wowsims-abilities-auras
- Code: `sim/priest/devouring_plague.go`, `sim/core/cast.go` (`startCooldownsWhenBuffEnds`)
- Pull request: #246
- Evidence: pending

Devouring Plague is learnable by every race.

When the Inner Focus buff is used or runs out, Inner Focus restarts its own cooldown. The game files flag it Cooldown On
Event, and core does it for every spell with that attribute (EV-0346).
