# R-0062: A warrior builds Sunder Armor until five stacks or until Expose Armor is on the target

- Skill: wowsims-apl
- Code: `ui/specs/warrior/dps/apls/fury.apl.json`, `fury_2h.apl.json` and `arms.apl.json`, the Sunder Armor and Sunder
  Armor: Refresh groups; `ui/specs/warrior/protection/apls/default.apl.json`, the two lines that build stacks;
  `sim/warrior/sunder_armor.go`
- Pull request: #1385
- Evidence: EV-0256, EV-0008

Expose Armor landing takes Sunder Armor off the target, and no stack lands while Expose Armor is up. A warrior's Sunder
Armor cast under it still takes its rage, rolls its hit and causes its threat. The warrior presets build stacks until
five are up. While any copy of Expose Armor is on the target, every line that builds or refreshes stacks stops. The
copies are the raid's (tag -1) and a rogue's own (tag 0). They sit in an Or, so each one the sim has not registered
leaves only its own "No aura found" warning.

The Protection preset's filler Sunder Armor line stays unguarded, because a tank keeps casting it under Expose Armor for
its threat. A landed Sunder Armor rolls Windfury Totem even though it deals no damage.
