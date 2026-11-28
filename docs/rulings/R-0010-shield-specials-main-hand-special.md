# R-0010: Shield Bash and Shield Slam register as main-hand melee specials

- Skill: wowsims-abilities-auras
- Code: `sim/warrior/shield_bash.go`, `sim/warrior/talents_protection.go`, `sim/warrior/thunder_clap.go`, `sim/core/buffs/drivers.go`
- Pull request: none
- Evidence: EV-0012, EV-0008

Shield Bash and Shield Slam register as `ProcMaskMeleeMHSpecial`, though their spells require the shield: the main-hand
weapon's equip procs hear them, as measured in game (EV-0012), and the main-hand weapon skill sets their miss and parry.
The game files give no hand. The shield stays their cast requirement, and Windfury Totem never rolls on them (EV-0008).
The shield requirement also keeps every chance-on-hit item effect and combat enchant from hearing them, as Thunder
Clap's magic DefenseType does for it (R-0041).
