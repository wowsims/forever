# EV-0358: A unit in the middle of its own cast or channel dodges, parries and blocks nothing

- Claim: A creature or a player in the middle of its own hardcast or channel dodges, parries and blocks no melee hit,
  while misses and glancing blows stay, and wanding does not count as a channel
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006). Hits on creatures: 387 reports, 294 of dungeons
  and 93 of raids, among them LzJZgkCN3pnyfqj2, cbvqTtArkfHCRYW4, B4fQzyga78RZpWhn, XAy6nmYQDKhLdGzk, 6gayYwXJ8QC9q2zG,
  8MhqXBFVPwpWmxZn, B6mjWnwyHxMRDAZ9 and gnNr9JHfBP7cWVFR. Hits on players: up to 4,000 reports picked at random from those
  after 2026-12-01
- Game build: 1.60.1.70938 to 1.60.1.71619 by report start. The reports are other players', so the hotfix each player ran
  is not recorded
- Date: 2026-11-14 to 2027-01-01
- Pull request: #PRNUM

## Method

- Take every damage and miss event of the players and their pets on creatures, and every cast a creature starts and ends.
- Keep the abilities creatures dodge, white swings included.
- Count a hit as in a cast if it lands more than 20 ms after the cast's start and more than 20 ms before its end. Leave
  out a cast that never ends in the log.
- Count a hit as in a channel if it lands within the channel's stated duration, 20 s at most. Leave the same 20 ms off
  each end.
- A log does not show when a creature's channel breaks. So count a channel as whole only if the creature logs no swing and
  no other cast for its full duration.
- Take the expected count from the same attacker's rate on the same creature outside its casts and channels. Keep white
  swings and specials apart, and leave out a pair with fewer than 20 hits there.
- Leave out the two reports that log their events twice.

## Hits on a creature in a cast

Each cell reads observed / expected.

| Hits                               |    Hits |      Dodged |   Parried |   Blocked |          Missed |           Glanced |
| ---------------------------------- | ------: | ----------: | --------: | --------: | --------------: | ----------------: |
| White swings                       | 344,670 |  0 / 17,494 | 2 / 8,832 | 0 / 3,951 | 27,008 / 26,994 | 116,643 / 116,632 |
| Specials                           | 205,033 | 19 / 11,096 | 6 / 7,874 | 1 / 3,018 |   1,961 / 1,935 |             0 / 0 |
| By the player the cast is aimed at |  49,641 |   1 / 2,249 | 0 / 4,003 | 0 / 1,716 |   1,325 / 1,426 |     5,508 / 5,540 |
| On Onyxia                          |  20,470 |   0 / 1,214 |   0 / 603 |   0 / 209 |   1,090 / 1,081 |     5,448 / 5,381 |
| On Umbrinoth                       |   8,533 |     1 / 415 |   1 / 401 |   0 / 165 |       306 / 328 |     1,987 / 1,918 |

- The hits are on 463 kinds of creature. Bosses dodged 18 of an expected 23,850, other creatures 1 of 4,741.
- The 20 ms at each end hold 138 dodges, 100 parries and 94 blocks in 20,135 hits. A hit there can land before the cast
  starts or after it ends, in the same server tick.
- The full rate is back in the first 20 ms after a cast ends: 5.0% dodged of 5,235 hits.

## Hits on a creature in a channel

| Channels                          |   Hits |        Dodged |     Parried |   Blocked |        Missed |         Glanced |
| --------------------------------- | -----: | ------------: | ----------: | --------: | ------------: | --------------: |
| Whole, of bosses                  | 56,602 |     2 / 2,780 |   1 / 1,744 |   0 / 639 | 2,797 / 2,823 | 13,172 / 13,162 |
| Whole, of other creatures         |  4,760 |      12 / 183 |     1 / 131 |    4 / 78 |     271 / 231 |       522 / 528 |
| Umbrinoth's Rain of Chaos 1295719 | 13,932 |       0 / 675 |     0 / 649 |   0 / 269 |     491 / 507 |   3,094 / 3,022 |
| The creature did something else   | 86,649 | 1,410 / 4,157 | 945 / 1,944 | 362 / 705 | 4,738 / 4,689 | 19,615 / 19,736 |

- Other creatures: the 12 dodges come mostly from Mind Flay and Drain Life, which players interrupt. An interrupted channel
  reads as whole if the creature does nothing until its stated end.
- The last row holds channels that broke. It also holds auras such as Fixate, which carry the channel attribute while the
  creature goes on swinging.

## Creature swings at a player

From the stored event streams of single players. The windows come from the player's own casts. A channel ends with its
buff or debuff, less 500 ms.

| The player is                                                  | Swings |  Dodged | Parried | Blocked |    Missed |
| -------------------------------------------------------------- | -----: | ------: | ------: | ------: | --------: |
| in a hardcast (paladin, warrior, rogue, druid)                 |  4,657 | 0 / 436 | 0 / 357 | 1 / 894 | 572 / 436 |
| in a channel (warlock, priest, mage, hunter, druid)            |  2,662 | 0 / 184 |  0 / 53 |  0 / 79 | 246 / 188 |
| wanding, two Shoots at most 2.6 s apart and no cast in between |    246 |  13 / 9 |   0 / 0 |   0 / 0 |   19 / 16 |

- Diamond Flask 363881, a channel a tank can use: none of 228 swings is dodged, parried or blocked.
- Misses read above the expected count in the first two rows. Only casts that finish are counted, and a landed hit pushes a
  cast back, so the finished ones likely took fewer hits. That would raise the dodges too, and there are none.
