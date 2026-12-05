# EV-0259: Cat Form attack power from the main hand's DPS

- Claim: Cat Form adds 15 attack power for each point of the main hand's table DPS, and a cat white hit's mean damage follows that attack power with nothing more from the weapon; the hit's spread still grows with the weapon's DPS.
- Sources: combat logs of a Tauren feral druid with advanced logging on, 2026-11-12 to 2026-12-04; levels not recorded
- Game build: the swaps 1.60.1.70959, after the hotfix the hourly check found at 2026-11-18 22:02 UTC (#1109), relogged, and after the one it found at 2026-11-20 11:41 UTC (#1134), relogged; the other logs not recorded
- Date: the swaps 2026-11-18 22:50 and 2026-11-20 04:27, player's local time (UTC-8); the other logs 2026-11-12 to 2026-12-04
- Pull request: #1399

Advanced logging writes the source's attack power on every swing. In Cat Form (power type 3) it held one value through
each fight below, so each fight reads one attack power.

## Weapon swaps

Two pairs of back-to-back fights whose `COMBATANT_INFO` gear differs only in the main hand and whose auras are the same
(talents, Well Fed and Predatory Discipline; none changes attack power by a percentage). The stats column is what the
weapons' own Strength, Agility and attack power change, at 2 attack power a point of Strength and 1 a point of Agility
in Cat Form. Each attack power is a whole number, so each change is good to 1 either way.

| Main hand, from -> to                 | Table DPS change | Attack power | Change | From stats | Per table DPS | Per tooltip DPS |
| ------------------------------------- | ---------------- | ------------ | ------ | ---------- | ------------- | --------------- |
| Grimlok's Charge -> Force of Magma    | +7.038           | 1526 -> 1624 | +98    | -7         | 14.8 to 15.1  | 14.5 to 14.7    |
| Force of Magma -> Scarlet Bonebreaker | +3.186           | 1574 -> 1615 | +41    | -6         | 14.4 to 15.1  | 14.1 to 14.7    |

15 a point of table DPS fits both swaps; 14 fits neither, on either DPS.

## White hits follow the attack power

Over 220 fights with at least 8 normal (not critical, not glancing) Cat Form white hits and no temporary weapon
enchant, 3744 hits on Grimlok's Charge, Force of Magma, Scarlet Bonebreaker, Tuskblade Halberd, Unyielding Maul and
Bonecrusher, a fit of each fight's mean unmitigated hit on its attack power and its main hand's DPS gives 0.0860 a
point of attack power and -0.124 a point of DPS. The DPS term is -1.4 attack power a point (95% interval over fights
-4.7 to 1.6), so the weapon adds nothing to a hit beyond the attack power it gives.

Within one fight at one attack power, normal hits spread about 8 to 12 either side of their middle, wider with the
weapon's DPS (Grimlok's Charge 112 to 129, Bonecrusher 132 to 157), in line with the paw's variance in EV-0041.
