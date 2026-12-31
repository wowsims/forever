# EV-0356: Imbue Striking's chance, its ICD and which hits roll it

- Claim: Imbue Striking 1308935 rolls at or under its stated 20%, with its stated 5 s ICD, on each enemy a
  direct spell hits, each Arcane Missiles missile, each Flamestrike ground tick and the start of an Arcane Missiles or
  Blizzard channel, and never on a damage over time tick, a Blizzard pulse, a wand shot or a missed cast.
- Sources: Warcraft Logs (forever.warcraftlogs.com), 56 mages in 71 raid reports, listed with their boss fights under
  §Reports
- Game build: 1.60.1.71619 by report start. The reports are other players', so the hotfix each player ran is not
  recorded
- Date: 2026-12-30 to 2026-12-31
- Pull request: #1887, #1894

The game files state ProcChance 20, a 5 s ICD and the harmful-spell bit alone (0x10000) as the proc mask. The proc casts
Arcane Missile 1308937, a missile of 20 yd/s with a range of 30 yd. The scroll's tooltip reads "causing it to
occasionally unleash an Arcane Missile at targets you damage with a spell".

## Method

- Take the two days' raid reports with at most 4 mages and Arcane Missile 1308937 in their ability list. Keep each mage
  with 25 or more of its damage events, and only boss fights.
- Two members can log one raid, so keep a mage's fight once. If a fight has a kept fight's mage and boss and starts
  within 2 minutes of it, drop it.
- The logs do not show whether the staff carries the imbue. So read a fight from the mage's first proc on, and leave out
  the trial that gives the last proc. That proc ends the reading, so counting it would raise the rate.
- The proc logs no cast, only its missile landing. Count a trial only 5.05 s or more after the last missile landed. Give
  it a missile that lands in the 1.7 s after it.
- Possible triggers: landed direct hits, Arcane Missiles missiles, Flamestrike ground ticks, the start of an Arcane
  Missiles channel, and Blizzard casts. A trial is alone if no other possible trigger lies within 1.7 s either side.
- Lone cast: a direct hit on one enemy, alone. The mage hits that enemy again 2 s or more later.
- Area cast or ground tick: the hits of one area spell within 30 ms, alone.
- Arcane Missiles channel: 3 or more missiles. Its start logs nothing and lies one missile interval before the first
  missile. An interval under 0.65 s is Missile Barrage's. If it is 0.65 to 0.78 s, leave the channel out.
- The start's own missile is due one interval before the first missile lands. Give the start a missile that lands within
  0.15 s of that moment. If another trigger lies in the 1.7 s before the start, leave it out.
- Any roll of a channel: take a missile that lands up to 1.7 s after the channel's last one. If another trigger lies
  within 1.7 s of the channel, its start included, leave the channel out.
- Blizzard: read its cast event, and give it a missile that lands in the 2.6 s after it. If another trigger lies from
  1.7 s before the cast to 2.6 s after it, leave the cast out. If a pulse is alone, count it.
- Window: 1.7 s in which only one kind of event lands, and in the 1.7 s before it too.

The intervals are Wilson 95%.

## What rolls

| Roll                                              |       Procs | Rate               |
| ------------------------------------------------- | ----------: | ------------------ |
| Lone cast, all spells                             | 398 / 2,571 | 15.5% [14.1, 16.9] |
| Lone Arcane Blast                                 | 148 / 1,044 | 14.2% [12.2, 16.4] |
| Lone Fire Blast                                   |   113 / 652 | 17.3% [14.6, 20.4] |
| Lone Pyroblast                                    |    75 / 481 | 15.6% [12.6, 19.1] |
| Lone Arcane Wrath                                 |    46 / 263 | 17.5% [13.4, 22.5] |
| Lone Fireball                                     |      9 / 89 | 10.1% [5.4, 18.1]  |
| Lone Scorch                                       |      4 / 29 | 13.8% [5.5, 30.6]  |
| Lone Frostbolt                                    |      2 / 10 | 20.0% [5.7, 51.0]  |
| Lone Frostfire Bolt                               |       1 / 3 | 33.3% [6.1, 79.2]  |
| Area cast on 1 enemy                              |      1 / 12 | 8.3% [1.5, 35.4]   |
| Area cast on 2 to 3 enemies                       |     11 / 42 | 26.2% [15.3, 41.1] |
| Area cast on 4 to 6 enemies                       |     22 / 50 | 44.0% [31.2, 57.7] |
| Area cast on 7 or more enemies                    |     42 / 54 | 77.8% [65.1, 86.8] |
| Arcane Explosion                                  |     35 / 73 | 47.9% [36.9, 59.2] |
| Flamestrike, its impact                           |     27 / 47 | 57.4% [43.3, 70.5] |
| Flamestrike, one ground tick                      |     11 / 34 | 32.4% [19.1, 49.2] |
| Frost Nova                                        |     10 / 26 | 38.5% [22.4, 57.5] |
| Cone of Cold                                      |       1 / 3 | 33.3% [6.1, 79.2]  |
| Greater Cryoblast, from a scroll                  |       2 / 5 | 40.0% [11.8, 76.9] |
| Cryoblast, from a scroll                          |       1 / 4 | 25.0% [4.6, 69.9]  |
| Missile Barrage channel, any of its rolls         |   243 / 357 | 68.1% [63.1, 72.7] |
| Missile Barrage channel, its start                | 181 / 1,112 | 16.3% [14.2, 18.6] |
| Channel with missiles 1 s apart, any of its rolls |       6 / 8 | 75.0% [40.9, 92.9] |
| Channel with missiles 1 s apart, its start        |      0 / 22 | 0.0% [0.0, 14.9]   |
| Blizzard, its cast                                |      6 / 15 | 40.0% [19.8, 64.3] |

| Event                                  |     Procs | Rate             |
| -------------------------------------- | --------: | ---------------- |
| Window of damage over time ticks       | 0 / 1,217 | 0.0% [0.0, 0.3]  |
| Window of Ignite ticks                 |   0 / 258 | 0.0% [0.0, 1.5]  |
| Window of missed or resisted casts     |   0 / 179 | 0.0% [0.0, 2.1]  |
| Window of wand shots                   |   0 / 117 | 0.0% [0.0, 3.2]  |
| Window of damage the mage did not cast |    0 / 39 | 0.0% [0.0, 9.0]  |
| Window of white swings                 |    0 / 10 | 0.0% [0.0, 27.8] |
| Blizzard pulse                         |    0 / 92 | 0.0% [0.0, 4.0]  |
| Window with nothing landed             | 2 / 4,888 | 0.0% [0.0, 0.1]  |

## Findings

- ICD: of 5,967 gaps between two landings in a fight, 2 are under 4 s and 86 under 5 s. The two missiles' flights
  differ.
- Arcane Missiles: a Missile Barrage channel lands 4.7 missiles on average. At 20%, those and the start give 71.6%,
  which the count fits. The start alone reads 16.3%, under 20% as lone casts do.
- Lone casts: 15.5% is under the stated 20%. The cause is not known. A staff without the imbue between two procs would
  lower the count. So would a missile lost in flight, which logs nothing.
- Late missiles: with no other trigger within 3.2 s either side, 4 of 141 procs land after the 1.7 s, all by 1.86 s.
- Area casts: the share rises with the enemies hit, so each enemy rolls. The best fit is 12.9% an enemy [10.3, 15.9]. An
  enemy that dies before the missile lands logs no proc.
- Flamestrike: its ground ticks roll. They are too few to show whether each enemy rolls.
- Blizzard: the cast rolls and the pulses do not. The first pulse comes 1 s after the cast. In three fights the missile
  lands before it, 0.20 s, 0.40 s and 0.49 s after the cast (8Kn4vG6FzRMwfDAk 1, nqg94B7CyLXArjZt 48 and 27). All 6
  procs on bosses come from casts that hit 4 or more enemies.
- Arcane Missiles without Missile Barrage: the start gives 0 of 22 on bosses, under 20%, and one mage cast 10 of them.
  In trash it gives 2 of 4 (nqg94B7CyLXArjZt 40, DhJM7X3LQ4cBafg8 6), so it can roll. EV-0219 finds that start rolling
  Kindling Stave, so the sim rolls both starts.
- Damage the mage did not cast: Fractured Soul, Power Overwhelming, Reeking Miasma, Soulrip and Thorns give none.
- Trash fights: a lone cast in the same reports' trash reads 10 / 336, 3.0% [1.6, 5.4]. The cause is not known, so no
  rate uses trash.
- Damage: of 6,519 procs 266 miss (4.1%), and 22.8% of the landed ones crit. The crits take the same crit damage bonus
  as Arcane Missiles.
- Not counted: Ice Lance hit only in fights with fewer than two procs. Goblin Sapper Charge and Ez-Thro Dynamite never
  landed alone, and no mage hit with Blast Wave. Counterspell and Polymorph have 4 lone casts each, all in trash, and
  give no proc. One boss Counterspell is left out, because the missile after it is its fight's last.

## Examples

Each trigger is the only one in the 1.7 s before its missile lands. The times are from the start of the fight. The start
of the Arcane Missiles channel is where its Missile Barrage buff ends, 0.51 s before its first missile fires.

| Roll                       | Report           | Fight | Trigger      | Missile lands |
| -------------------------- | ---------------- | ----- | ------------ | ------------- |
| Arcane Blast               | 3ByzgAWHGJbrFf8j | 8     | 00:01:54.816 | 00:01:55.266  |
| Fire Blast                 | m4QDJYV37BpFXtvb | 31    | 00:01:06.564 | 00:01:07.050  |
| Pyroblast                  | aG6jdqpvZgkM1bVr | 2     | 00:01:26.612 | 00:01:27.068  |
| Arcane Wrath               | BZWNfmbhQFacd3y9 | 1     | 00:01:46.907 | 00:01:47.357  |
| Fireball                   | BZWNfmbhQFacd3y9 | 41    | 00:01:24.167 | 00:01:24.616  |
| Scorch                     | BrvYf3kRg6yqtNpj | 43    | 00:03:03.268 | 00:03:03.778  |
| Frostbolt                  | q8TyC4VcP2fpWHhv | 34    | 00:04:11.377 | 00:04:12.033  |
| Arcane Missiles, a missile | Z4rh3cLxTy72dHKb | 36    | 00:03:18.096 | 00:03:18.482  |
| Arcane Missiles, the start | 1fdmNCVP39FaZhTg | 12    | 00:00:34.656 | 00:00:36.177  |
| Arcane Explosion           | 2G7Qn4NxMCbZ3KBt | 9     | 00:02:25.643 | 00:02:26.114  |
| Flamestrike, its impact    | aqNYwKk8jF47RAXb | 44    | 00:01:36.035 | 00:01:36.500  |
| Flamestrike, a ground tick | BZWNfmbhQFacd3y9 | 1     | 00:01:58.064 | 00:01:58.536  |
| Frost Nova                 | F43CzLhHxgvXnf1k | 56    | 00:01:36.973 | 00:01:37.309  |
| Cone of Cold               | BZWNfmbhQFacd3y9 | 36    | 00:04:36.534 | 00:04:36.850  |
| Greater Cryoblast          | 2G7Qn4NxMCbZ3KBt | 13    | 00:01:11.766 | 00:01:12.210  |
| Blizzard, its cast (trash) | nqg94B7CyLXArjZt | 48    | 00:00:38.770 | 00:00:39.169  |

## Reports

1fdmNCVP39FaZhTg 2,9,12,16,18,23,25,27,37,43-44,48; 2FNr6hYLDpnJgT8M 27,32,49,51,61-62; 2G7Qn4NxMCbZ3KBt
1,7,9-10,12-13,15,18; 2dybkjMpvT1w93GJ 1; 3ByzgAWHGJbrFf8j 2-3,5-6,8; 3Hhf926QYBFVvWDk
2,6,10,13,17,21,24,27,31,34,36,39-41; 3p6DNjrP1qxGCLah 12,19,27,32,38,48,50,57; 43N6vkgJd1y7ZXrL
17,19,23,30,35,45,49,54,56; 6JrXaRYMtzPfWq3v 1; 6c8GvCkpJyw7XarK 1,5,10,14,19,21,23,27,32,35-37,39; 6nY7AgRNyC98Dzpb
2,6,11,18,22,28-29,33,36-39,41,43; 7cKLj8BYxAThVr6m 12; 8Kn4vG6FzRMwfDAk 1-2; BZWNfmbhQFacd3y9
1,8,11,14,17,22,26,30,36,40-41; BpbyNGgrq2f7amZQ 1,6,9,15,20,22,25,31,36,40,42,44,46; BrvYf3kRg6yqtNpj 43,49,51-52;
BthdKPR6xpVGCcQz 1-2; Bwa3HY47LDVvTRyz 21-22,28,35,39; CanqfwLmdpG3z2ZD 2; DhJM7X3LQ4cBafg8 14-15,17-19,32-38;
F43CzLhHxgvXnf1k 56,58-59; HpAVk6rxD13y2LF4 1; Hpd7ThKAxfLcmqw8 7,15,19,32,38,50,57,63; Hr9cJBqR2tGK3nAw 4-5;
JHf4wvxrRyLa6Dt2 1,5,8,15,26,32,36-38; JZfKPYcajbpDz9rM 1,5,9,14,16,21,25,28,33,37,39,41,44; Jk9nV3GPDQWcgmFX 3;
MV3zadtWfwD9cBXQ 10,20,29,33; N3F1MKYxkz6BqALH 3; NAYFXZ7gnpvVcBKq 3,8,12,17,23,28,31,34,41,44,49,51,53-54,57;
NTmQdtYwJL96gDzy 1-2; QFZ9PVA8fjxbc6wp 5-6; QhDjHyVY3vKLxgMW 13-14,18,21,23,28,31; VfrXQ6JYm1pwNc78
1,5,8,11,16,20,24,27,31,34,36-39,41; Y7VPT4MndctHa1yQ 2,6,9,14,18,21,26,32,37,41,45-51; Z4rh3cLxTy72dHKb
4,7,9-10,15,18,22-23,27,29-30,32,34,36,39-41; ZDmFQHghbXnTNdvp 1,3,7,14,17,19,23,26,32,35,37-38,40; Zjym3KkQqPzJXCgW
1; aCKrYFGQHLhVdxZ1 3,8,17,23,27,36,40,43; aG6jdqpvZgkM1bVr 1-2,11-15; aqNYwKk8jF47RAXb
1,5,8,11,14,19,23,34,39,41,43-45,47-48; cjpQCx68vzNb72m3 1; gJGvrhBK74nAz3kM 4,6,13,21,27,34,43,47,53,61-63;
gPn8c9JYhm1HjVbN 1; ghATQXxGmRJa84by 20,33,42,54,63,65-67,70; gtW1PTDBbCjhMHJy 1; j4C3HRkctaQdLNDy
4,6,10,12,14,16,19,23,27,31,35,37-38; jpz3Mc7aRFnNHdAX 1,5,8,12,16,21,25,30,34,38,40,42-43; jw3a6dHcpyADRtGm
1,5,8,12-14; m4QDJYV37BpFXtvb 1,4,6,9,12,17,20,24,28,31,35-38; mRwqZft1ckMnB7X4 17-18,24,30,33,40,49-59;
nJ6pzjVGPrRFQ1Wa 1-2,4,8,13,17,20,24,28,32,37,41,43-45,47-48; nQfPXB3KCm6JYvwj 1-2; nZQV7NcJYCmdaTt9
1,3,7,11,15,17,20,24,28,35,37,39,41-43; nqg94B7CyLXArjZt 9,17,28,41,54,58-59,65-67; p29Wxn8zcGvqPdFm 1;
q2AmvLBHfWP8gYhn 1,10,12,18,21,25,32,38-39,45,48,50-53; q8TyC4VcP2fpWHhv 19,27,34,41,65-66; qAjBzWd7T96Hr4Cy 1;
rjvbDNfBV82apyk3 63,71-72,78,82,87,102,105-112; rtzQR2jwPy4pgkZF 5,13,46,52-53,57-58,60; tH6fK7ACr4nZkMq3 1,8;
wfNzRa47n6vXyPmg 1,8,22,24-25,34; x8thF1P3gBQzkL9j 1,5,8,13,16,20,25,29,36,40,43-44,46-50; y36Cqam7VNpHBLkg
8,13,17-18; z2kb13DNwxm6HjVA 1,7; zBV2bTtxP8j46pJX 1,3,11,15,21,28,32; zvH3GypBmthnVgNr 1,6,10,13,18,23,27,33,38-39
