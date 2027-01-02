# R-0043: A chance-on-hit weapon rolls once for each target an area strike lands on

- Skill: wowsims-procs
- Code: `sim/core/aura_helpers.go`, `matchesSpell`; `sim/warrior/talents_arms.go`, `core.OncePerCast`
- Pull request: #986
- Evidence: EV-0001, EV-0054, EV-0272

A chance-on-hit weapon rolls once for each target an area melee strike lands on, since the hit listener hears each
target's result. Weaponmaster's sword roll follows the same rule on Whirlwind, and a Whirlwind cast grants one extra
attack at most (EV-0054). The ICD of its proc 12281 stops the rest (EV-0272). On Cleave the sword rolls once a cast.
