# EV-0272: Execute's cast attack is a hit of its own

- Claim: Execute's cast makes an attack of its own that always lands and deals no damage, beside its damage 20647. A
  landed Execute casts the every-hit damage of Iceblade Hacker (1298414), Warblade of Caer Darrow (1298499) and
  Dreadfrost Saber (1294940) twice, once off each, and an Execute whose damage is avoided still casts it once.
  Weaponmaster (Sword) rolls on both. The cast attack never opens Overpower and leaves Old Guard Retaliator's crit for
  the damage.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3000), warrior streams on disk. Iceblade Hacker: the first 60
  wearer streams of the item in the local index, in the fights whose gear lists it in the main hand, 14 reports with an
  Execute (§Reports). Warblade of Caer Darrow and Dreadfrost Saber: every warrior stream on disk with the item in the
  main hand, 23 and 10 reports with an Execute (§Reports). Weaponmaster: the warrior streams on disk with a sword in
  the main hand that log the extra attack 1257049, 201 warriors, too many to list. Old Guard Retaliator: every stream
  on disk with the item, 7 reports with an Execute after a killing blow (§Reports). Overpower: 1,500 warrior streams
  drawn at random from the reports after hotfix push 114313 that hold an Overpower, too many to list
- Game build: not recorded. The Iceblade Hacker reports start after hotfix push 114399, the Overpower reports after
  hotfix push 114313. The hotfix each player ran is not recorded
- Date: Iceblade Hacker 2026-11-27 to 2026-12-02; Warblade of Caer Darrow 2026-11-23 to 2026-12-02; Dreadfrost Saber
  2026-11-13 to 2026-12-02; Weaponmaster 2026-11-07 to 2026-12-02; Old Guard Retaliator 2026-11-22 to 2026-11-30;
  Overpower 2026-11-21 to 2026-12-04
- Pull request: #1437

In the game files the cast rows (20662 at rank 5) carry a dummy and a trigger and no damage effect. They carry Suppress
Weapon Procs since hotfix push 114313 (EV-0155). The damage 20647 carries Not a Proc and no Suppress Weapon Procs.

## Iceblade Hacker

A trigger is a damage event of the wearer: Execute's 20647, Heroic Strike's 11567 and Bloodthirst's 23894. Leave out a
killing blow (an event with overkill), since the Frost damage on a dead target never logs. Count the wearer's 1298414
damage events on the same target 300 to 560 ms after the trigger. The window fits the Frost damage's 0.4 s travel.
Take the same window 1 s later as the background. Landed is a hit, crit, block, blocked crit or glance.

The cast's attack lands and deals no damage, and EV-0195 has Iceblade Hacker's 1298414 answer such a special. A rolled
equip proc, which a special that deals no damage rarely rolls, rolls once per Execute (EV-0155).

Triggers by the number of Frost damage events in the window, then the background.

| Trigger                | n     | 0   | 1     | 2   | 3   | Background 0 / 1 / 2 / 3 |
| ---------------------- | ----- | --- | ----- | --- | --- | ------------------------ |
| Execute, landed        | 159   | 27  | 2     | 81  | 49  | 149 / 10 / 0 / 0         |
| Execute, avoided       | 10    | 1   | 7     | 1   | 1   | 10 / 0 / 0 / 0           |
| Heroic Strike, landed  | 3,217 | 188 | 2,523 | 469 | 37  | 2,946 / 256 / 14 / 1     |
| Heroic Strike, avoided | 238   | 220 | 17    | 1   | 0   | 212 / 23 / 3 / 0         |
| Bloodthirst, landed    | 1,824 | 15  | 1,424 | 381 | 4   | 1,600 / 220 / 4 / 0      |

130 of the 132 landed Executes that show any Frost damage show two or more. A landed Heroic Strike or Bloodthirst shows
one, with a white swing's in the window now and then. The landed Executes with none are not explained by these counts.

## Overpower

The cast attack logs no outcome of its own. Two counts say it always lands:

- Iceblade Hacker: if the cast could miss, be dodged or be parried, it would leave a landed Execute with one 1298414
  now and then. §Iceblade Hacker counts 2 of 132.
- Windfury Totem: an Execute whose damage is avoided rolls it at a landed special's chance. The count is 269 against
  259.7 for one roll (EV-0002 §Count of the 2026-11-21 to 2026-12-04 reports). A cast attack avoided as often as a
  special would read about 6% lower.

For the Overpower count, take each cast within 10 s of an Overpower of the warrior. The casts are Execute, Mortal
Strike, Heroic Strike, Slam, Bloodthirst, Sunder Armor and Hamstring. Count a cast only when none of its own logged hits
was dodged. No window may be open in the 5 s before it. Tally the Overpowers cast within 3 s after it. Leave out those
that a logged dodge of the warrior or a Bloodthrill gain (1289681, EV-0056) explains.

| Cast          | Casts | Overpowers no event explains |
| ------------- | ----: | ---------------------------: |
| Execute       | 8,573 |                            0 |
| Mortal Strike | 5,457 |                            0 |
| Heroic Strike | 3,579 |                            0 |
| Bloodthirst   | 5,515 |                            0 |
| Sunder Armor  | 2,726 |                            0 |
| Hamstring     | 1,787 |                            0 |
| Slam          |   102 |                            0 |

Overpower answers about one in five dodged white swings in the same streams. A cast attack dodged at a melee special's
rate, about 5%, and answered as often would leave about 90 after Execute.

## Warblade of Caer Darrow and Dreadfrost Saber

Count as §Iceblade Hacker counts. Give each weapon its own window, from the delays after a landed Execute:

- Warblade of Caer Darrow: count its 1298499 from 380 to 500 ms after the trigger. It travels like Iceblade Hacker's.
- Dreadfrost Saber: count its 1294940 from 0 to 50 ms after the trigger. It lands at once.

| Weapon, trigger                      | n     | 0   | 1     | 2   | 3   | Background 0 / 1 / 2 / 3 |
| ------------------------------------ | ----- | --- | ----- | --- | --- | ------------------------ |
| Warblade, Execute landed             | 1,438 | 310 | 37    | 781 | 310 | 1,427 / 9 / 2 / 0        |
| Warblade, Execute avoided            | 96    | 10  | 72    | 11  | 3   | 94 / 2 / 0 / 0           |
| Warblade, Mortal Strike landed       | 2,789 | 127 | 2,089 | 486 | 87  | 2,707 / 70 / 10 / 2      |
| Dreadfrost, Execute landed, rank 2-3 | 382   | 28  | 25    | 329 | -   | not counted              |
| Dreadfrost, Execute landed, rank 1   | 87    | 1   | 84    | 2   | -   | not counted              |
| Dreadfrost, Execute avoided          | 54    | 17  | 36    | 1   | 0   | 54 / 0 / 0 / 0           |

1,091 of the 1,128 landed Executes with any Warblade damage show two or more, where a landed Mortal Strike shows one.
The Dreadfrost rows by rank count two or more as one column. The rank 1 Executes are one player in one report
(6gxFmjR3WYnNAD7Z 8). That player shows one Dreadfrost damage a landed Execute. The sim casts the top rank only, and
nothing here explains that player.

## Weaponmaster

An extra attack 1257049 belongs to a hit when it logs 25 ms before to 25 ms after it. Count a hit only when both of
these hold:

- The warrior has no melee event in the 40 ms before it.
- The warrior has no more white swings in the 40 ms after it than extra attacks.

Take each warrior's Mortal Strike rate q from its own landed Mortal Strikes (20 or more). The rate predicts q a landed
Execute for one roll and 1 − (1 − q)^2 for two.

| Execute | Casts | Extra attacks | One roll | Two rolls |
| ------- | ----: | ------------: | -------: | --------: |
| Landed  | 9,076 |           758 |    417.2 |     810.8 |
| Avoided |   597 |            26 |     26.9 |      52.3 |

A landed Execute rolls twice, and an avoided one rolls once, off the cast attack.

## Old Guard Retaliator

The wearer's first hit on another target after its own killing blow crits 0.609 of the time (726 hits). All its other
hits crit 0.162 of the time (31,431). An Execute in that place crit 13 times of 14 landed (3 more were immune), so
the cast attack does not use the crit.

## Reports

Iceblade Hacker: 1Jwgx7A9cHWDZh6R 1; 1yW89mkYCdGHL3Rh 2; 2Gf4v9gxCVqTjDZA 7; 2wyBNkmTADHcJFf6 3; 31tYyXdPGrkhW6qH 2,
17; 3PnyVtNRJfK6bMLX 3; 4Jn91hqZWmzYKAF2 3; 4xtnpNT2qBLrgh6w 1; 6ZvyNJA7r2DVtGbz 1; 6nBq8rYNVcwJ9bHx 1;
7nZAbHw4TfyL1rD9 2; 7pfaRYrJAwz8tvB4 2; 8fhXAcD9gCQqMPzw 8, 17, 22; 9mCw4vx3BcQ8g2ha 1.

Warblade of Caer Darrow: 2f6bpNhBgvYdXPxc 2, 3, 4, 7; 31tYyXdPGrkhW6qH 2, 6, 17; 8GyLQdJBjMNnRkcW 1, 3;
9CHm1VLBahKdp3x4 1, 11; BatWzNx8pqAkXHrY 3; CMLxXY2AQdv9bgDp 3; CzH7pDPwJyBmZLXd 1; Dhym3TX6aAz89CKV 4;
DnzZBthkYQ9mxACa 6, 16; RNyfQqAPnxY93t28 7; RnmwWtTP798AhJyG 2, 4; XBf8x61awpGgyrct 1; XqgW7x3ym6cwY2C8 1, 8;
XwqryTkvDQdWL12B 3; YV1LPBfNaGmvACnk 1; ZJVj9MBqgktNpGYC 1; bCQ1zB6xqRacy9FW 2; cWVK9rT6BRbQm1Cd 4; hzRQBntbYvV9dqr2 3;
qJAghDxCvbW987Yd 14; z8yCGH2gpjabZ7f6 1; zHJA6CRw3LQPcrN1 1, 25, 33; zLY1xp2mNZCJPcWG 9.

Dreadfrost Saber: 6gxFmjR3WYnNAD7Z 1; 6pz3hyPRcGgHNmDQ 1; QJRvHKtmWqNG6hc7 7; a1xfMCjw9ZFVv7Ty 1; mFTa4Zwkcnf1GCVx 1;
mzFnf3hbjVK6kYBX 5; v2aNxQ7mGTdkJryV 1; vgrGc2Zt6BzQ849V 1, 4, 6; wgFq2xAnBPvRfCTk 1; ynVw7ZgMx4tjF3fQ 15.

Old Guard Retaliator: A6xvK1zmrWLcFPpX 2; TndRkm9YK7XpjP1B 3; VHtPYrMa8xCRcvdW 1; dx7W4bVK8aqRZrQB 1;
jqMzKCVw2pQDNYrh 1, 2; kL7chzHqxmZPtd14 1; kpMx7HTQGZKb62Xc 2, 5.
