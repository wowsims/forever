# R-0064: In Cat, Bear or Dire Bear Form only the paw's white swing casts weapon procs

- Skill: wowsims-procs
- Code: `sim/core/aura_helpers.go`, `canProcFrom`; `sim/core/weapon_skill.go`, `SetFeralCombat`
- Pull request: #1640
- Evidence: EV-0022, EV-0119, EV-0122, EV-0151, EV-0178, EV-0311

If a druid is in Cat, Bear or Dire Bear Form, no weapon proc hears a special. Only the paw's white swing rolls them.
The rule covers every listener marked `IsWeaponProc`:

- a weapon's chance-on-hit item effect (ItemEffect TriggerType 2)
- a combat enchant, such as Crusader or Fiery Weapon
- an oil's combat spell

These hits cast no weapon proc in a form:

- every form ability, such as Maul, Swipe, Claw, Shred, Rake, Ferocious Bite and Primal Bite
- a Windfury Totem hit
- a weapon proc's own strike (R-0040)

An extra attack is a white swing and rolls them too, unless a queued Maul replaces it in Bear Form.

Other listeners still hear form specials:

- Equip procs (ItemEffect TriggerType 1), such as Heart of Wyrmthalak and Red Whelp Gloves.
- Windfury Totem, whose listener is no weapon proc.
- Enchant Weapon - Recovery, whose enchant applies an aura with its own proc flags.

The rule is the sim's `FeralCombatEnabled` state, which `SetFeralCombat` turns on for these three forms. Moonkin Form
and caster form keep the weapon's own rules.

The game behaves this way, though it is reported as a game bug
(https://github.com/ClassicWoWCommunity/forever-bugs/issues/562). The sim follows the game until the fix reaches it
(decided 2026-12-16). If the game fixes it, replace this rule and take the check out of `canProcFrom`.

The same check decides the weapon procs EV-0311 lists as not measured, and an extra attack's swing in a form.
