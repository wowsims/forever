# EV-0289: Proc rate of Featherstorm Longbow

- Claim: Featherstorm Longbow (item 278219) casts Storm Shot 1306765 at 1.95 procs per minute, priced on the weapon's
  2.9 s base speed for each landed ranged hit. The rate is observed: every wearer is a hunter, and Storm Shot's travel
  leaves no lone-unit rate to check it. Serpent Sting and Volley do not roll it.
- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006): the rate from the stream of every wearer
  in the report index on 2026-12-11 17:49 UTC, the reports listed under the count; what rolls from the fights in which
  each wearer's CombatantInfo shows the bow in 1ajKJVNQpPBTWZqD 34, 35, 45, 46, 48, 50; 9m4tBba6j3AcdvVh 100, 101,
  108-124; CDv7RLb9cK6h4TyQ 59-61, 69-73, 75; tPYh4ZXHWrqxyL6G 88-95, 97-104
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC. The reports are other players', so the
  hotfix each player ran is not recorded.
- Date: 2026-12-09 to 2026-12-11, by report start
- Pull request: #1519, #1536

## Count

The count is EV-0293 §Method. It counts each Multi-Shot target as one roll.

4,840 procs on 51,855 rolling hits, 26 hunters, 39 runs: all hits 1.93 [1.88, 1.97]. Lone Auto Shots 1.73 [1.45, 1.99]
(225 procs on 2,696 lone units) and specials 1.75 [1.49, 2.06] (121 procs on 1,432) read lower, but Storm Shot is a
missile: it lands a median 726 ms after its shot, 98th percentile 1,133 ms, and its travel window of [-20, 1143] ms
passes the 400 ms a lone-unit rate needs.

Reports: 1LpMH8mrCNwx67AK; 1ajKJVNQpPBTWZqD; 3bp9TfNdyXrhL824; AGm2Q3BnJPdkf8TD; Bw6TbAvXq9c3M8gy; CDv7RLb9cK6h4TyQ;
D7N6aMw14PmgWbyJ; Dgktb1j8mXTnNK2P; Fhkwxgnp4BdRPGKC; FwfP2WaGkgXhxrY1; HBL62jKynv43t9Fg; JrFkw7XbPzNAYdT1;
MfQ9dGHjD1hPRnpz; PdA7t2nK4kMZ9HLr; R84MZHmLvpdGVPJX; V8cKhpHXLkCF1jBG; W4XQYdrGp168zCNq; WQKxLTJnjDVwAg29;
XAHxcJzv1dKakPGY; Xgtc9TVKLp3Wy8MD; YnFwDMAaqPBJZhrX; ZDpAjt97LFgaNnYJ; cQ4Nzh2PyFpag6k7; cZy7wqhrQkB1DPbR;
crV6kjhGKqwNf4pJ; dNxjJLTG2z4gBvD1; gm3GzAvVJRLtc4fk; gnbwatk9mDQKNAyY; hDTjwkFya4Qgdz1G; hF3nMZTARpGJ1248;
kDqjrRQHpyTvbwAh; kGFMpLTQfNHrj6D9; n2xwCHqTMXAt7vbf; qXNfFkLwjBpPT7Zg; qxnMYA8dQPfZG3NL; vZrfdzcgwP17yTW2;
w6jMvP4zkTCfpcgH; y7HcqvPAKQWdaRbN; zbMrHcJjg8VLFCQ3.

## What rolls

- Serpent Sting does not roll it. Over the four reports the Sources name for what rolls, a Serpent Sting cast with no
  shot within 1.5 s either side is followed by a Storm Shot within 1.5 s 12 times in 510, against a chance of 11.5% a
  shot.
- Volley does not roll it. Over those reports, none of the 59 procs without a shot 0.15 to 1.3 s before them has a
  Volley wave in that window.
