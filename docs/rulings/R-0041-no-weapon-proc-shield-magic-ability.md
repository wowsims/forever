# R-0041: No weapon proc hears a shield or magic DefenseType ability

- Skill: wowsims-procs
- Code: `sim/core/aura_helpers.go`, `canProcFrom`
- Pull request: #958
- Evidence: EV-0021

No weapon proc hears an ability that matches either of these:

- Its row requires a shield (SpellEquippedItems), and the ability strikes with the shield. Shield Slam and Shield Bash
  require the shield.
- It has magic DefenseType. Thunder Clap is Physical with magic DefenseType.

A weapon's chance-on-hit item effect (ItemEffect TriggerType 2) and a combat enchant both skip such an ability's hits.
Auto attacks are exempt, since a wand's shots carry magic DefenseType and cast weapon procs. Equip procs (TriggerType 1)
still hear these abilities.

Non-damaging Sunder Armor, Concussion Blow and Rend applications proc Fiery Blaze and Dragon's Call. Rend ticks proc
neither.
