# EV-0313: Rain of Fire's waves under cast speed

- Claim: Cast speed shortens the 2 s period of Rain of Fire's waves. The channel keeps its 8 s and holds every wave that
  lands inside them: 4 waves below 25% cast speed, 5 from 25%, 6 from 50%.
- Sources: Warcraft Logs (forever.warcraftlogs.com), 70 reports from zones 3000 to 3006, listed under Reports
- Game build: 1.60.1.70862 to 1.60.1.70938 for the reports from 2026-11-09 to 2026-11-14, 1.60.1.71346 for those from
  2026-12-10 to 2026-12-14 18:41 UTC and 1.60.1.71427 after. The reports are other players', so the hotfix each player
  ran is not recorded
- Date: 2026-11-09 to 2026-12-17
- Pull request: not recorded

## Method

1. Take every Rain of Fire cast (5740, 6219, 11677, 11678) and every wave hit (1282380, 1282383, 1282384, 1282385) of
   the warlocks in the reports. Leave out a second upload of one log: a channel of the same character at the same second.
2. Give each cast the waves of its caster from the cast to its next Rain of Fire cast, at most 12 s on. Join hits less
   than 300 ms apart into one wave.
3. Read the channel's cast speed as 2 s over the median time between its waves, the first wave timed from the cast.
4. Call a channel uninterrupted when the caster's next Rain of Fire comes 9 s or more after the cast. Other casts and
   movement can still end such a channel early, so a count under the rule's is no counter-example.
5. Name the cast-speed auras up at the cast: Warchief's Blessing (16609) and Might of Stormwind (460939), 15% each;
   Berserking (20554), 10%; Power Overwhelming (1293537), the Well of Sorrow debuff in Barrow Deeps, 3% a stack, its
   stacks adding.

## Counts

2,245 channels of 85 warlocks; 1,987 of them with 2 waves or more.

| Cast speed read | Source                     | Channels | Waves of the uninterrupted channels | Median time between waves | Median 4th wave |
| --------------- | -------------------------- | -------- | ----------------------------------- | ------------------------- | --------------- |
| 0.95 to 1.05    | none                       | 1,681    | 2: 212, 3: 420, 4: 660, 5: 1        | 1.974 s                   | 7.897 s         |
| 1.13 to 1.20    | the world buffs            | 276      | 2: 23, 3: 40, 4: 140                | 1.725 s                   | 6.927 s         |
| 1.07 to 1.13    | Berserking on 1, 5 unnamed | 6        | 3: 2, 4: 2                          | 1.82 s                    | 7.141 s         |
| 1.25 to 1.40    | Power Overwhelming         | 9        | 2: 3, 4: 2, 5: 1                    | 1.55 s                    | 6.214 s         |
| 1.50 to 1.80    | Power Overwhelming         | 4        | none                                | 1.23 s                    | 4.936 s         |

The channel of 5 waves at 1.0 cast speed has its first wave 17 ms after the cast: the last wave of the channel before.

## Findings

- No haste: the waves come every 2 s, 4 to a channel, the last at 8 s.
- 15% cast speed: the waves come every 1.739 s and stop at 4, the 4th at 6.96 s. None of 2,245 channels has a wave
  after 8.15 s, so a 5th at 8.70 s never lands: the channel does not round its waves up past its 8 s.
- Berserking, 10%: a Troll warlock's channel reads [1.821, 3.614, 5.438, 7.240] s (`8NMWGB1n6zdLtPrY` fight 5). No
  public report holds a Troll warlock's Rain of Fire with Berserking and a world buff up together.
- Power Overwhelming at 10 to 13 stacks, about 1.33: 5 waves at [1.537, 3.053, 4.550, 5.999, 7.467] s
  (`dK74DA61Vbvwn8jC` fight 9). The warlock's next cast, Immolate, starts at 7.53 s.
- Power Overwhelming at 19 to 22 stacks, about 1.63: 6 waves at [1.255, 2.480, 3.709, 4.936, 6.133, 7.335] s
  (`bKWp2cd9zkqn84jY` fight 58).
- Two channels at 1.26 and 1.29 stop at 4 waves (`dK74DA61Vbvwn8jC` fights 5 and 6). In fight 5 the warlock starts
  Immolate at 7.69 s, before a 5th at about 7.74 s. In fight 6 the 5th would land at about 7.93 s, and the report shows
  no cast that ends the channel.
- The waves of a channel under rising Power Overwhelming stacks come closer as the stacks rise (fight 9: 1.516, 1.497,
  1.449 and 1.468 s apart). The 25 ms spread of a wave's timestamp leaves open whether a channel takes haste gained
  after its cast.

## Reports

1A6dkC8FLqvxrfQz, 1KF2jNqTzc6VJ9fp, 1QLd8NAZqKhDGRzy, 1aBhkzdDMZKGtb37, 1b7PdYR4HhDXBGT6, 1kKGT9BfgJjbFdNH,
27jZGhfHgp1LR8MB, 2HMyR6kfbWKzBhtv, 2RjKz1kgTdqFbwVL, 2bdPF6mYxvJgZXK7, 2tn1TwJ6FH3xfjGg, 2zjykrAbfwG1LZBM,
34QpBng2Hw1t97NP, 3B4wmh7JGkQq2Ndj, 3Bkr81QGWCgaqNjv, 3T8GrWJRdBkvy4gz, 3bqWjVMPpDfdCgYz, 3nRGVg1yXpbr9FNZ,
3yjCr7kWwFnVRXTd, 3ytgzKdVNcxfLvAC, 49qnrcjm3ZGAPYgW, 4mLFa9fzDHMXQRCZ, 6B8DyLqvZR1VFX2W, 6WgpmHQrv9kn1ZXJ,
6cB7yxbjPAYaRn9W, 6f2mtzphbVCgKYJ3, 7pALnmqJNKbk4cZ8, 7tLY1pVK9wRWPABX, 813rPaLtcdpHy67q, 8LaNq1JXfZzy3Dj9,
8NMWGB1n6zdLtPrY, 8YLV79MjFGtR2QWc, 8agKpWq9rwYLdVCv, 8f1N9WC6ky3jZcaK, 8gXL7ZMhQPmynT9w, 9YgjFwnydrJN4b1Z,
9zBrCg3GdAQ14va2, 9zYTDgb68c24vJNm, 9zxHaWbYT3gqDQvF, A4pvWFY3LTXrNGBZ, ACJ4XDNLKgkZdtjc, AH19FhrR27gZdzmV,
AHaVwhrgcm9NM2TZ, AQdfnNFX82TtVagp, AZc2TaQNgb8VGX4C, Avwb6ZLJHQKyfhM9, B3PRyHbgTn4Q8LVG, CJvBrVXtGqQHRK67,
D1wjt6WVPxqzZN8h, JALB8dQVxaGTvyjc, KnkLB4YAq973gvpW, LQ3yDkXxpaH1NWTt, RZW8BGqhcwzHXC6t, T1CpKBj3k6z4FQxd,
XF8cyKLBfwk421zY, XfQdLGbrA4qK8Va1, Y2cXzjAJgW3VvQbL, Ykh1AzNyj3KMCX4g, ZpjxfAtQFdRTDH1m, ZyPNcMfYJdwF8qXT,
bJaLjPdn2hkY4Vm1, bKWp2cd9zkqn84jY, dK74DA61Vbvwn8jC, dtcPyjqxQp2nAVmf, hrq3RpLjfV1tcZ8B, jkmaGY3rVynBcFhC,
k9NgCaYR8KnTp2jM, mPABwYxjRMpNt8Zf, wJMv94ZHag2TVqBK, wXR1FndCA4M9QYBV
