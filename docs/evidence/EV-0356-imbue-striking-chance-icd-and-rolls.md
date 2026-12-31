# EV-0356: Imbue Striking's chance, its ICD and which hits roll it

- Claim: Imbue Striking 1308935 rolls about its stated 20% on each landed direct hit and each Arcane Missiles missile, with its
  stated 5 s ICD, and never on a damage over time tick, a wand shot or a missed cast.
- Sources: Warcraft Logs (forever.warcraftlogs.com), 111 mages in 104 raid reports, listed with their fights under
  §Reports
- Game build: 1.60.1.71619 by report start. The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-12-30 to 2026-12-31
- Pull request: #PRNUM

The game files state ProcChance 20, a 5 s ICD and the harmful-spell bit alone (0x10000) as the proc mask. The proc casts
Arcane Missile 1308937, a missile of 20 yd/s with a range of 30 yd. The scroll's tooltip reads "causing it to
occasionally unleash an Arcane Missile at targets you damage with a spell".

## Method

Take the raid reports of the two days with at most 4 mages and Arcane Missile 1308937 in their ability list. Keep each
mage with 25 or more of its damage events, and only boss fights. Read a fight between the mage's first and last proc
alone, since the logs do not show whether the staff carries the imbue. A proc logs when its missile lands, up to 1.6 s
after the roll. So count a hit only 5.05 s or more after the last proc landed, and give it a proc that lands in the
1.7 s after it.

- Lone cast: a direct hit on one enemy with no other direct hit or missile of the mage within 1.7 s either side. The
  mage hits that enemy again 2 s or more later.
- Area cast: the hits of one area spell within 30 ms, alone in the same way.
- Channel: 3 or more Arcane Missiles missiles, with no direct hit in the 2.3 s before the first. It starts one missile
  interval before its first missile. An interval under 0.65 s is Missile Barrage's.
- Window: 1.7 s in which only one kind of event lands, and in the 1.7 s before it too.

The intervals are Wilson 95%.

| Roll                                              |         Procs | Rate               |
| ------------------------------------------------- | ------------: | ------------------ |
| Lone cast                                         |   728 / 4,169 | 17.5% [16.3, 18.6] |
| Lone Arcane Blast                                 |   303 / 1,795 | 16.9% [15.2, 18.7] |
| Lone Fire Blast                                   |     169 / 958 | 17.6% [15.4, 20.2] |
| Lone Pyroblast                                    |     134 / 788 | 17.0% [14.5, 19.8] |
| Lone Arcane Wrath                                 |      80 / 395 | 20.3% [16.6, 24.5] |
| Area cast on 2 to 3 enemies                       |       19 / 51 | 37.3% [25.3, 51.0] |
| Area cast on 4 to 6 enemies                       |       32 / 77 | 41.6% [31.2, 52.7] |
| Area cast on 7 or more enemies                    |       56 / 86 | 65.1% [54.6, 74.3] |
| Missile Barrage channel, any of its rolls         | 1,156 / 1,629 | 71.0% [68.7, 73.1] |
| Missile Barrage channel, its start                |   281 / 1,629 | 17.2% [15.5, 19.2] |
| Channel with missiles 1 s apart, any of its rolls |       49 / 74 | 66.2% [54.9, 76.0] |
| Channel with missiles 1 s apart, its start        |        1 / 74 | 1.4% [0.2, 7.3]    |
| Window of damage over time ticks alone            |     9 / 2,032 | 0.4% [0.2, 0.8]    |
| Window of Ignite ticks alone                      |       0 / 432 | 0.0% [0.0, 0.9]    |
| Window of missed or resisted casts alone          |       0 / 277 | 0.0% [0.0, 1.4]    |
| Window of wand shots alone                        |       0 / 168 | 0.0% [0.0, 2.2]    |
| Window of Flamestrike's ground ticks alone        |        6 / 13 | 46.2% [23.2, 70.9] |
| Window with nothing landed                        |    21 / 7,703 | 0.3% [0.2, 0.4]    |

## Findings

- ICD: of 10,749 gaps between two landings in a fight, 5 are under 4 s and 169 under 5 s. The two missiles' flights
  differ by up to 1.6 s.
- Chance: a Missile Barrage channel fires 4.5 missiles on average. At 20%, those and the start give 71%.
- Chance: a lone cast reads a little under 20%. A missile whose target dies in flight never logs, and neither does a
  hit made with another staff between two procs. Both only lower the count.
- Area casts: the share rises with the enemies hit, so each enemy rolls. It stays under 20% an enemy, since many of
  them die before the missile lands.
- Arcane Missiles: the start of a Missile Barrage channel rolls. The start of a channel with missiles 1 s apart gives 1
  proc where 20% expects 15, though EV-0219 finds that start rolling Kindling Stave. Three mages cast 46 of the 74
  channels, too few to tell the two apart, so the sim rolls both starts.
- Flamestrike: its ground ticks roll in the few windows that hold nothing else.
- Damage: of 11,728 procs 473 miss (4.0%), and 22.3% of the landed ones crit where the same mages' Arcane Missiles crit
  23.0%. The crits take the same crit damage bonus as Arcane Missiles.
- A landing that deals no damage, such as Counterspell's, was not counted.

## Reports

1fdmNCVP39FaZhTg 2,9,12,16,18,23,25,27,37,43-44,48; 2FNr6hYLDpnJgT8M 27,32,49,51,61-62; 2G7Qn4NxMCbZ3KBt
1,7,9-10,12-13,15,18; 2djKGczV6QgnavZ4 1-2,6,9,12,17,21,25,28,32,35,37-40,42; 2dybkjMpvT1w93GJ 1; 3ByzgAWHGJbrFf8j
2-3,5-6,8; 3Hhf926QYBFVvWDk 2,6,10,13,17,21,24,27,31,34,36,39-41; 3aTXmRrbYhkLfVBd 1; 3p6DNjrP1qxGCLah
12,19,27,32,38,48,50,57; 43N6vkgJd1y7ZXrL 17,19,23,30,35,45,49,54,56; 4nhLNcwPk8dgb7Wf 1; 6DqAK3Qp4HmBT9gc 3;
6JrXaRYMtzPfWq3v 1; 6c8GvCkpJyw7XarK 1,5,10,14,19,21,23,27,32,35-37,39; 6nY7AgRNyC98Dzpb
2,6,11,18,22,28-29,33,36-39,41,43; 6znqKCXYgcJ3QTtR 8-9; 7cKLj8BYxAThVr6m 1,7,12,19,21,28,36,42,49,58,62,68,72-74;
8Kn4vG6FzRMwfDAk 1-2; 96dn278amqWBjHRy 1; BZWNfmbhQFacd3y9 1,8,11,14,17,19,22,26,30,36,40-41; Bp8WJkywQgrL2tvn
26-27,33,40,44; BpbyNGgrq2f7amZQ 1,6,9,15,20,22,25,31,36,40,42,44,46; BrVAPmpFvJxXwtLg
1,7,12,19,21,29,37,43,50,59,63,69,72-74; BrvYf3kRg6yqtNpj 43,49,51-52; BthdKPR6xpVGCcQz 1-2; Bwa3HY47LDVvTRyz
21-22,28,35,39; CanqfwLmdpG3z2ZD 2; DXbz7V8pgRfdm26w 27-28,34,41,45; DhJM7X3LQ4cBafg8 14-15,17-19,32-38;
F43CzLhHxgvXnf1k 56,58-59; F8YMv6akDHVRrzCc 12,19,27,32,38,48,50,57; FGKJBqMagAjwf6yb 7,15,19,32,38,50,57,63;
FnhCvjpYwfmJ1RZB 2,6,9,14,17,20,25,31,36,40,44-50; HpAVk6rxD13y2LF4 1; Hpd7ThKAxfLcmqw8 7,15,19,32,38,50,57,63;
Hr9cJBqR2tGK3nAw 4-6; Hyhng9R4bK6FXjtZ 3,10,12,16,19,26,37,43,47-49; JHf4wvxrRyLa6Dt2 1,5,8,15,26,32,36-38;
JZfKPYcajbpDz9rM 1,5,9,14,16,21,25,28,33,37,39,41,44; Jk9nV3GPDQWcgmFX 3,9; Jm1jN3zvZnWhDTAM
1,5,8,11,14,19,23,34,39,41,43-45,47-48; LzvtaYbBfkQCFyRx 1; MV3zadtWfwD9cBXQ 10,20,29,33; N3F1MKYxkz6BqALH 3;
NAYFXZ7gnpvVcBKq 3,8,12,17,23,28,31,34,41,44,49,51,53-54,57; NTmQdtYwJL96gDzy 1-2; P9GmHYxNh8nzyCkT
1,6,9,15,20,22,25,31,36,40,42,44,46; PAwKdtM8JTVcYqLD 1,3,7,11,15,17,20,24,28,35,37,39,41-43; QFZ9PVA8fjxbc6wp 5-6;
Qg9JaLGcCNVbKqRD 21,34,43,55,64,66-68,71; QhDjHyVY3vKLxgMW 13-14,18,21,23,28,31; V8LPmFYghzwbrjqQ
1,5,10,14,19,21,23,27,32,35-37,39; VfrXQ6JYm1pwNc78 1,5,8,11,16,20,24,27,31,34,36-39,41; WHJZxrvzTYgfj8KN
1,6,9,15,20,22,25,31,36,40,42,44; Y7VPT4MndctHa1yQ 2,6,9,14,18,21,26,32,37,41,45-51; Z4rh3cLxTy72dHKb
4,7,9-10,15,18,22-23,27,29-30,32,34,36,39-41; ZDmFQHghbXnTNdvp 1,3,7,14,17,19,23,26,32,35,37-38,40; Zjym3KkQqPzJXCgW
1; aCKrYFGQHLhVdxZ1 3,8,17,23,27,36,40,43; aG6jdqpvZgkM1bVr 1-2,11-15; aYhv9Cm1GKrML7Wx 1; aqNYwKk8jF47RAXb
1,5,8,11,14,19,23,34,39,41,43-45,47-48; b2GwYTACgdfRBh3q 3,10,12,16,19,26,37,43,47-49; cjpQCx68vzNb72m3 1;
crdaB1HfD3Q9k7Gm 1,5,8,12-14,20,23,25-26,31,34,38-39,43,45-46,48,50,52; dGRAgQp3Pfnzarcj 1-2; fcHzKDk1GV3haL2A
1,5,9,14,16,21,25,28,33,37,39,41,44; gJGvrhBK74nAz3kM 4,6,13,21,27,34,43,47,53,61-63; gPn8c9JYhm1HjVbN 1;
gY3BTDJPh7j6xVAr 1,5,8,12-14,20,23,25-26,31,34,38-39,43,45-46,48,50,52,55-57; ghATQXxGmRJa84by
20,33,42,54,63,65-67,70; gtW1PTDBbCjhMHJy 1; hwWHF7M4yxvm1n86 5; j4C3HRkctaQdLNDy
4,6,10,12,14,16,19,23,27,31,35,37-38; jDhvBzb9TwFWym1N 40-41,50-54; jpz3Mc7aRFnNHdAX
1,5,8,12,16,21,25,30,34,38,40,42-43; jq17kR8FLDCpgwNT 3,7,12,16,21,23,25,29,34,37-39,41; jw3a6dHcpyADRtGm
1,5,8,12-14,20,23,25-26,31,34,38-39,43,45-46,48,50,52,55-57; m4QDJYV37BpFXtvb 1,4,6,9,12,17,20,24,28,31,35-38;
mRwqZft1ckMnB7X4 17-18,24,30,33,40,49-59; nJ6pzjVGPrRFQ1Wa 1-2,4,8,13,17,20,24,28,32,37,41,43-45,47-48;
nQfPXB3KCm6JYvwj 1-2; nZQV7NcJYCmdaTt9 1,3,7,11,15,17,20,24,28,35,37,39,41-43; nqg94B7CyLXArjZt
9,17,28,41,54,58-59,65-67; p29Wxn8zcGvqPdFm 1; q2AmvLBHfWP8gYhn 1,10,12,18,21,25,32,38-39,45,48,50-53;
q8TyC4VcP2fpWHhv 19,27,34,41,65-66; qAjBzWd7T96Hr4Cy 1-2,6,10,13,17,21,24,27,31,34,36,39-41; qz6Qm2BLrYXKCG3y
6-7,11,14,17,22,26,30,33,37,40,42-45,47; rjvbDNfBV82apyk3
3,6,12,15,19,24,28,35,39,42-43,45-49,54-56,63,71-72,78,82,87,102,105-112; rtzQR2jwPy4pgkZF 5,13,46,52-53,57-58,60;
tH6fK7ACr4nZkMq3 1,8,10,14,17,24,35,41,45-47; vTyRx2A8WmDrtH7X 1,5,10,14,19,21,23,27,32,35-37,39; wfNzRa47n6vXyPmg
1,8,22,24-25,34; x8thF1P3gBQzkL9j 1,5,8,13,16,20,25,29,36,40,43-44,46-50; xtFNz12hkmRXVaT3 4; xvGwPRrQL61tXqnZ 3-4;
y36Cqam7VNpHBLkg 8,13,17-18; z2kb13DNwxm6HjVA 1,7; zBV2bTtxP8j46pJX 1,3,11,15,21,28,32; zN3CG76T8WprjL2X 4;
zYNLQhPXRkavp8m3 3,7,12,16,21,23,25,29,34,37-39,41; zqBtZ3GK9jV87pwn 1,6,10,13,18,23,27,33,38-39; zvH3GypBmthnVgNr
1,6,10,13,18,23,27,33,38-39
