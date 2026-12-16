# EV-0286: Abysswalker Greathammer's Light in the Dark rate and damage

- Claim: Abysswalker Greathammer (280206) procs Light in the Dark (1307940) at 1.5 PPM on landed melee hits priced at
  3.6 s, measured, and an Undead or a Demon takes three times its damage.
- Later count: the rate, §Count of the 2026-12-09 to 2026-12-16 reports
- Later count: the damage to Undead and Demons, §Count of the 2026-12-14 to 2026-12-15 reports
- Sources: Warcraft Logs reports on forever.warcraftlogs.com, seven paladins with the hammer. The fights: Lr8KCfwyTW2mBqtn 1-2; cD6fXHwAnN23BjtC 30; CF2PdR34XqArZvTG 26; anJw8pkZRrXFTz6L 47; zTnH3k2cMbCPhatr 36; PNaVHZfq8WQyx7nF 32; tFqyVKYcHApnzJbW 75.
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC. The reports are other players', so the hotfix each player ran is not recorded.
- Date: fights from 2026-12-10 01:17 UTC to 08:46 UTC.
- Pull request: #1512

Light in the Dark states 168 Holy damage with a variance of 0.2, no coefficient and no proc row. Its second effect holds the 3 of the tooltip's "Deals 3 times as much damage to Undead and Demons". The hammer is a two-hander, so no hand split enters the count.

## Method

Take each wearer's damage events of the fights the Sources name. One wearer is a paladin on a target that cannot die, over 37 minutes of white swings in two fights under Seal of Light. The other six are Retribution paladins on one kill of Kathris the Haunted each, found through that boss's rankings filtered to the hammer.

- Count each landed melee hit as one roll, priced at the weapon's 3.6 s. The hits are white swings, Holy Strike, Seal of Command strikes (20424), Seal of Righteousness hits (25713), Judgement of Command's damage (20966) and Windfury Totem hits. Judgement of Command rolls once in these reports (EV-0155).
- Leave out periodic ticks and every hit of a spell on the magic or ranged table.
- Leave out killing blows. The wearers' rolls hold four, none with a proc.
- Count a proc as a damage event of Light in the Dark, a missed one included. Every proc logs within 1 ms of a counted roll.
- Read the damage off `unmitigatedAmount`, which holds the caster's modifiers and none of the target's damage taken modifiers.
- If the same paladin's Exorcism (10314) or Holy Wrath (10318) hits a target, count it as Undead or Demon. Both spells hit only those two creature types.

## Damage

| Hits                                         | Count |  Mean | Lowest | Highest |
| -------------------------------------------- | ----: | ----: | -----: | ------: |
| White-swing session, hits that did not crit  |    62 | 197.3 |    165 |     225 |
| Every hit with no stack of Vengeance (20050) |    13 | 181.1 |    169 |     194 |
| Every hit with five stacks of Vengeance      |    39 | 206.9 |    187 |     225 |
| Every hit without Crusader's Wrath (27499)   |    55 | 198.1 |    165 |     225 |
| Every hit with Crusader's Wrath              |    22 | 197.7 |    169 |     224 |

- The rows on Vengeance and Crusader's Wrath are of the white-swing session and count its crits too, each at its amount before the crit bonus.
- A crit deals 1.5 times the hit in every report.

## Findings

- Light in the Dark: it can miss. 3 of the 90 procs on the raid targets missed, and none of the 77 on the first target did.
- Light in the Dark: abilities proc it. 54 of the 90 raid procs sit on a roll that is no white swing.
- Undead and Demons: they take three times the hit.
    - Count: §Count of the 2026-12-14 to 2026-12-15 reports
- Spell power: the hit takes none. Crusader's Wrath adds 65 and moves the mean by -0.4 (55 hits without, 22 with).
- Vengeance: the hit takes its Holy damage bonus. The hits at five stacks read 1.14 times those at none, and five stacks state 15%.
- Base amount: the hits with no stack of Vengeance read 181.1, 8% over the spell's 168. The log holds no gear or talents for that paladin, so the cause is not read.

## Count of the 2026-12-09 to 2026-12-16 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006), the wearers EV-0293 takes: 111 reports,
  listed below
- Game build: 1.60.1.71346, and 1.60.1.71427 from 2026-12-14 18:41 UTC. The reports are other players', so the hotfix
  each player ran is not recorded. The window spans the 16 December class tuning (push 115073), split below
- Date: 2026-12-09 to 2026-12-16
- Pull request: pending

The count is EV-0293 §Method.

11,391 procs on 126,717 rolling hits, 90 wearers, 112 runs: all hits 1.498 [1.469, 1.525], paladins in. Without them it
reads 1.484 [1.428, 1.536] (3,653 procs, 31 wearers). The rate is measured: the one-hand white rate agrees, 1.53 [1.41,
1.65] (1,235 procs on 13,412 lone units, 88 wearers), and three classes wear it. Specials 1.13 [0.86, 1.97], 27 procs
on 399 lone units. Direct: window [-10, 100] ms. Feral druids' 13 runs are left out. The reports before 2026-12-16 read
1.49 (9,112 procs, 94 runs), the later ones 1.51 (2,279 procs, 18 runs).

| Class   | Wearers | Procs |   Hits |
| ------- | ------: | ----: | -----: |
| Paladin |      59 | 7,738 | 85,677 |
| Shaman  |      29 | 3,455 | 38,601 |
| Warrior |       2 |   198 |  2,439 |

Reports: 12D3Ck6az48vwxgY; 3DPNfkvrM6TtzX1F; 3dmnQZcrV6Wqwxz8; 3hXa6K2WRYdPmA9t; 46QpfkDtcRqMxTFg; 4DmfxaACqpnMTR7d;
62fM9Vw3WCKnqhXd; 64Ay9XnWq3wT8hNY; 6bcj9HCXmfthRBJZ; 6pKT8HAwV24yBkf7; 78Ry9JFzGD64kHZh; 7GMV1AxtWndb39Yg;
7dFqWgtAHjnZy3cN; 8DahXPj1k6Y4dwW3; 9X3ywLCb8RGVMgmY; ACDZKLmVkQdfgG12; AKBJ9RcmN6XfG8Qa; CF2PdR34XqArZvTG;
Cm7wW6KYtTyhVAcn; DLdRJMV6PTAwQpkv; DkAj2CJbB8N7at4Q; Dt38dvrRCxb6y1gn; Fa3BMWpGLm9C81r6; FhgHZC9GyWKLA1P4;
FtzYAnTmLxC1wyKv; G3ZKXYry8LPTQgBh; JRCDz1KQ7bYkLwTd; JVXjWFNqRL2h7TGY; JhrygW12wjaP7KBX; Jqz9Hd13VfMwNWhK;
JtjFxmH37gRvpwAM; Jyfrtjdg7RnqKFYA; KDaAQ1p7b9mJcrzj; KMwRXbWv7QNF6LTZ; KTPW6BxQm8JMVCqZ; L29V4Q7A8DGYxjTJ;
LGC84FyAZkJQn2wM; LcxkQTF9JaqmV6Xf; LnDYFfTRad97X6wQ; M6hHafmt3ZpGcJFV; MNkFfZPjbgtwyLa9; MaAqGNdFm7gVpz2Q;
MbX9PnaVgBd1W4YL; NKkV27hRxGrgMAfn; NQtnapkPKRF2YWAx; Ndk2zyanY6GRvXbw; PQXgMG2fC7xawZKk; PYwCLMcq8TgJr1D6;
PdHt7Z3G8TDx6gzw; PkYh4m3KbJdL8CZa; Q8d32LGzfyR4kgHw; QX6LThJFNAGkapDx; Qkfn12gHv6apTmDZ; RFktDahJyPTjKM24;
RQdN4brpk6L79KGt; RQjdnX3VxvKpY1tw; RqxWQK4F7nYwVhXM; Twr6pV8L2PDmQjWn; VFTCDmRXQW2GNtxP; Vr1TcHbXzRDMqYKn;
VtB4TGg89f2QJNjA; W4LnmVqjDNBh9Cb8; X3hKt7br2wzPHx6c; X9cQktYhgrnbGJBy; Y4PxBHFGw2mK1qDM; YVA4xBXhrc2JMpka;
YcBvrpKWXDGkaJ18; Ymz7Jr4RZjGdxht9; Z19C2pcWHyTKYhMx; ZdKjkW2y41tb9VDq; aK2Gq3gT6HFZCLAx; ahyzp9bjKVQHBNgq;
anJw8pkZRrXFTz6L; at6GY9mVXj7RMZhH; bVXqgtnPY4TCyQWm; bvB9pDzy3XrtA1Vg; cJYFTQWMhL4xjNGk; cMBWq21JPnZ9p8mf;
chV1N3trYHgbTqwD; dGRbxqvT1t3VNBmH; dNxjJLTG2z4gBvD1; dXnrcMRmAfCV7J8w; daR38tFfgwXjJbWz; fQk91Tpav3bd8LJh;
fRhMDw7AzyBJ1CL2; fw6zZq9Vhvm8T42g; gVP9n7Hf8YtvKkq3; gnh8cXA6pD7xNaCL; hYRMZ9gmT2CBr84Q; haGq284VcRwHt3Yx;
jNzgd8D6wmVYBhny; kMvcxpWy84gtQfjP; kY3wz61rqvHxTDAa; mjwzXrHZ8NGBQ1Kg; pfYXxVn8CqB6HQwc; qCXvZjFaBVPR4M2T;
rknY76QNLXMFHbJK; rmV821MjvBJ943Zh; rxZw7zd3WKjQpAYm; t67pL3JWKVjkZHXb; tFqyVKYcHApnzJbW; w6hBa2ZRqxgP19HQ;
wQ3BX2aVCJAHPFYq; wpkhyHrJPqdfYTa6; xRFjWZqyVHJ64aGD; yT9KHDzcFLngG6Qk; yXpTwCxaB6YRfDLn; zBAZhRdt9yrpM8w7;
zDdfK8amLcHybvFJ; zda1rQDHht9bR74W; zkt36Kbx1amqjTgy.

## Count of the 2026-12-14 to 2026-12-15 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com), every report with a Light in the Dark hit inside the windows below:
  160 reports, 82 wearers (US 5,564 hits, EU 3,881), listed below
- Game build: 1.60.1.71427. The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-12-14 21:00 to 2026-12-15 12:22 UTC
- Pull request: #1605

Take every Light in the Dark hit that landed without a crit, and read its `unmitigatedAmount`.

- Count EU hits from 2026-12-14 21:00 UTC and US hits from 2026-12-15 01:00 UTC. Every region listed 71427 from
  2026-12-14 18:41 UTC, and the first hit at three times the damage logs at 20:53 UTC in the EU and at 01:12 UTC in the
  US. KR and TW log no hit in the window.
- Count a target as Undead or Demon when players' Exorcism or Holy Wrath lands on its NPC id three times or more in
  the reports from 2026-12-01 on that log any item spell with a creature type factor (401 NPC ids).

| Target          |  Hits |  Mean | Median | 10th percentile | 90th percentile |
| --------------- | ----: | ----: | -----: | --------------: | --------------: |
| Undead or Demon | 1,179 | 565.8 |    570 |             486 |             646 |
| Any other       | 8,266 | 191.8 |    192 |             163 |             218 |

- Undead and Demons: 1,168 of the 1,179 hits read 300 or more, and those read 2.96 times the mean on other targets.
  The other 11 were not read.
- Other targets: 1 of the 8,266 hits reads 300 or more.

Reports: 1QXPJrxFTwNkn7jc; 1pNdw8qfhPzyMF2V; 2cKxdqzLAyVRpJtY; 2jcYJnTpZqzAW1m8; 2jxPY1qQGByzpV9R; 3gzYxA4wJDhytPpR;
3rnMDAd8GQVq21PN; 49hXKjg6AWbdf8nJ; 4YdCbvABkQrnyxT2; 4ZnfPTkNbQXVFtcw; 4rZMp2dNBRGTF1YD; 6AfdJrYbNVyMBH4Z;
6Bc7M4kDThpg2aA3; 6HC2qJTcaZtMpA9P; 6xFgW491tHPDAQw8; 7VPyKDfx89tqgY12; 7rRpPg3kwhLbmTDQ; 813nZYtRMaBFw2rH;
96KbmtNQMjvgRxaH; 9bxQdf6LZH37pXJW; 9v6JDXhCkyfcRHKA; A6RKZJMHrdCXmpLD; AVHM1a2Gx4c7BJCq; B1qpfAcFDtnvmaz3;
Bdn4txCXJTv2M6Zp; BhZtLqxrjbQ1YNcv; CNJ2Kwkt1WxAZDfj; Cb1Mv9mBcJywgRfN; CcrYxjFNgy1XZw3L; D1bCKANjcqyVfYT8;
DKhAvmCbBjcry9JZ; DQ4MLkjbF81WrpCy; DRB7zHmLKAkf6a21; DnrV2W6NfyvTxpAB; F8CQTz13KMnDvVRg; FDhtMqZJCYwAm2Lx;
FMcpBfA8Db6wgQCG; GJfkY6n8v34BhVK7; Gbt61Y7RwkPgzW39; GyK2hPa9MN8rQ6tC; HFqnLf8J7Nbm1dyz; HkTWavyVtPhZ42w9;
HwZjWBG9y14Dqpnx; J3dR2VzWNLCBQFA8; JzgkvdtP6NFr1pqB; KHqn9tYhAvy3G4ZB; L69rVQvyFKTR87YA; L8XxaWyJhjPp6RHt;
L9ybfB4dnAthNRQ7; La8xkXN4RPy3QbCq; LcrNTkgP67pfzxVR; LnJktaXdj7MCpvRQ; MJ9xapANbtmFWd2c; MbmGB1TP42JjkFfH;
MmRh9VC8Qxy6Krpk; NaBLdyCWfDJtk8nw; NjyWxztp3mVXRGFw; PGDXq6ZwLVzjCJhr; PHKCc78Xw4Wkb3pg; PQJYTzXp17FxgBMW;
QBLtpwh3JMRz8HZy; QD1WjPTCfwpvGHB3; Qf4aqMpdAtYcv9b6; R7wk2V8GmLC9DaqX; RGMWCcrHkx2XZbFj; RNmHkGf2W8z17wQa;
Rqg76j2WH8zpnKr1; T4ChV1ND3LqWdgZz; T8NPnZq3rBF2JV1z; TB21rFKZaLVt8Dvn; TcHZ2LA6m1byrGJB; TjgBkr9KXyPfLC86;
V1aQbpykcRCXMWrJ; VrNjbnmxpdX9P3tq; VwtYhKyTqALJWPgH; W2KRy1XPmQ6zbCw9; WCjFvtAbpD8h1xYd; WFhKVPdarwtXQHjL;
WPxdHMyhcT4KXJv3; X68zfLnPktZqwmKB; X9yk413KCTNMmwtJ; XAdKPaDJmWNbZxYw; XZGqYBmbwx2N47hF; XaczPv1y6GAtW2M3;
Xdh8vAg4rZaPyYnD; Y3zy6jZFgvaXkJNM; YG46k8yQpDhbCqvr; YcnVB1rfF7kM8dmW; Yg3zQVGwFyMWR6DB; aKZJX2chmdTgkb91;
ag8MmGjWhZvPb193; bkFpZcVnaq9vNzYJ; bv3DGayJVwzHFqCg; cAYVKFN9TrC2MHxv; cfJQhGNbkYXx9Z4D; cwrQknh7tZC3XgRb;
czG498gBJTNtkKwM; d2B19c3ZNyvVMaCf; d2rWCAVmwgJa9f1k; dmYtZ7gj8zBkTC3W; dtCqfWbpakJh7VFr; f7KHhWt8zZbjd4TY;
fATBKdNQ9yaC1GtW; fgzVXnQtGbRLwqHJ; ft81gadj2XAZJqTh; gDTMrCfmxqPZcN24; gNzXb9ynchAtHpCJ; gPvN6x2rTn8A9XhL;
gdLQ97CDzNphJPjH; gtZAQfp7YVwzaLqD; h1Z7dNtFBGcnk4gR; hdgx2KtrR4vaz7Gj; jxLHP16YBWzbADXT; k2aMRvZXAx6Lr1Bq;
kVvx4FwmXr9MJKh1; kbMRzmwj78XtTDJV; kyfnwv746KzmpFa3; m8vrtTGxWwh46fP7; mKC28qkdwGARpTBQ; mVgQqYxvync9kNWG;
mp3QxB4wVAaGRYr6; nGavDmNwhxCXKp7P; nKj1P2fQ9v6z7Rbq; nLDWMarT48z6Qmgy; nMG83AmCKbZF4TwL; nqp1jXdaWmAZNCKJ;
nvKm8VfZQ4PMTxzD; p3JqcQAm6CWRk8Hv; pbcYLrNkA9Hhf4Dx; qCN7LjTY1rcZQ9WD; qfFQxh2pTtNy6X7V; qgKYZVmMwbhrGCA2;
qmdFX4c9QCwZY2Va; rANfPBGJjvTWKHDp; rATMqyFBW8wJmbK7; rHXyhKGFD7M2qC1t; rJb183zm42FLHxvy; rtXRpFvQY1KWg4ZH;
tYF86mBf9TdMjnZy; tyPKrCQ8wDfgqa6F; vRCVqa3mj6DZx8Kp; vaxL6JPpBQw7mhr4; vxMXAgJqFhrkVnTb; w2qzBK4vLpTZym1X;
w87MgThz1QdRKtAp; wDvQh6nRdmTCzj9g; wqZvYHa42G93pr7f; xV9b76kzQDvhdH2n; xmFDaLMRPdJBztT9; xrbZfpG1MCL6zmRj;
yG4JPhd7CDBrTqwc; yGcFBfMjq49hnK86; yJmfQjhBznNAqwPG; yNmBa7HCj9TPqt32; yqCnAfJjPwMQRdcF; yqTAQv2nfVR3zr8c;
z4MKd8ctVr1BA3W7; z8B1wgkmx3jFpMNv; zcHj1n8khbP4a7tq; zy4r7QPFwg9h63L8.
