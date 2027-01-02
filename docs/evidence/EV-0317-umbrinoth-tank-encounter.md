# EV-0317: Umbrinoth's tank damage and boss casts

- Claim: Umbrinoth's melee has no damage spread at a given attack power. His casts and add waves deal the tank damage measured below.
- Sources: [Barrow Deeps speed rankings](https://forever.warcraftlogs.com/zone/rankings/3003/?boss=3488&metric=speed),
  [damage rankings](https://forever.warcraftlogs.com/zone/rankings/3003/?boss=3488), the public reports below,
  and the game files for the named spells.
- Game build: 1.60.1.71427 by report date and region. Blizzard excluded Umbrinoth from the December 16 raid adjustments.
  These are other players' reports, and the boss's melee and spell timing are server-side.
- Date: 2026-12-15 to 2026-12-17, Pacific time.
- Pull request: #1703

## Melee

Open each fight's enemy Damage Done events, select Umbrinoth and then Melee, and retain all 3,182 attempts for timing.
Read `unmitigatedAmount` on the 2,007 landed swings, including blocks, crits and crushing blows (EV-0275).
Join each timestamp to the applied, refreshed and removed debuff events on Umbrinoth.
Group regular damage rolls by the active attack power reduction and count Berserk separately.

| Attack power reduction | Landed swings |   Min |   Max |
| ---------------------- | ------------: | ----: | ----: |
| None                   |           660 | 5,954 | 5,954 |
| Demoralizing Shout     |         1,087 | 4,874 | 4,874 |
| Demoralizing Roar      |           151 | 4,875 | 4,875 |
| Vindication            |           105 | 5,595 | 5,595 |

- Swing gaps: the common gaps are 2.00 s and 2.40 s under Thunder Clap. Short gaps cluster at 1.20 s and 1.44 s,
  consistent with parry haste. Crushing blows appear in the event outcomes.
- Base damage: use 321.4 attack power before tuning (EV-0287). A loss of about 204 attack power takes 1,079 to 1,080
  damage off the swing. A loss of about 68 takes 359 off. Both fit the 1.10 melee mod of ExpectedStatMod 538.
- Preset conversion: divide 5,954 by `1.10 × (1 + 321.4 × 0.00143)` for the minimum before tuning.
  The resulting tuned minimum is 4,079.35. The shared debuff implementation rounds the AP reduction at the caster's level.
  The simulator's Shout and Roar readings come within eight damage of their log groups.

## Boss casts

Take the successful cast timestamps for both IDs of Infernal Slash, Rain of Chaos and Marks of the Legion.
Use the hardcast's timestamp and count one Slash for each 1295903. The 1295687 event lands at the same cast end. The table gives the 13 initial cast timelines.

| Ability             | First cast end, min to max | Gaps, p10 / median / p90 | Gaps |
| ------------------- | -------------------------: | -----------------------: | ---: |
| Infernal Slash      |              11.57–12.62 s |  18.16 / 20.65 / 25.56 s |  268 |
| Rain of Chaos       |              30.50–32.27 s |  31.50 / 31.58 / 31.66 s |  165 |
| Marks of the Legion |              15.48–16.16 s |  40.05 / 40.16 / 46.18 s |  128 |

- Infernal Slash: the cast takes 1.5 s. The repeat timer uses 17 s from cast start, then a roll every 1.21 s.
  The first ready tick has a low chance. Later rolls get more likely to match the observed gaps.
- Rain of Chaos: the cast takes 0.5 s. Its damage comes from 1295722 and ticks 12 times at 0.5 s intervals.
  The first tick lands at cast end. Across 222 rain sequences, the next boss swing came at least 5.867 s after the first
  tick. The next Infernal Slash hit came at least 7.791 s after that tick. The preset uses a six-second channel after
  the hardcast. In the Timeline, the first channel spans 30.50 to 36.50 s with twelve ticks. The boss swings at
  29.12 s before the channel and resumes at 36.50 s.
- Marks of the Legion: the repeat timer is 40 s, subject to casts in progress. One player gets each mark.
- Nether Tear: the first three versions take 3 s each. The first portal spawns Fel Imps, the second spawns an
  Enraged Felguard, and the third spawns Felhunters. At 20%, three portals open together with Might of the Legion.
  Each of the final portals spawns its own add type.
- Cave In: 13 measured cast starts fall 17.02 to 38.80 s after Might of the Legion. The cast takes 4 s and stuns for 2 s.
- Berserk: wipe 55 recorded the cast at 8:30.795. The four landed swings after it each read 35,726 before armor.
  The 111 landed swings before it each read 5,954. The post-cast swings fit six times normal Physical damage.
  The game files specify 150% additional attack speed.
- Fiery Remains: the kill reports show a cast when the boss dies. The time-based sim records it at combat end.

## Tank damage

Open Damage Taken → Events for each of the 15 kills below. Select the player who takes the most damage from Umbrinoth's
melee. Keep hostile damage events with positive `amount + absorbed`. This includes damage taken by shields and excludes
avoids and full blocks. Group boss and add melee by source, and group the other damage by spell ID.

Use the same 15 durations, from 470.6 to 514.8 s, across 600 sim runs. Use a P1 Protection Warrior with the balanced
talents, Shield Block, 10,155 armor, 209 Fire resistance and 163 Shadow resistance. Apply Demoralizing Shout in ten
of every 15 runs and Thunder Clap in six. Compare the per-pull event count, the damage per event and each source's
share of pooled damage. The log sample has six Warriors, seven Paladins and two Druids. This table describes the mixed
sample. The Warrior audit below compares the same tank class.

The 15 kill durations range from 470.585 to 514.808 s and average 494.414 s. The Guardian build uses the rounded midpoint
and half-range, 493 ± 22 s, for its uniform duration roll.

| Damage source             | Log events/pull | Sim events/pull | Log avg damage | Sim avg damage | Log share | Sim share |
| ------------------------- | --------------: | --------------: | -------------: | -------------: | --------: | --------: |
| Boss melee                |           108.3 |           112.3 |          1,800 |          1,748 |     52.2% |     51.4% |
| Infernal Slash (1295687)  |            23.2 |            23.3 |          2,522 |          2,751 |     15.7% |     16.8% |
| Rain of Chaos (1295722)   |           184.7 |           180.0 |            292 |            298 |     14.4% |     14.1% |
| Mark of Chaos (1295809)   |            69.5 |            69.8 |            214 |            221 |      4.0% |      4.0% |
| Mark of Doom (1296053)    |             6.2 |             6.0 |          1,692 |          1,662 |      2.8% |      2.6% |
| Fel Blast (1296422)       |           174.2 |           172.0 |            149 |            172 |      7.0% |      7.8% |
| Fel Imp melee             |            31.7 |            32.5 |             76 |             67 |      0.6% |      0.6% |
| Felhunter melee           |           101.7 |            94.0 |             44 |             39 |      1.2% |      1.0% |
| Enraged Felguard melee    |             0.7 |             0.7 |          3,030 |          3,406 |      0.6% |      0.6% |
| Phase Explosion (1296425) |             2.6 |             2.6 |          2,046 |          1,959 |      1.4% |      1.3% |

- Total damage averaged 373,601 per logged pull and 382,415 per sim pull. Boss melee attempts averaged 170.3 in logs
  and 167.5 in the sim.
- Across 120 runs with the same tank setup and seeds, the Rain channel reduced boss swing attempts from 199.3 to
  168.3 per pull. Full periodic resistance reduced the average Rain hit from 406 to 298 at 209 Fire resistance.
- Resistance: the sim numbers above and in the Warrior audit were run with an average resist of R / (R + 523). On the
  line of EV-0352 the fixture's 209 Fire resistance takes 50% off Rain of Chaos and that curve 29%. The six Warriors'
  logged 303 a hit fits about 115 Fire resistance in Defensive Stance. Run the fixture again at the tanks' own
  resistance before reading the spell rows.
- Rain of Chaos and the Mark of Chaos ground flames read 464 and 344 before mitigation. Rain partial resists
  reached 60%. The tank receives ground ticks and dispel splash at the observed rates. Mark of Doom's splash reads
  2,304 to 2,532 before mitigation.
- Fel Blast reads 270 to 273 before mitigation and clusters in the first imp wave and the final phase. Phase
  Explosion reads 2,941 to 3,225 and lands mainly during the first imp wave. Fel Imps cast both abilities.
- The Drive report lists 24 Fel Imps (265793), eight Felhunters (266079) and two Enraged Felguards (266100).
  The first wave's imp events cluster in two groups about six seconds apart. The sim reserves 12 imp targets, four
  Felhunters and one Felguard for reuse. Four reserve Felhunter slots cover overlap between the first and final waves.
  [Drive enemy roster](https://forever.warcraftlogs.com/reports/m13p7N9DXTGzfkbj?fight=125&type=damage-taken&view=events)
- Group the add melee by source ID and instance. The 15 tank logs contain 476 imp hits, 1,525 felhunter hits and
  11 felguard hits. In a single creature's events, two seconds is the common swing gap. Gaps near 1.2 s support
  parry haste. The preset assumes level 60 and fits each creature's damage range to its logs.
- Add despawns follow timed windows fitted to the first and last observed events. The final imps stay active to the
  end of the pull. Brief melee windows for imps and felguards match the tank's exposure. Timed despawns give no
  player kill credit. If a short pull puts two lives of the same slot in conflict, the second starts after the first despawns.
- Fire Shield, Strike and Hellfire together account for 0.10% of pooled tank damage. The preset omits those
  effects. The sample has no tank damage from Cave In or Fiery Remains.

## Raid strategy and portal exposure

Infernal Slash strategy comes from the recovered split sizes on the main tank. Ten pulls mostly used a raid soak.
Three used 10 to 12 solo soaks mixed with raid soaks, one used six, and one used pairs for 21 of 23 hits.
The log counts for fresh hits and exposed hits drive the soak rolls within a strategy.
The pair preset uses two soakers. A fixed value in the encounter's soaker count overrides any strategy. In the sample,
a solo soak with stacks left from another solo occurred twice, both with one active stack.

The selected tank's Fel Blast exposure varies across the first and final waves. Group pulls by total hits into
low (under 110), typical (110–219) and high (220 or more). Use separate chances at the same 2.7 s cast opportunity
for each wave. The table below describes the original 15-kill sample. One of the four low-exposure pulls had no imp
melee or Fel Blast on the boss tank. It is possible to draw a low exposure without direct imp attacks.
Phase Explosion is a separate effect.

| Imp and Felguard exposure | Pulls | First-wave Fel Blasts | Final-wave Fel Blasts | Imp melee hits |
| ------------------------- | ----: | --------------------: | --------------------: | -------------: |
| Low                       |     4 |                  34.3 |                   6.5 |           13.0 |
| Typical                   |     5 |                  81.2 |                  92.6 |           28.8 |
| High                      |     6 |                  95.5 |                 171.0 |           46.7 |

The original event sample spans 0 to 323 Fel Blasts.

Three pulls recorded no Felhunter swings on the boss tank. Seven showed contact with Felhunters and cleared the first
wave before the final one. Five still had first-wave Felhunters attacking during the final wave. In fight 36 the final
four start hitting around 6:43 while first-wave Felhunters continue until 7:58 and 8:05. This is why their active
slots cannot always be reused at 20%. A Felhunter assigned to a separate tank can attack that tank with any handling
pattern.
[Overlapping Felhunters](https://forever.warcraftlogs.com/reports/aw8Q7FmVTPBcWfN4?fight=36&type=damage-taken&view=events&source=546&ability=1)

## Warrior tank audit

Count each hit at `amount + absorbed + overkill` across the six Warrior kills. Repeat each duration 100 times with the
Warrior fixture above. For each fight, sample full-pull Shout coverage from the fraction of regular swings that read
4,874 and sample Thunder Clap coverage from the share of 2.4 s gaps among gaps near 2.0 or 2.4 s. The fixture uses
estimated mitigation and cooldown coverage. Set the three encounter controls from the logs for each set of 100 runs.

| Fight | Slash strategy   | Imp and Felguard | Felhunters                    |
| ----: | ---------------- | ---------------- | ----------------------------- |
|    58 | Frequent solos   | Low              | Off-tanked                    |
|    64 | Occasional solos | Typical          | Cleared before final wave     |
|    36 | Raid soaks       | Low              | First and final waves overlap |
|    77 | Raid soaks       | High             | First and final waves overlap |
|    59 | Raid soaks       | Low              | Off-tanked                    |
|   180 | Two-player soaks | Typical          | Off-tanked                    |

| Damage source          | Log events/pull | Sim events/pull | Log avg damage | Sim avg damage |
| ---------------------- | --------------: | --------------: | -------------: | -------------: |
| Boss melee             |           106.7 |           107.1 |          1,794 |          1,636 |
| Infernal Slash         |            23.3 |            23.6 |          2,944 |          3,131 |
| Rain of Chaos          |           186.3 |           181.4 |            303 |            298 |
| Mark of Chaos          |            72.8 |            70.3 |            217 |            221 |
| Mark of Doom           |             7.2 |             6.1 |          1,650 |          1,662 |
| Fel Blast              |           116.3 |           119.6 |            173 |            172 |
| Fel Imp melee          |            24.3 |            24.0 |             74 |             65 |
| Felhunter melee        |            69.0 |            71.5 |             46 |             39 |
| Enraged Felguard melee |             0.0 |             0.3 |              — |          3,457 |
| Phase Explosion        |             2.3 |             2.7 |          2,204 |          1,953 |

- The original comparison used a Warrior Slash average of 2,549 with stack scaling disabled and compared it with the
  mixed-class log average of 2,522. The Warrior-only log average was 2,939 before including overkill. In that comparison
  the shortfall in Slash damage was offset by excess Fel Blast damage.
- Before matching strategy, the sim averaged 2,682 per Slash and 180.0 Fel Blasts per pull. The revised settings give
  3,131 per Slash and 119.6 Fel Blasts. At the fixture's 0.90 Defensive Stance multiplier, the logged soak sizes and
  stacks would have averaged 3,083 per hit before Shield Wall. At base damage before any tank mitigation, the
  mixed sample averaged 2,937 per Slash and the default sim averaged 3,056.
- Total damage averaged 360,290 per pull in the matched sim and 374,647 in the six logs. The largest remaining deficit
  is mitigated boss melee. The regular swing base is checked separately against each logged attack power reduction.
- In a 495 s Protection Warrior sim with two-player soaks and overlapping Felhunter waves, Slash first landed at
  12.10 s and landed 23 times. The hit at 2:02.020 used 6,280 base damage with one active stack, up from 5,024.
  The combat log shows four Felhunters spawning at 5:10.950 to 5:15.450, four more at 6:50.210 to 6:54.710 and a
  swing from a first-wave Felhunter at 6:55.470 with the second group already active.

## Infernal Slash stacks

- Divide 10,048 by a hit's `unmitigatedAmount` and round to the nearest integer to recover the soak size.
  Counts for one through 11 shares were 49, 28, 2, 5, 15, 19, 29, 41, 49, 107 and 4. None of the 348 tank hits partially resisted.
- Of 216 fresh hits, 43 were solo. Of 21 stacked hits after a solo, two were solo again. Of 111 stacked hits
  after a shared soak, four were solo. These are the pooled counts before grouping the strategies above.

    | Tank state                | Players sharing the hit, counts for one through 11 |
    | ------------------------- | -------------------------------------------------- |
    | Fresh                     | 43, 22, 1, 2, 10, 12, 18, 26, 27, 55, 0            |
    | Stacked after solo        | 2, 2, 0, 0, 0, 0, 2, 1, 5, 9, 0                    |
    | Stacked after shared soak | 4, 4, 1, 3, 5, 7, 9, 14, 17, 43, 4                 |

- With stack scaling and independent soak rolls, 3.84% of sim Slash hits reached 10,000 damage. The revised soak
  and cadence rolls bring that to 0.71% in the default fixture. Five of 348 logged tank hits reached that level
  (1.44%). The 99th percentile is 10,048 in logs and 9,608 in the sim. The samples peak at 12,467 and 13,565.
- The tank carried stacks on 37.9% of logged hits. The earlier cadence put stacks on 50.0% of sim hits.
  The revised cadence puts stacks on 35.6% of sim hits. The median gap is 20.65 s in logs and 20.63 s in the sim.
  The 90th-percentile gap is 26.34 s in logs and 25.15 s in the sim.
- For each tank, count the active stacks before each hit. Start at zero after a gap of at least 20 seconds.
  Add one stack after each hit. Use `amount + absorbed + overkill` to measure the hit for the stack check.
- The base share carries the current soak size. Multiply it by `1 + 0.50 × active stacks / previous soak size`.
  Use the previous Slash that hit that player. The hit then applies another stack and refreshes the aura for 20 seconds.
- All 132 stacked hits fit this multiplier. After dividing out the stack bonus, damage over the base share
  is within 0.0014 of the observed mitigation factors. These are 1.0 for Druid, 0.90 or 0.36 for Warrior, and
  0.88 or 0.8272 for Paladin.
- At 0:58.251 in fight 58, the Warrior has one stack from a solo soak. The current ten-player soak logs a base
  share of 1,004 and 1,356 damage before absorbs. This fits a 1.50 stack multiplier and 0.90 mitigation.
  [Warrior tank events](https://forever.warcraftlogs.com/reports/QW9xA8vPFfcqtYjn?fight=58&type=damage-taken&view=events)
- At 4:12.634 in the Drive kill, the Paladin has two stacks and the previous soak size was five. The current
  six-player soak has a base share of 1,674 and 1,662 damage before absorbs. This fits a 1.20 stack multiplier
  and 0.8272 mitigation. [Drive tank events](https://forever.warcraftlogs.com/reports/m13p7N9DXTGzfkbj?fight=125&type=damage-taken&view=events)

### Raid-soak default

- A follow-up audit of 87 ten-player ranked kills on December 16 to 21 reported fewer solo soaks. Tank Slash damage
  averaged 1,877 before mitigation across the mixed strategies. The standard error was 100.
  [Ranked kill audit](https://github.com/wowsims/forever/issues/76#issuecomment-7937265045)
- A published analysis of six kills on December 17 to 19 reports that the average soak size by kill ranged from six
  to ten players. It reports zero resisted damage across nearly 600 Slash hits.
  [Six-kill analysis](https://talentsforever.com/raids/barrow-deeps/umbrinoth)
- The default fixes the soak at six players: the tank, three healers and two caster DPS. Set the fixed count to zero
  to use a strategy. Raid soaks limits the original counts to six through ten players, including the tank.
  This retains 120 fresh hits and 75 hits stacked after a shared soak in the original sample.
- Run the default Guardian at 493 ± 22 s with Fire Resistance Aura and the phase and priority healing model. Use 12,288 pulls
  in batches of 512 from seed 180019. The logged mixture gives 17.33% deaths and 2,071 average Slash damage.
  The six-to-ten strategy gives 2.16% and 1,183. The fixed six-player soak gives 3.10% and 1,719.

## Tank healing

Use the same 15 kill reports and primary tanks as the damage comparison. In Healing → Events, select the tank as
the recipient. Exclude events from that tank, including self-heals and self-applied absorbs. Sum effective healing,
overhealing, and damage absorbed by externally applied shields. Count each absorb once when it absorbs damage and
skip shield fades. Divide the total by the sum of the fight durations. Divide external absorbs by that same raw
healing total to get the absorb fraction. [Sample healing events](https://forever.warcraftlogs.com/reports/QW9xA8vPFfcqtYjn?fight=58&type=healing&target=4&view=events)

Read the start and end of Inspiration and Ancestral Fortitude in the tank's Buffs timeline. Take the union of both
buffs over the fight. Average the resulting 15 uptime percentages, giving each fight equal weight.
[Sample armor buff timeline](https://forever.warcraftlogs.com/reports/QW9xA8vPFfcqtYjn?fight=58&type=auras&source=4&view=timeline)

| Input              | Log estimate | Preset |
| ------------------ | -----------: | -----: |
| Inspiration uptime |       24.41% |  24.4% |
| Incoming HPS       |       827.76 |    828 |
| Healing cadence    |      0.813 s | 0.81 s |
| Cadence variation  |      2.439 s | 2.44 s |
| Absorb fraction    |        2.55% |  2.55% |

- The tanks received 6,138,866 raw external healing over 7,416.205 seconds, including 1,017,850 overhealing
  and 156,628 absorbed damage. The six Warrior pulls averaged 863 HPS and 16.5% Inspiration uptime.
- For cadence, combine effective external direct healing and periodic healing at each timestamp. Keep timestamps with
  at least 250 effective healing. Measure gaps between successive timestamps within each fight and pool the gaps.
  Absorb consumption timestamps measure when damage lands. Use them only for the absorb fraction.
- Of 6,177 gaps, the median is 0.813 s, the 90th percentile is 2.752 s, and the 95th percentile is 3.008 s.
  For the sim's right-hand uniform interval, the 95th percentile is the median plus 0.90 times the variation.
  Fit that percentile to the logs. The fitted 90th percentile is 2.76 s. The interval has an upper bound of 3.25 s.
  The logged 99th percentile is 6.00 s, beyond the model's bound.
- At a 200 effective healing cutoff, the median is 0.724 s and the 95th percentile is 2.997 s. At 350 effective
  healing, those values are 0.992 s and 4.216 s. The 250 cutoff keeps ordinary HoT ticks and excludes most small
  incidental heals.
- The five wipe reports give 721 pooled external HPS through the tank's first death. Their per-pull rates run from
  680 to 856 HPS. Two main tanks died during the 15 recorded kills. The primary tank died in all five wipe reports.
  The kills and the selected wipes support a healing sensitivity check. Their death fractions depend on report selection.

### Survival check

- Estimate maximum health from adjacent Resources events with nonzero effective healing or damage and recorded health
  percentages. Divide the event amount by the change in health fraction. Take the most common estimate per tank.
  The six Warriors read 10,839 to 12,264 maximum health, with a median of 11,417.
  [Sample tank health events](https://forever.warcraftlogs.com/reports/x9YRZ2PNAFaGCW1v?fight=77&type=resources&source=11&view=events)
- Use the P1 Protection Warrior benchmark with 10,155 armor, 11,416 maximum health and the default Protection APL.
  Enable Demoralizing Shout and Thunder Clap. Run the 495 s encounter 3,000 times per healing model using paired seeds
  and the logged mixture of encounter strategies. The fitted model gives 33.5% survival. The 550 HPS generic tank
  model gives 1.8%. Substituting the wipes' 721 HPS in the fitted model gives 17.5%.
- The real healers put a median of 2,601 effective external healing into the Warrior tank within one second after the
  26 Slashes that dealt at least 5,000 damage. The median after smaller hits was 665. In the aggregate model, each
  heal's size depends on the sampled interval. It has no provision for timing large heals around Slash.
- The stat weight run produced nonzero chance-of-death differences for stamina, armor, defense rating, block value
  and Fire resistance. The weights describe the fixture's gear, health, rotation and healing model.

## Guardian defensive timing

- Use the shipped Bear gear, talents, buffs and consumables with the Umbrinoth healing preset at 828 HPS.
  The tank starts with 13,396 health and 14,547 armor. Simulate each pair with labeled random rolls starting at seed 1024320.
  For the 495-second Logged mix, pool two 12,000-pull batches using starting seeds 1024320 and 1162000.
  Count a pull once if the tank reaches zero health. Hold the raid, encounter and healing settings fixed within each pair.
- Replay 80 failed pulls selected evenly by seed from a separate 4,000-pull Adaptive Bear run starting at seed 725420.
  Assign each death to the hit that first reduced health to zero. Count earlier Slash hits within two seconds of death.
- Infernal Slash: 37 of the 80 killing blows. Slash landed within two seconds of death in 45 replays.
  The median lethal Slash dealt 10,048 damage against 7,674 remaining health. Three Slashes exceeded full health.
- Other killing blows: 16 boss swings, 15 add hits, six Legion Flames ticks, four Rain ticks and two Mark of Doom splash hits.
- Frenzied Regeneration: Expending it on lighter damage leaves fewer uses for the portal waves.
  The timing trial reserved it before the first imp wave and between 60 and 180 seconds remaining, with an emergency threshold.
- Major Healthstone: The timing trial used the 1,800 heal during the Infernal Slash windup if current health is low enough.
  In seed 1032432 the Healthstone landed at 484.57 seconds, before the lethal Slash from the Adaptive Bear replay.
  Barkskin reduces physical damage. Its benefit here comes from boss and add swings.

| Soak strategy | Duration | Pulls per rotation | Adaptive Bear deaths | Timing trial deaths |
| ------------- | -------: | -----------------: | -------------------: | ------------------: |
| Logged mix    |    495 s |             24,000 |      14,377 (59.90%) |     14,077 (58.65%) |
| Logged mix    |    400 s |              6,500 |       3,417 (52.57%) |      3,307 (50.88%) |
| Raid soaks    |    495 s |              6,500 |       2,816 (43.32%) |      2,699 (41.52%) |
| Logged mix    |    520 s |              6,500 |       6,379 (98.14%) |      6,374 (98.06%) |

- At 495 seconds in Logged mix, 873 pulls survived only with the timing trial and 573 survived only with Adaptive Bear.
  The paired 95% confidence interval for the death-rate reduction is 0.94 to 1.56 percentage points.
  Average DPS was 542.22 with Adaptive Bear and 541.94 in the timing trial.
- Berserk starts at 510 seconds. At 520 seconds, death rates exceeded 98% with both rotations.

### Heal timing trial

- Run the same Guardian at 828 HPS with Adaptive Bear for 6,000 paired 495-second pulls starting at seed 1244100.
  Move the next scheduled heal forward when the tank stays below 40% health for 300 ms. Sample health every 150 ms.
  Also advance a heal due after Slash if health is below 80% during the windup, after at least 400 ms of cast time.
  Skip the displaced heal at its original time. Keep its amount and all subsequent scheduled heals.
- In Logged mix, the baseline gave 3,578 deaths (59.63%). Low-health timing alone gave 3,271 (54.52%).
  Slash timing alone gave 3,446 (57.43%). With both rules, deaths fell to 3,120 (52.00%).
- With Raid soaks, deaths fell from 2,548 (42.47%) to 1,976 (32.93%) with both rules.
  This trial tests timing sensitivity using the same healing budget. Its health cutoffs and reactions were chosen for the trial.

### Guardian soak and add assignments

- Inspect the 22 guild speed rankings on December 18. Take the five kills whose main damage recipient is a Guardian.
  Count solo hits from the unmitigated Slash amount. Read tank health from Resources events before each solo hit.
  Read external healing from the tank's Healing table with Overheal enabled. Sum the Raw HPS column excluding the tank.
  Count positive Fel Blast hits, including absorbs, in the Damage Taken events. Group Felhunter swings by instance.

| Guardian kill                                                                                                                              | Slash hits | Solo hits | First-wave Fel Blasts | Final-wave Fel Blasts | External raw HPS |
| ------------------------------------------------------------------------------------------------------------------------------------------ | ---------: | --------: | --------------------: | --------------------: | ---------------: |
| [South Sudan](https://forever.warcraftlogs.com/reports/mM46qGBAPZYwRzVd?fight=69&type=damage-taken&source=2&ability=1295687&view=events)   |         22 |         1 |                    85 |                   119 |            818.4 |
| [Myst](https://forever.warcraftlogs.com/reports/DwrHNaTMZ46Rt8kc?fight=54&type=damage-taken&source=1&ability=1295687&view=events)          |         23 |         6 |                     0 |                     1 |            760.1 |
| [Numen](https://forever.warcraftlogs.com/reports/hXy9BLgGTZnqPxFv?fight=61&type=healing&target=112&options=8)                              |         23 |         0 |                   205 |                   181 |            971.2 |
| [Northern Zwei](https://forever.warcraftlogs.com/reports/HdJFWkKBrvzwZpny?fight=39&type=damage-taken&source=1&ability=1295687&view=events) |         23 |         1 |                    24 |                     4 |            676.4 |
| [Therapy](https://forever.warcraftlogs.com/reports/7ZNGdB2axDmnTAb4?fight=61&type=deaths&source=1)                                         |         24 |         0 |                    93 |                   193 |            850.4 |

- The eight solo Slashes landed at 91.6% to 100% health. None had a Fel Blast within three seconds on either side.
  Myst took six of the solos, one Fel Blast, and no Felhunter swings. The other four raids mostly shared Slash.
- South Sudan, Numen and Northern Zwei kept first-wave Felhunters into the final wave. Therapy kept one first-wave
  Felhunter active into the final phase and took no swings from the final wave. Therapy's tank died at 8:32.
- In Logged mix, draw one of the five profiles for any tank class. Keep its soak strategy, add exposure and raw tank HPS together.
  Low selects Myst or Northern Zwei. Typical selects South Sudan. High selects Numen or Therapy.
  Use Numen's higher first-wave cast chance to fit its 205 hits. Apply any explicit Slash or Felhunter setting after the draw.
- At the preset's 828 Incoming HPS, the boss tank's healing model uses the raw HPS in the table.
  If Incoming HPS is edited, scale the selected pull's rate by the configured value divided by 828.
- In the fixed-HPS diagnostic, compare 10,000 paired 495-second Guardian pulls using seed 1436000.
  When the sim sampled soak and exposure together, Adaptive Bear deaths fell from 60.01% to 54.34%.
  With the scratch heal timing trial, deaths fell from 52.02% to 45.05%.
- With the same duration and seeds, compare flat 828 HPS to the logged rates for the same profiles and Adaptive Bear.
  Deaths changed from 27.87% to 46.44% in Low, from 92.47% to 82.20% in High, and from 54.34% to 57.50% in Logged mix.
- With raid soaks, high portal exposure, overlapping Felhunters and the heal timing trial, compare 828 and 971.2 HPS.
  At 485.606 seconds, the higher healing rate reduced deaths from 73.99% to 24.68% over 10,000 paired pulls.
  This comparison holds damage inputs fixed and uses the existing high portal band.

### Phase healing

- Use the five Guardian healing reports above. Group external healing events by elapsed fraction of the pull.
  Include effective healing, overheal and consumed absorbs. Exclude the tank's own healing and shield fades.
  Measure the opening, first imp wave, middle, and final portal windows at boundaries of 20%, 34%, and 84%.

| Guardian kill | Opening HPS | First imp wave HPS | Middle HPS | Final portal HPS |
| ------------- | ----------: | -----------------: | ---------: | ---------------: |
| South Sudan   |       802.3 |              897.8 |      775.7 |            903.4 |
| Myst          |       843.7 |              655.3 |      781.3 |            684.0 |
| Numen         |       770.9 |            1,486.2 |      836.0 |          1,196.7 |
| Northern Zwei |       697.3 |              600.5 |      687.6 |            658.3 |
| Therapy       |       941.7 |              884.9 |      771.5 |            953.8 |

- Normalize each pull's window rates to its full-pull HPS. Move the final window with the final phase setting.
  Apply each rate only to the part of the heal's scheduled interval that falls in that window.
- The priority-heal trial advanced the next heal after 300 ms at or below 40% health. It could also advance a heal
  due after Slash if the tank was below 80% after 400 ms of the cast. The advanced heal kept its scheduled amount.
- Compare 20,000 paired 495-second Logged mix pulls at the 828 reference with Adaptive Bear.
  Use two batches of 10,000 starting at seeds 1436000 and 1690000. With constant per-pull rates, 11,487 tanks died
  (57.44%). With phase rates and priority heals, 5,708 died (28.54%). The test keeps each profile's total healing budget.

With six soakers, compare healing options on the default Guardian at 493 ± 22 s with Fire Resistance Aura.
Use 12,288 paired pulls in batches of 512 from seed 180019. Repeat with High add exposure selected.

| Healing model                     | Default add exposure | High add exposure |
| --------------------------------- | -------------------: | ----------------: |
| Phase budget with priority heals  |                3.10% |             2.96% |
| Phase budget with standard timing |                5.15% |             6.30% |
| Constant rate from each profile   |               15.67% |            34.29% |
| Fixed 828 HPS across profiles     |               27.05% |            63.69% |

The preset uses standard heal timing. The portal-phase budget changes each heal's size.

## Guardian EP presets

Use the DPS and survival weights in columns H and I of the Weights tab. The sheet measures each stat over one million paired pulls.
Both columns use Agility as the reference. The Offensive preset uses 60% DPS and 40% survival. The Defensive preset uses 30% DPS and 70% survival.
[Guardian stat weights](https://docs.google.com/spreadsheets/d/1aLhZOkuaMROA-0j1ILpoTaV_LPdJ1WTK5Bg_xpaDV-M/edit#gid=723627632)

Divide the weights for Hit, Crit, Haste, Expertise and Dodge by their rating points per percentage point. Defense uses one rating per skill point.
The Bonus Weapon Damage weight equals Main Hand DPS divided by 2.5 at both skews. The gear picker derives it using the Bear Form swing time.

## Reports

Kills:

`JKf6rLkXMjx3DWPz/50`, `mM46qGBAPZYwRzVd/69`, `nr4aVFPZTpR7bXcJ/2`, `71nHzpNrGLbtMKkw/71`,
`wVXdgxtR67hJAjyr/2`, `xGkMLBYjJ26K1NDt/64`, `aw8Q7FmVTPBcWfN4/36`, `x9YRZ2PNAFaGCW1v/77`,
`rpaCGBLWxt9jqgXn/59`, `VvXpDBTjxHRa23fJ/180`, `LpvBX6k8rwqnjZFV/59`, `g8jhzMkZ3HtdCDTq/94`,
`m13p7N9DXTGzfkbj/125`, `QW9xA8vPFfcqtYjn/58`, `NVjJ6nmRYgKvD783/39`.

Wipes:

`m13p7N9DXTGzfkbj/121`, `m13p7N9DXTGzfkbj/122`, `m13p7N9DXTGzfkbj/123`, `m13p7N9DXTGzfkbj/124`, `LpvBX6k8rwqnjZFV/55`.

The cast sample is 11 kills and five wipes. The first four listed kills returned melee and debuff events.
Their cast views returned no rows. Report `Cthq81c69yjrmxFw/36` is a second upload of `aw8Q7FmVTPBcWfN4/36`.
