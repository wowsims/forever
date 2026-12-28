# Reading wowsims.db

This page covers reading a table the settings do not list, what the tables in `tools/database/wowsims.db` hold and how
a script reads them.

- **Another table, once.** Copy `tools/database/generator-settings.json` with only that table listed and run
  `db2tool -s <copy> --output <other.db>`. To add one table to the working database, `ATTACH` the other and
  `CREATE TABLE … AS SELECT`.
- **Empty tables are real.** The game files ship no gem system and no Jewelcrafting or Inscription.
  They ship zero `SpellScaling` columns, no `SpellLearnSpell` and one procs per minute rate (`SpellProcsPerMinute` 455,
  on Holy Smite 1326019). `ItemSparse.AllowableClass` is -1 on class-only items such as Atiesh.
- **Array columns hide generated columns.** `db2tool` adds a `<Column>_<n>` column per element
  (`EffectSpellClassMask_0..3`, `ImplicitTarget_0`, `Attributes_N`, per `tools/db2tool/sqlite/schema.go`) that
  `pragma table_info` hides and `select *` returns. Take column names from `cursor.description` or select an explicit
  list.
- **Creature values per level and where a mod applies.** `ExpectedStat` holds the creature and player values per
  level. An `ExpectedStatMod` row multiplies them in the content `ContentTuningXExpected` links it to, by
  `ContentTuningID`. If a content's tuning lists several rows, `gen_db` multiplies their mods. Today one of the two is
  row 489, all 1.0, so the game files cannot tell a product from the other row alone. `MapDifficulty.ContentTuningID`
  gives a dungeon's, and Hyjal Summit's among the raids. A map difficulty with tuning 0 takes the `ExpectedStat` row as
  it is in the game files. Onyxia's logs still move with row 537 (EV-0294).
- **`SkillLineAbility.RaceMasks` is `[low, high]`** words indexed by `ChrRaces.PlayableRaceBit`, so Skyborne's bits
  32 and 33 land in the high word as 1 and 2.
