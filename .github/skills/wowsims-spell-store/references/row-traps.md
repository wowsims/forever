# Traps in the game files' rows

_Source of truth:_ the rows themselves, which `go run ./tools/spelldata <id>` prints, and `discoverLadders` in
`tools/database/gen_spell_data.go`, which decides which rows become a family's ranks.

## Ladders and ranks

- **A ladder is never keyed by name alone.** Forever re-issues a rank as a granted copy (`AcquireMethod` 3 beside the
  trained 0 or 2). One name can carry two parallel ladders (Holy Shock damage and heal, Renew). `SupercedesSpell` is 0
  almost everywhere. `SkillLineAbility` rows come duplicated.
- **A rankless family with several trained rows is ordered by `SupercedesSpell`.** Shank 1329283 and 1329549 carry no
  rank subtext. When every row of such a family links into one `SupercedesSpell` chain, `resolveLadder` ranks them
  along it, as its last rule.
- **A rank exists in Forever when it has a `SkillLineAbility` row and the Wowhead Forever tooltip names it.** Battle
  Shout 25289 and Heroic Strike 25286, level-60 ranks with high ids, are trained rows.
- **A book rank's `SkillLineAbility` row looks like a trained one.** Shadow Bolt 25307, Immolate 25309 and Corruption
  25311 are not taught by the trainer. The level-60 Grimoire of Shadow Bolt X, Immolate VIII and Corruption VII items
  teach them. The item's `ItemEffect` row with `TriggerType` 6 names the rank it teaches, which tells a book rank from a
  trained one. A second level-60 rank, or a rank off the ladder's level step, is the hint to check.
- **Class lines hold rows that are not class spells.** Poisons is skill line 40 in CategoryID 9 with the rank numeral
  in the name. Talent passives sit in class lines as trained rows with `BaseLevel` 1. A real trained passive is
  taught past level 1.
- **"Rank N" rows with no rank 1 are a retired talent's leftover ranks.** A renamed talent can take the name of an old
  one. The old one's ranks 2 and up stay in the class line. Lightning Mastery 16166 (once Elemental Mastery) sits beside
  the old Lightning Mastery's 16579-16582. Its rank 1, 16578, is Elemental Alacrity now. Where a trained spell with no
  subtext carries the name, `discoverLadders` makes it the family's one rank and drops the leftovers. Without such a
  spell the family stays skipped as "missing rank 1" (Healing Grace, Judgement of the Crusader).
- **The summons have ladders** because `discoverLadders` takes the "Summon" subtext, and the store carries
  `SpellReagents` (`Spell.Reagents`, `ReagentCount`). Pet stats and Warlock Pet Scaling's stat shares are not in the
  game files and stay hand-kept (PR #331). Its auto attack damage is, and the demons read it.

## Talents

- **A trait-tree talent is one spell plus a curve row** (`spelldata.Talent(id, maxRanks)`). Check rank values against
  the live trait tree's TraitDefinitionEffectPoints and CurvePoint. A talent can also sit in an inactive tree copy. A
  triggered buff row's BasePoints is rank 1 only.
- **A talent's active spell carries `ClassMask` 0.** The only link from talent to ability is the name. A ranked spell
  under the talent's name is the ability. An unranked one is the talent's own aura or twin.

## Wowhead against the row

- **`Effect.Variance` is the spread the game rolls.** Wowhead's Forever pages print only the flat base, so
  `Effect.Roll` stays. The shape of each roll is in `docs/spell_data/store.md`.
- **Wowhead Forever's `Value:` is `EffectBasePoints + 1`.** Its tooltip numbers scale to `SpellLevels.MaxLevel`, not 60.
  Its rolled ranges do not match the game. So a range comes from an in-game tooltip at a stated level (PR #161).
