# EV-0276: Pendulum of Doom's swing speed

- Claim: each main-hand white swing, landed or not, and each Windfury hit turns Pendulum of Doom's (1293881) state
  between 1293885, which halves the swing time, and 1293886, which makes it 1.5 times as long, while Heroic Strike and
  Cleave keep it; some events on the wearer (a seal going on or off, Rejuvenation or Regrowth going on or off,
  Victorious, Bloodrage, Enrage, a stance, a health line) set the speed back to the weapon's own with the state still
  shown, and the swing after one puts up either state at even odds; the equip spell's 10 s tick drops both states once
  the wearer has not swung for 10 s, and the first swing after that puts up either at even odds.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003), the whole-report streams of the 85
  wearer-report pairs with Pendulum of Doom in the main hand that the local corpus held on 2026-12-15: 30 paladins, 44
  shamans, 10 warriors and 1 hunter, 68 characters. A run uploaded more than once counts once. The wearer's hit points
  come from the damage-taken events of 16 of them, the ones that take the most melee hits.
- Game build: not recorded. The reports span several 1.60.1 builds and hotfixes; they are other players' public
  reports.
- Date: 2026-11-13 18:23 to 2026-12-15 04:14 UTC
- Pull request: #1469

## Method

The two states log on the wearer: an `applybuff` of one state with a `removebuff` of the other about 30 ms after a
white swing, a `refreshbuff` when the swing puts up the state already up, and a lone `removebuff` when both drop. Read
each white swing (`damage` or `miss` of ability 1) and the first state event the log lists within 150 ms of it:

- Flip: an `applybuff` of either state.
- Refresh: a `refreshbuff` of either state.
- None: neither.

A second state event in those 150 ms belongs to another attack of the same moment, a Windfury hit. Reading the swing
by any `applybuff` in the window counts a kept state that a Windfury hit then turns as a flip.

Keep every event of one millisecond. A white swing with two Windfury Weapon hits logs three state changes in one
millisecond, and the first and the third read alike; a filter that drops repeated lines counts two. Count a swing only
when a state is up before it. A swing that logs no state event is a swing with another weapon in hand: leave out every
swing from there to the next state event. The interval after a swing is the time to the next white swing under the
state up 200 ms after it. A swing pair is two successive white swings at most 9 s apart with a state up and no state
event between them.

The reset rule was read from the 57 wearer-reports up to 2026-12-02 and checked on the 28 later ones. The tables pool
all 85.

## Swing time

| Class   | Swings | Fast share | Mean after fast | Mean after slow |
| ------- | -----: | ---------: | --------------: | --------------: |
| Paladin | 12,347 |      0.489 |          2.38 s |          5.09 s |
| Shaman  | 14,302 |      0.512 |          2.16 s |          4.97 s |
| Warrior |  4,224 |      0.478 |          2.72 s |          5.06 s |

The table counts swings with a state up 200 ms after them and the next white swing within 9 s.

- 1293885: the 17 of 30 paladins with no haste read a median of 2.01 to 2.04 s after it on the 4.0 s weapon, half the
  swing time.
- 1293886: the same 17 paladins' most common interval after it is 5.95 to 6.0 s, 1.5 times the swing time. Their
  medians run from 5.19 to 5.97 s, since a reset shortens the swing (§Reset).
- Fast share: about half the swings run under each state, so a swing pair takes about the weapon's own two swings.
- Auto Shot: the hunter's median interval is 2.94 s under the fast state (27 intervals) and 2.92 s under the slow one
  (59).

## Flip or refresh

With a state up, 28,621 swings flip it, 5,285 refresh it and 92 log neither.

| Between the two swings of a pair, the wearer's stream shows | Swing pairs | Refresh |
| ----------------------------------------------------------- | ----------: | ------: |
| A reset aura going on or off (§Reset)                       |       4,981 |   50.4% |
| No reset aura, but a hit or a heal taken                    |       9,602 |   17.2% |
| Neither                                                     |      14,329 |    2.1% |

- Neither: paladins refresh 1.4% of 5,254 pairs, shamans 0.6% of 7,495 and warriors 11.9% of 1,577.
- Reset aura: paladins refresh 50.6% of 3,592 pairs, warriors 48.5% of 1,032 and shamans 54.3% of 357. Swings with
  one state event refresh 2,291 of 4,534 times and swings with a Windfury hit's event behind theirs 220 of 447 times.
- Later reports: the 28 wearer-reports after 2026-12-02 read 53.1% of 1,176 pairs with a reset aura and 0.9% of 4,267
  with neither.
- Outcome: in the pairs with neither, a hit flips 9,505 of 9,713 swings, a crit 2,012 of 2,072, a glance 1,286 of
  1,303, a block 149 of 152, a miss 216 of 224, a dodge 510 of 519 and a parry 243 of 244.
- 10 s tick: a pair with the equip spell's tick inside it refreshes 1,504 of 8,532 times and a pair with none 2,126 of
  14,705 times, on the wearers whose tick time the drops give (§Drop). The tick does not cause the refresh.

## Reset

Something sets the swing speed back to the weapon's own while the log keeps showing the state, and the next swing puts
up either state. Read it from the unhasted paladins: with the event `e` seconds into the swing, a speed of 4.0 s from
there gives an interval of `4 - e` after the fast state and `4 + e/3` after the slow one.

- Timing: where the first seal of a pair goes on inside it, 1,241 of 1,795 intervals fit that time within 150 ms, 63
  fit the state's own swing time and 491 fit neither.
- Own time: a pair whose interval is the state's own swing time within 150 ms refreshes 58 of 3,484 times. Any other
  interval refreshes 1,293 of 3,501 times.
- Pick: the swing after a reset aura puts up the slow state 2,489 times and the fast one 2,492 times.
- After the pick: the state's own swing time holds again. A pair that starts with a refresh, with no reset aura and
  nothing taken in it, runs at the state's own time in 382 of 478 cases and at the weapon's own in 1; a pair that
  starts with a flip does in 1,690 of 2,118.
- Seals: a pair resets whichever way the seal changes. One seal replacing another refreshes 51% of 1,410 pairs, the
  same seal cast again 56% of 178, a seal going on with none up 47% of 89 and a seal fading alone 47% of 59. A
  Judgement that leaves the seal up does not reset: 8% of 1,447 pairs refresh.

Sort the auras by the pairs that hold events of one spell only on the wearer (go on, go off, refresh or stack):

| Aura on the wearer                 | Swing pairs | Refresh |
| ---------------------------------- | ----------: | ------: |
| A seal (Command, Righteousness, …) |         259 |   49.4% |
| Rejuvenation                       |         213 |   47.9% |
| Regrowth                           |          31 |   45.2% |
| Victorious (402975)                |         151 |   47.0% |
| Bloodrage (29131)                  |         118 |   49.2% |
| Enrage (12880)                     |          32 |   50.0% |
| Improved Stormstrike (1238931)     |       1,049 |    4.6% |
| Consecration                       |       1,025 |    7.3% |
| Vengeance (20050)                  |         339 |    7.7% |
| Hammer of Justice                  |         266 |    2.6% |
| Renew                              |         207 |    8.7% |
| Prayer of Mending                  |         194 |    8.2% |
| Water Shield                       |         183 |   12.6% |
| Wild Growth                        |         160 |    8.8% |
| Lightning Shield                   |         147 |   10.9% |
| Battle Shout                       |         128 |    7.0% |
| Flurry                             |          74 |    6.8% |

- Ticks: a pair with a Rejuvenation or Regrowth tick on the wearer and no aura event, no damage and no other heal in
  it refreshes 32 of 356 times. A pair with no heal and no damage refreshes 230 of 12,730 times.

- Health lines: take the 16 wearers with hit points and the pairs with no reset aura whose hits span at most 6 points
  of health. Pairs whose hits cross a line between 74% and 80% refresh 41% to 50% of the time (92 to 126 pairs a line),
  pairs that cross 50% refresh 6 of 13 times, and pairs that cross a line from 56% to 69% or from 85% up refresh 4% to
  13% of the time. Pairs with hits that cross no multiple of 5% refresh 27 of 498 times. Lines below 48% and health
  that rises across a line are not measured.
- Stances: a warrior pair with a Berserker Stance cast in it, no reset aura and nothing taken refreshes 49 of 101
  times, and one with a Battle Stance cast 29 of 73 times. No interval was fitted for them.
- Warriors: 5.2% of the 388 warrior pairs with no cast, no reset aura and nothing taken still refresh. The cause is not
  found.
- What the reset auras share: each one changes a state of the unit that other spells test for (a seal for Judgement,
  Rejuvenation and Regrowth for Swiftmend, Victorious for Victory Rush, an enrage, a health bracket). This is a reading
  of the list, not a measurement.

## Other attacks

Group the wearer's main-hand hits that fall within 150 ms before and 400 ms after a Windfury hit and count the state
events of the group.

- Heroic Strike: 4 of 123 casts away from a white swing are followed by a state event within 150 ms.
- Cleave: 51 of 386.
- Windfury Totem, after a white swing: 1,443 of 1,457 groups log two state events.
- Windfury Totem, with no white swing: 445 of 450 groups log one.
- Windfury Weapon, two hits with no white swing: 542 of 556 groups log two.
- Windfury Weapon, two hits after a white swing: 1,769 of 1,782 groups log three.

## Drop

- Tick: 2,069 of 2,216 successive drops of one wearer lie a multiple of 10 s apart within 0.3 s, the period of the
  equip spell's dummy effect.
- Not while swinging: of 2,060 drops on such a tick, 3 have a white swing in the 10 s before them. 13,229 ticks with a
  state up and a swing in the 10 s before them keep the state.
- Which tick: 2,116 of 2,288 drops fall between 10 s and 20 s plus one swing time after the last white swing (632 of
  702 from the fast state, 1,484 of 1,586 from the slow one). Counted from the last white swing, the state goes at the
  first tick with 10 quiet seconds before it in 1,127 idle stretches, at the second in 592 and later in 350. A stream
  does not show when the wearer stops attacking, so which quiet tick takes the state is not settled.

## Start

- After a drop, the next state is slow 1,159 times and fast 1,118 times.
- It matches the state before the drop 1,120 times and differs 1,157 times.
