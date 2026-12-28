# R-0010: Shield Bash and Shield Slam register as main-hand melee specials

- Skill: wowsims-abilities-auras
- Code: `sim/warrior/shield_bash.go`, `sim/warrior/talents_protection.go`, `sim/warrior/thunder_clap.go`, `sim/core/buffs/drivers.go`, `sim/core/attack.go`, `sim/paladin/holy_strike.go`
- Pull request: #937, and #1292 for Windfury Totem
- Evidence: EV-0012, EV-0008, EV-0155

Shield Bash and Shield Slam register as `ProcMaskMeleeMHSpecial`, though their spells require the shield. The
main-hand weapon's equip procs hear them, as measured in game (EV-0012). The main-hand weapon skill sets their miss and
parry. The game files give no hand. The shield stays their cast requirement, and Windfury Totem never rolls on them
(EV-0008). The shield requirement also keeps every chance-on-hit item effect and combat enchant from hearing them, as
Thunder Clap's magic DefenseType does for it (R-0041).

If the off hand holds a shield, a Holy Strike under Shieldsworn strikes with the shield. Windfury Totem never rolls on
that strike (EV-0008). Unlike Shield Slam and Shield Bash, it carries no shield requirement, because the main hand's
chance-on-hit effects and combat enchant still roll off it (EV-0155).
