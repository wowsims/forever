# EV-0289: Proc rate of Featherstorm Longbow

- Claim: Featherstorm Longbow (item 278219) casts Storm Shot 1306765 at 1.95 procs per minute. The rate is priced on
  the weapon's 2.9 s base speed for each landed ranged hit. It is observed: every wearer is a hunter, and Storm Shot's
  travel leaves no lone-unit rate to check it. Serpent Sting and Volley do not roll it.
- Later count: the rate, §Count of the 2026-12-09 to 2026-12-16 reports
- Sources: Warcraft Logs (forever.warcraftlogs.com, zone 3002, Hyjal Summit), the fights in which each wearer's
  CombatantInfo shows the bow: 1ajKJVNQpPBTWZqD 34, 35, 45, 46, 48, 50; 9m4tBba6j3AcdvVh 100, 101, 108-124;
  CDv7RLb9cK6h4TyQ 59-61, 69-73, 75; tPYh4ZXHWrqxyL6G 88-95, 97-104
- Game build: 1.60.1.71346, which every region listed from 2026-12-09 00:58 UTC. The reports are other players', so the
  hotfix each player ran is not recorded.
- Date: 2026-12-09 22:43 to 2026-12-10 01:53 UTC, by report start
- Pull request: #1519

## What rolls

- Serpent Sting does not roll it. A Serpent Sting cast with no shot within 1.5 s either side is followed by a Storm Shot
  within 1.5 s 12 times in 510 (2.4%). That is far under the 9.4% chance a shot has in the count below.
- Volley does not roll it. None of the 59 procs without a shot 0.15 to 1.3 s before them has a Volley wave in that
  window.

## Count of the 2026-12-09 to 2026-12-16 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, raid zones 3001 to 3006), the wearers EV-0293 takes: 58 reports,
  listed below
- Game build: 1.60.1.71346, and 1.60.1.71427 from 2026-12-14 18:41 UTC. The reports are other players', so the hotfix
  each player ran is not recorded. The window spans the 16 December class tuning (push 115073), split below
- Date: 2026-12-09 to 2026-12-16
- Pull request: pending

The count is EV-0293 §Method. It counts each Multi-Shot target as one roll.

7,824 procs on 83,427 rolling hits, 46 hunters, 59 runs: all hits 1.940 [1.903, 1.972]. Lone Auto Shots read 1.75
[1.49, 2.02] (277 procs on 3,284 lone units). Specials read 1.88 [1.71, 2.03] (541 procs on 5,953). Neither checks the
rate. Storm Shot is a missile: it lands a median 682 ms after its shot, 98th percentile 1,364 ms. Its travel window of
[-20, 1,374] ms passes the 400 ms a lone-unit rate needs. The reports before 2026-12-16 read 1.93 (5,162 procs, 40
runs), the later ones 1.95 (2,662 procs, 19 runs).

Reports: 1LpMH8mrCNwx67AK; 1ajKJVNQpPBTWZqD; 3bp9TfNdyXrhL824; 49kPrmfnNVgFjxZd; 729mwqpxXnP3N4j1; 7apCj8VgkJvPQDM1;
8DnCRgmqkbYH2tvX; A319mPCZaFjqfXVd; AGm2Q3BnJPdkf8TD; Bw6TbAvXq9c3M8gy; CDv7RLb9cK6h4TyQ; D7N6aMw14PmgWbyJ;
Dgktb1j8mXTnNK2P; Fhkwxgnp4BdRPGKC; FwfP2WaGkgXhxrY1; HBL62jKynv43t9Fg; JrFkw7XbPzNAYdT1; MbX9PnaVgBd1W4YL;
MfQ9dGHjD1hPRnpz; Nq4WytD8TaXnRzrY; PdA7t2nK4kMZ9HLr; R84MZHmLvpdGVPJX; Rjt8AMrFTVmNXhGf; V8cKhpHXLkCF1jBG;
W4XQYdrGp168zCNq; WQKxLTJnjDVwAg29; X4fDQVPCWyrzagxt; X7GDHxMRvJkajYyh; XAHxcJzv1dKakPGY; Xgtc9TVKLp3Wy8MD;
YBKvxW7Z3pmnJaCL; YnFwDMAaqPBJZhrX; ZDpAjt97LFgaNnYJ; af2xApqPVDgK6cz7; b8M2gytCzfXd769N; cQ4Nzh2PyFpag6k7;
cZy7wqhrQkB1DPbR; crV6kjhGKqwNf4pJ; dNxjJLTG2z4gBvD1; gm3GzAvVJRLtc4fk; gnbwatk9mDQKNAyY; hDTjwkFya4Qgdz1G;
hF3nMZTARpGJ1248; kDqjrRQHpyTvbwAh; kGFMpLTQfNHrj6D9; kcB1HgRvzL8hGA2V; n2xwCHqTMXAt7vbf; n6VhFaRtjcD9kPg7;
q4jnCtvbwpMaP6hK; qXNfFkLwjBpPT7Zg; qxnMYA8dQPfZG3NL; vHdNXWhPLbBz3pnZ; vKYgm6QXMNwGD1yd; vZrfdzcgwP17yTW2;
w6jMvP4zkTCfpcgH; y7HcqvPAKQWdaRbN; zJygh2fZ7TpAP63b; zbMrHcJjg8VLFCQ3.
