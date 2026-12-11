# EV-0286: Abysswalker Greathammer's Light in the Dark rate and damage

- Claim: Abysswalker Greathammer (280206) procs Light in the Dark (1307940) at 1.5 PPM on landed melee hits priced at
  3.6 s, measured, and an Undead or a Demon takes no more damage from it than another target.
- Later count: the rate, §Count of the 2026-12-09 to 2026-12-11 reports
- Sources: Warcraft Logs reports on forever.warcraftlogs.com, seven paladins with the hammer and one with two procs of it. The fights: Lr8KCfwyTW2mBqtn 1-2; cD6fXHwAnN23BjtC 30; CF2PdR34XqArZvTG 26; anJw8pkZRrXFTz6L 47; zTnH3k2cMbCPhatr 36; PNaVHZfq8WQyx7nF 32; tFqyVKYcHApnzJbW 75.
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC. The reports are other players', so the hotfix each player ran is not recorded.
- Date: fights from 2026-12-10 01:17 UTC to 08:46 UTC.
- Pull request: #1512

Light in the Dark states 168 Holy damage with a variance of 0.2, no coefficient and no proc row. Its second effect holds the 3 of the tooltip's "Deals 3 times as much damage to Undead and Demons". The hammer is a two-hander, so no hand split enters the count.

## Method

Take each wearer's damage events of the fights below. One wearer is a paladin on a target that cannot die, over 37 minutes of white swings in two fights under Seal of Light. The other six are Retribution paladins on one kill of Kathris the Haunted each, found through that boss's rankings filtered to the hammer.

- Count each landed melee hit as one roll, priced at the weapon's 3.6 s. The hits are white swings, Holy Strike, Seal of Command strikes (20424), Seal of Righteousness hits (25713), Judgement of Command's damage (20966) and Windfury Totem hits. Judgement of Command rolls once in these reports (EV-0155).
- Leave out periodic ticks and every hit of a spell on the magic or ranged table.
- Leave out killing blows. The wearers' rolls hold four, none with a proc.
- Count a proc as a damage event of Light in the Dark, a missed one included. Every proc logs within 1 ms of a counted roll.
- Read the damage off `unmitigatedAmount`, which holds the caster's modifiers and none of the target's.
- If the same paladin's Exorcism (10314) or Holy Wrath (10318) hits a target, count it as Undead or Demon. Both spells hit only those two creature types.

## Damage

| Hits                                              | Count |  Mean | Lowest | Highest |
| ------------------------------------------------- | ----: | ----: | -----: | ------: |
| White-swing session, hits that did not crit       |    62 | 197.3 |    165 |     225 |
| Every hit with no stack of Vengeance (20050)      |    13 | 181.1 |    169 |     194 |
| Every hit with five stacks of Vengeance           |    39 | 206.9 |    187 |     225 |
| Every hit without Crusader's Wrath (27499)        |    55 | 198.1 |    165 |     225 |
| Every hit with Crusader's Wrath                   |    22 | 197.7 |    169 |     224 |
| Kathris the Haunted kills, hits that did not crit |    68 | 198.0 |     92 |     225 |

- The rows on Vengeance and Crusader's Wrath are of the white-swing session and count its crits too, each at its amount before the crit bonus.
- A crit deals 1.5 times the hit in every report.
- The 68 raid hits land for 1.10 times `unmitigatedAmount` on 57 and for the same amount on 11.
- Two raid hits of one wearer read 92 and 100, under the spell's lowest roll of 151.2. Their cause was not read.

## Findings

- Light in the Dark: it can miss. 3 of the 90 procs on the raid targets missed, and none of the 77 on the first target did.
- Light in the Dark: abilities proc it. 54 of the 90 raid procs sit on a roll that is no white swing. Per roll, the raid's white swings read 12.2% (36 of 294) and its other hits 8.9% (54 of 606). This count cannot tell the two apart.
- Undead and Demons: the hit deals no three times as much. All 90 raid procs are on a target that Exorcism or Holy Wrath of the same paladin also hits. The 68 that hit without a crit read a mean of 198.0 before the target's modifiers.
- Undead and Demons: in rRHFmtvQpkyWdxaN fight 51 a paladin's two procs read 160 and 175 and land for 177 each. Both hit Giant Infernals, which the same paladin's Exorcism hits in that fight. The gear snapshots show another weapon there, so the fight enters no rate.
- Spell power: the hit takes none. Crusader's Wrath adds 65 and moves the mean by -0.4 (55 hits without, 22 with).
- Vengeance: the hit takes its Holy damage bonus. The hits at five stacks read 1.14 times those at none, and five stacks state 15%.
- Base amount: the hits with no stack of Vengeance read 181.1, 8% over the spell's 168. The log holds no gear or talents for that paladin, so the cause is not read.

## Count of the 2026-12-09 to 2026-12-11 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006), the stream of every wearer in the report
  index on 2026-12-11 17:49 UTC: 93 reports, listed below
- Game build: 1.60.1.71346. The reports are other players', so the hotfix each player ran is not recorded
- Date: 2026-12-09 to 2026-12-11
- Pull request: #1536

The count is EV-0293 §Method.

8,971 procs on 100,045 rolling hits, 71 wearers, 93 runs: all hits 1.49 [1.46, 1.53], paladins in; 1.48 without them.
The rate is measured: the one-hand white rate agrees, 1.54 [1.39, 1.67] (1,070 procs on 11,588 lone units, 71 wearers),
and three classes wear it. Specials 1.13 [0.86, 1.97], 27 procs on 399 lone units. Direct: window [-10, 100] ms. Feral
druids' 12 runs are left out.

| Class   | Wearers | Procs |   Hits |
| ------- | ------: | ----: | -----: |
| Paladin |      44 | 5,621 | 62,416 |
| Shaman  |      25 | 3,152 | 35,190 |
| Warrior |       2 |   198 |  2,439 |

Reports: 12D3Ck6az48vwxgY; 3dmnQZcrV6Wqwxz8; 3hXa6K2WRYdPmA9t; 46QpfkDtcRqMxTFg; 4DmfxaACqpnMTR7d; 62fM9Vw3WCKnqhXd;
64Ay9XnWq3wT8hNY; 6bcj9HCXmfthRBJZ; 6pKT8HAwV24yBkf7; 78Ry9JFzGD64kHZh; 7GMV1AxtWndb39Yg; 7dFqWgtAHjnZy3cN;
9X3ywLCb8RGVMgmY; ACDZKLmVkQdfgG12; AKBJ9RcmN6XfG8Qa; CF2PdR34XqArZvTG; Cm7wW6KYtTyhVAcn; DLdRJMV6PTAwQpkv;
DkAj2CJbB8N7at4Q; Dt38dvrRCxb6y1gn; Fa3BMWpGLm9C81r6; FhgHZC9GyWKLA1P4; FtzYAnTmLxC1wyKv; G3ZKXYry8LPTQgBh;
JRCDz1KQ7bYkLwTd; JVXjWFNqRL2h7TGY; JhrygW12wjaP7KBX; Jqz9Hd13VfMwNWhK; JtjFxmH37gRvpwAM; KTPW6BxQm8JMVCqZ;
L29V4Q7A8DGYxjTJ; LcxkQTF9JaqmV6Xf; LnDYFfTRad97X6wQ; M6hHafmt3ZpGcJFV; MNkFfZPjbgtwyLa9; MaAqGNdFm7gVpz2Q;
NKkV27hRxGrgMAfn; NQtnapkPKRF2YWAx; Ndk2zyanY6GRvXbw; PYwCLMcq8TgJr1D6; PdHt7Z3G8TDx6gzw; PkYh4m3KbJdL8CZa;
Q8d32LGzfyR4kgHw; QX6LThJFNAGkapDx; Qkfn12gHv6apTmDZ; RFktDahJyPTjKM24; RQjdnX3VxvKpY1tw; RqxWQK4F7nYwVhXM;
Twr6pV8L2PDmQjWn; VFTCDmRXQW2GNtxP; Vr1TcHbXzRDMqYKn; VtB4TGg89f2QJNjA; W4LnmVqjDNBh9Cb8; X3hKt7br2wzPHx6c;
Y4PxBHFGw2mK1qDM; YVA4xBXhrc2JMpka; YcBvrpKWXDGkaJ18; Ymz7Jr4RZjGdxht9; Z19C2pcWHyTKYhMx; ZdKjkW2y41tb9VDq;
aK2Gq3gT6HFZCLAx; ahyzp9bjKVQHBNgq; anJw8pkZRrXFTz6L; at6GY9mVXj7RMZhH; bVXqgtnPY4TCyQWm; chV1N3trYHgbTqwD;
dGRbxqvT1t3VNBmH; dNxjJLTG2z4gBvD1; fQk91Tpav3bd8LJh; fw6zZq9Vhvm8T42g; gVP9n7Hf8YtvKkq3; gnh8cXA6pD7xNaCL;
hYRMZ9gmT2CBr84Q; haGq284VcRwHt3Yx; jNzgd8D6wmVYBhny; kMvcxpWy84gtQfjP; kY3wz61rqvHxTDAa; pfYXxVn8CqB6HQwc;
qCXvZjFaBVPR4M2T; rknY76QNLXMFHbJK; rmV821MjvBJ943Zh; rxZw7zd3WKjQpAYm; t67pL3JWKVjkZHXb; tFqyVKYcHApnzJbW;
w6hBa2ZRqxgP19HQ; wQ3BX2aVCJAHPFYq; wpkhyHrJPqdfYTa6; xRFjWZqyVHJ64aGD; yT9KHDzcFLngG6Qk; yXpTwCxaB6YRfDLn;
zDdfK8amLcHybvFJ; zda1rQDHht9bR74W; zkt36Kbx1amqjTgy.
