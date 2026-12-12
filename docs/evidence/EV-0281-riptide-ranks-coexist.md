# EV-0281: Riptide ranks on the same target

- Claim: Two different ranks of Riptide from one shaman can coexist on one target.
- Sources: One level 60 Restoration shaman's in-game buff and heal readings on WoW Forever China.
- Game build: 1.60.1.71346. The tester did not relog before the check. The server hotfix state is not confirmed.
- Date: 2026-12-09 around 01:24 UTC.
- Pull request: #1323

## Method

Cast a higher and a lower rank of Riptide on the same target before the first aura expires. Check the target for both
buffs at once. Compare Chain Heal from that target during one buff with a Nature's Swiftness Chain Heal during both.

## Findings

- Riptide: Both buffs were visible at once.
- Chain Heal: One double-buff reading fell within the range of three single-buff readings. The sample does not
  establish whether the Chain Heal bonus stacks.
