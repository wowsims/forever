# R-0064: In Cat, Bear or Dire Bear Form only the paw's white swing casts weapon procs

- Skill: wowsims-procs
- Code: `sim/core/aura_helpers.go`, `canProcFrom`; `sim/core/weapon_skill.go`, `SetFeralCombat`
- Pull request: #1640
- Evidence: EV-0022, EV-0119, EV-0122, EV-0151, EV-0178, EV-0307

If a druid is in Cat, Bear or Dire Bear Form, no weapon proc hears a special. Only the paw's white swing rolls them.
The rule covers every listener marked `IsWeaponProc`:

- a weapon's chance-on-hit item effect (ItemEffect TriggerType 2)
- a combat enchant, such as Crusader or Fiery Weapon
- an oil's combat spell

These hits cast no weapon proc in a form:

- every form ability, such as Maul, Swipe, Claw, Shred, Rake, Ferocious Bite and Primal Bite
- a Windfury Totem hit
- a weapon proc's own strike (R-0040)

The paw's white swing rolls each weapon proc at the paw's speed: 1.0 s in Cat Form, 2.5 s in Bear and Dire Bear Form.
An extra attack is a white swing and rolls them too.

Other listeners still hear form specials:

- Equip procs (ItemEffect TriggerType 1), such as Heart of Wyrmthalak and Red Whelp Gloves.
- Windfury Totem, whose listener is no weapon proc.

The rule is the sim's `FeralCombatEnabled` state, which `SetFeralCombat` turns on for these three forms. Moonkin Form
and caster form keep the weapon's own rules.

The sim follows the game here, though the behavior is reported as a game bug (forever-bugs issue 562). The fix has not
reached the game, so this rule replaces R-0056, which ignored the behavior until then. If the game fixes it, replace
this rule and take the check out of `canProcFrom`.

These cases are not measured. The same check decides them:

- Icy Chill, Lifestealing and Unholy Weapon.
- Oils.
- Fiery Weapon in Bear Form, which procced on no white swing either.
- An extra attack's swing in a form.
