# R-0062: A warrior builds Sunder Armor until five stacks or until Expose Armor is on the target

- Skill: wowsims-apl
- Code: `ui/specs/warrior/dps/apls/fury.apl.json`, `fury_2h.apl.json` and `arms.apl.json`, the Sunder Armor and Sunder
  Armor: Refresh groups; `ui/specs/warrior/protection/apls/default.apl.json`, the two lines that build stacks;
  `sim/warrior/sunder_armor.go`
- Pull request: #1385
- Evidence: EV-0256, EV-0008

Expose Armor landing takes Sunder Armor off the target, and no Sunder Armor stack lands while Expose Armor is up. The
sim refuses the stack and leaves the cast alone: under Expose Armor a warrior's Sunder Armor still takes its rage, rolls
its hit and causes its threat. The warrior presets stop the lines that build or refresh stacks once five are up or while
any copy of Expose Armor is on the target, the raid's (tag -1) or a rogue's own (tag 0). Each copy the sim has not
registered leaves one validation warning, since every aura value warns on an aura it cannot find.

The Protection preset's filler Sunder Armor line stays unguarded: a tank keeps casting it under Expose Armor for its
threat, and a landed Sunder Armor rolls Windfury Totem even though it deals no damage.
