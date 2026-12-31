# EV-0356: Imbue Striking's chance, its ICD and which hits roll it

- Claim: Imbue Striking 1308935 rolls about its stated 20% on each landed direct hit, each Arcane Missiles missile and
  the start of a Blizzard channel, with its stated 5 s ICD. It never rolls on a damage over time tick, a wand shot or a
  missed cast.
- Sources: Warcraft Logs (forever.warcraftlogs.com), 56 mages in 71 raid reports, listed with their fights under
  §Reports
- Game build: 1.60.1.71619 by report start. The reports are other players', so the hotfix each player ran is not
  recorded
- Date: 2026-12-30 to 2026-12-31
- Pull request: #1887

The game files state ProcChance 20, a 5 s ICD and the harmful-spell bit alone (0x10000) as the proc mask. The proc casts
Arcane Missile 1308937, a missile of 20 yd/s with a range of 30 yd. The scroll's tooltip reads "causing it to
occasionally unleash an Arcane Missile at targets you damage with a spell".

## Method

Take the raid reports of the two days with at most 4 mages and Arcane Missile 1308937 in their ability list. Keep each
mage with 25 or more of its damage events, and only boss fights. Two members can log one raid, so keep a mage's fight
once: drop one with the same mage and boss that starts within 2 minutes of a kept one by the wall clock. Read a fight
between the mage's first and last proc alone, since the logs do not show whether the staff carries the imbue. A proc
logs when its missile lands, up to 1.6 s after the roll. So count a hit only 5.05 s or more after the last proc landed,
and give it a proc that lands in the 1.7 s after it.

- Lone cast: a direct hit on one enemy with no other direct hit or missile of the mage within 1.7 s either side. The
  mage hits that enemy again 2 s or more later.
- Area cast: the hits of one area spell within 30 ms, alone in the same way.
- Arcane Missiles channel: 3 or more missiles, with no direct hit in the 2.3 s before the first. It starts one missile
  interval before its first missile. An interval under 0.65 s is Missile Barrage's.
- Blizzard channel: pulses over 2 s or more, with no other direct hit in the 2.7 s before the first.
- Window: 1.7 s in which only one kind of event lands, and in the 1.7 s before it too.

The intervals are Wilson 95%.

| Roll                                              |       Procs | Rate               |
| ------------------------------------------------- | ----------: | ------------------ |
| Lone cast                                         | 445 / 2,493 | 17.8% [16.4, 19.4] |
| Lone Arcane Blast                                 | 189 / 1,066 | 17.7% [15.6, 20.1] |
| Lone Fire Blast                                   |   112 / 602 | 18.6% [15.7, 21.9] |
| Lone Pyroblast                                    |    79 / 451 | 17.5% [14.3, 21.3] |
| Lone Arcane Wrath                                 |    44 / 233 | 18.9% [14.4, 24.4] |
| Area cast on 2 to 3 enemies                       |     10 / 34 | 29.4% [16.8, 46.2] |
| Area cast on 4 to 6 enemies                       |     20 / 48 | 41.7% [28.8, 55.7] |
| Area cast on 7 or more enemies                    |     39 / 53 | 73.6% [60.4, 83.6] |
| Missile Barrage channel, any of its rolls         |   643 / 907 | 70.9% [67.9, 73.8] |
| Missile Barrage channel, its start                |   157 / 907 | 17.3% [15.0, 19.9] |
| Channel with missiles 1 s apart, any of its rolls |     22 / 31 | 71.0% [53.4, 83.9] |
| Channel with missiles 1 s apart, its start        |      1 / 31 | 3.2% [0.6, 16.2]   |
| Blizzard channel, by 0.8 s after its first pulse  |      5 / 10 | 50.0% [23.7, 76.3] |
| Blizzard channel, later                           |      0 / 10 | 0.0% [0.0, 27.8]   |
| Window of Blizzard pulses alone                   |      7 / 77 | 9.1% [4.5, 17.6]   |
| Window of Flamestrike's ground ticks alone        |       4 / 7 | 57.1% [25.0, 84.2] |
| Window of damage over time ticks alone            |   5 / 1,231 | 0.4% [0.2, 0.9]    |
| Window of Ignite ticks alone                      |     0 / 262 | 0.0% [0.0, 1.4]    |
| Window of missed or resisted casts alone          |     0 / 183 | 0.0% [0.0, 2.1]    |
| Window of wand shots alone                        |     0 / 117 | 0.0% [0.0, 3.2]    |
| Window with nothing landed                        |  11 / 4,946 | 0.2% [0.1, 0.4]    |

## Findings

- ICD: of 5,967 gaps between two landings in a fight, 2 are under 4 s and 86 under 5 s. The two missiles' flights differ
  by up to 1.6 s.
- Chance: a Missile Barrage channel fires 4.5 missiles on average. At 20%, those and the start give 71%.
- Chance: a lone cast reads a little under 20%. A hit made with another staff between two procs lowers the count.
- Area casts: the share rises with the enemies hit, so each enemy rolls. It stays under 20% an enemy, and an enemy that
  dies before the missile lands logs no proc.
- Blizzard: the channel rolls as it starts, and its pulses do not. All 5 procs of the 10 lone channels come by 0.8 s
  after the first pulse.
- Arcane Missiles: the start of a Missile Barrage channel rolls. The start of a channel with missiles 1 s apart gives 1
  proc where 20% expects 6, though EV-0219 finds that start rolling Kindling Stave. One mage cast 14 of the 31 channels,
  too few to tell the two apart, so the sim rolls both starts.
- Flamestrike: its ground ticks roll in the few windows that hold nothing else.
- Damage: of 6,519 procs 266 miss (4.1%), and 22.8% of the landed ones crit. The crits take the same crit damage bonus
  as Arcane Missiles.
- A landing that deals no damage and starts no area, such as Counterspell's, was not counted.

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
