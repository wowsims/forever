# EV-0281: Riptide ranks on the same target

- Claim: Two different ranks of Riptide from one shaman can coexist on one target.
- Sources: One level 60 Restoration shaman's in-game buff and heal readings on WoW Forever China;
  [December 10 Hyjal Summit buff events, names removed](https://github.com/wowsims/forever/pull/1323#discussion_r4885380888).
- Game build: 1.60.1.71346 for the December 9 check; the tester did not relog. The linked December 10 excerpt
  does not identify the full game build or hotfix state.
- Date: 2026-12-09 around 01:24 UTC for the in-game check; 2026-12-10 for the Hyjal Summit excerpt.
- Pull request: #1323

## Method

Cast a higher and a lower rank of Riptide on the same target before the first aura expires. Check the target for both
buffs at once. In the Hyjal Summit excerpt, match buff applications and removals from the same shaman on the same
target. Compare Chain Heal from that target during one buff with a Nature's Swiftness Chain Heal during both.

## Findings

- Riptide: Both buffs were visible at once. In the Hyjal Summit excerpt, rank 2 was applied 2.32 s before rank 3 was
  removed, corroborating coexistence.
- Chain Heal: One double-buff reading fell within the range of three single-buff readings. The sample does not
  establish whether the Chain Heal bonus stacks.
