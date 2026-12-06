# R-0040: A weapon proc's strike a main-hand white swing cast rolls weapon procs once more

- Skill: wowsims-procs
- Code: `sim/common/shared/shared_utils.go`, `weaponProcStrikeMask`, `procDamageHandler` and `applySpellDataDamageProc`;
  `sim/common/shared/spell_data_debuff_proc.go`, `attachDebuffStrike`
- Pull request: #352, #1088
- Evidence: EV-0145

A weapon proc with melee or ranged DefenseType is a special hit. The rule holds whether the proc deals a direct hit,
applies damage over time alone or applies a debuff alone. It rolls the hit table of its DefenseType, and what it applies
lands only where that roll does.

If a weapon proc casts a melee strike off a main-hand white swing of the weapon, weapon procs, combat enchants and oils
hear the strike. The weapon that cast the strike hears it as well. None of them hears a strike the proc casts off
anything else:

- an ability
- a seal's strike
- a Windfury Totem hit
- an off-hand hit
- the paw's swing of a druid in Cat, Bear or Dire Bear Form
- another strike

A strike a white swing cast therefore rolls its weapon once more, and the strike that roll casts rolls nothing.

A strike with a cooldown of its own is not cast again while the cooldown runs, so its roll casts no second strike. A hit that lands
inside the cooldown casts none either, a Windfury Totem hit off the same swing included. Toofbreak 1320269 states
100 ms.

A magic weapon proc's spell is a spell hit (R-0051). Equip and aura procs keep the `SpellFlagProc` gate. Windfury never
hears a strike.

The measurement covers the weapon's own proc in the main hand and in the off hand, and Fiery Weapon in the main hand.
These cases are not measured:

- The other combat enchants and oils: the same flag decides for them, and no log has counted them.
- A ranged strike rolls ranged weapon procs whatever cast it.
- An extra attack's swing is a white swing.
- The strike each tick of Ravager's Bladestorm casts rolls the other weapon procs.
- A form other than Cat, Bear and Dire Bear Form: its swing counts as the weapon's.
