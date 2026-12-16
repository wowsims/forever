# EV-0131: Highborne Research Tablet rates on melee, ranged and spell hits

- Claim: Highborne Research Tablet (260205) procs 2.95 times a minute, a weapon hit priced on its own weapon speed, Auto
  Shot included, and a spell hit on its cast time, 1.5 s at least; the rate is measured. Periodic ticks, damage shields
  and Thunder Clap never proc it.
- Sources: Warcraft Logs, every player wearing the tablet in 55 reports: 1GBhzTR8CZwcJfFV, gBDMLv8J1K7nqkpd,
  FHqYCNcKntvDAjxg, 2HMyR6kfbWKzBhtv, JK1z96cCrj28tpBV, mhbXcFqf9xTaA1NP, JFqRThp6Z4HrnBwf, CF7ztDwY8pJ9KZhn,
  KqZ6xWAfDLGrVjYJ, A7ahGYbzQ8M1ZtF6, apNB26JmYPyhFWjH, rPpHYfq3tNnwJRMd, 8jzXTaqr732V9DxJ, byvnpga9tMq3BfX6,
  NXMZV9xjvWpB7GtP, 1X37tZRzgkmd9rNP, dxZCXJvPLKAB3cnQ, vyWAYhM3CFkRf12B, Zh9LTdGmgbW1BXw3, 1nTQBK4hmcaLbFZV,
  rphdM14FbnTBaj3V, 1ZyhaVDdFtTYWMcC, TkdjxNKfy9wWDhQp, AvNwTdyBbDncFf2h, 7tLY1pVK9wRWPABX, 9zxHaWbYT3gqDQvF,
  apcNj7QY8tPhLw2B, VkLX4CZnc68R2Gb1, wJtPdpxFGQCM9f3c, Q7V24RA9HTg6F38p, 369Yv2NcqrygTpwX, KG62VXF3a97CxtAg,
  gtNvbhF9aZCXyzVk, zmTNyXkfqtpgcM1H, XvjpYan3qxF9WRgz, 7rGZbTJtpAqnBh2Y, xbJBZj14NWCXrhAm, MWrPDAVFCBXzh8Z6,
  VLz78BfZyWa3Cxr2, Dbfd6avYpzwTCx3N, jTX2kZ1K7gzt3dcL, nyMqbY64tL7HhKQJ, 8GNt2hC7v1rWRXyc, cD6JqWvBhk19xL3r,
  BRxGa38JnVhPKw4A, jXTVfy3ApWKPYwDG, jrTKDZcxNBvtdAP6, H2T7NDqBgm6LxGYK, LyjHDc4nCYmBMRNX, QRCgnhck3KVq6vBT,
  4Tc3yBNVYn7wW8RJ, daT4FcQgCYw2WBq6, RY1yA2PFCBwb4MZa, 6kN78G2xfqy3vwTP, MypmYhB3RX9FJ7Kx; all fights
- Game build: 1.60.1.70888 for the 7 reports from 2026-11-10 to 2026-11-12 (the 2026-11-10 one possibly 1.60.1.70862)
  and 1.60.1.70938 for the 48 from 2026-11-13 to 2026-11-15, across the hotfixes from 113890 to 114102; the hotfix
  each player ran is not recorded
- Date: 2026-11-10 to 2026-11-15
- Pull request: #1051, written up in #1053
- Later count: the rate, §Count of the 2026-11-10 to 2026-12-10 reports

## Method

The reports hold 76 wearer streams and 14,699 Ancient Power (1265634) damage events. They hold 73 runs. Count a run
logged in two reports once. Count a run from the first fight its gear shows the tablet in. Leave out a stretch of more
than 5 minutes of combat with no proc. Take the tablet as swapped away in it (63 of 2,851 combat minutes). One run stops
proccing after 10 minutes with no gear change logged.

Ancient Power is a missile, and the log has no event for its launch. Its damage lands about 100 ms after a melee hit,
and 300 to 800 ms after an Auto Shot lands. Count a hit only when it is isolated. A hit is isolated when no other damage
event of the wearer and no Ancient Power lands in its window. The window is within 400 ms of the hit (melee) or 1,200 ms
(ranged and spells). A hit procs when Ancient Power lands inside that window after it. Each proc then has one hit, and a
hit's timing does not depend on its roll. Split dual wielders' white swings by hand on their damage before crits. Take
druid melee at the form's speed, 1.0 s in Cat Form and 2.5 s in Bear Form. Tell the form from the white swing interval.

Count as spells only the wearer's own cast hits on their first target. Leave out:

- an area spell's pulses (Volley, Blizzard, Consecration, Rain of Fire, Arcane Explosion, Chain Lightning and the like)
- a second target of the same hit within 10 ms
- a hit with no cast event of its own
- Windfury, Seal and poison hits

This count does not measure an area spell's chance per target. §Rates does, on Arcane Explosion.

Each rate carries two 95% intervals. One comes from the hits: Wilson for a chance, profile likelihood for a rate per
minute. The other comes from 2,000 draws of whole wearers, which also carries how much wearers differ. Take the margin
as the wider half. With no procs, the wearer draws are all zero, so the bound from the hits holds.

## Rates

- Count: §Count of the 2026-11-10 to 2026-12-10 reports
- Proc: equip proc 1318159
- Rate: 2.95 PPM, measured

All hits read 2.93 [2.91, 2.95], from 195,196 procs on 1,839,488 rolling hits, 617 wearers, on weapon hits. The rate is
all hits.

- One-hand white: 2.88 [2.80, 2.95], 5,658 procs on 37,635 lone units, 284 wearers.
- Dual-wield white, which sets no rate: 2.86 [2.80, 2.93], 9,267 procs on 102,874 lone units, 464 wearers.
- Lone Auto Shots: 2.75 [2.62, 2.88], 2,176 procs on 16,408 lone units, 314 wearers.
- Specials: 2.93 [2.84, 3.02], 6,061 procs on 46,745 lone units, 595 wearers. Sinister Strike gives 1,808 procs on
  14,329 of them.
- Two-roll abilities, priced as one roll: 3.07 [2.58, 3.59], 131 procs on 904 lone units, 149 wearers. They are left out
  of the rate.
- Travel time, pooled over melee and ranged hits: the proc lands a median 380 ms after its hit, 98th percentile 1338 ms.
  The window is [-20, 1348] ms (5,599 isolated hits).
- Paladin check, which sets no rate: lone white swings 2.84 [2.57, 3.10], 384 procs on 2,502 lone units, 72 wearers.

Ranged hits read below the rate. The 91 wearers whose weapon time is at least 90% ranged give 2.85 [2.79, 2.91] on all
hits, 19,659 procs on 136,314 hits. The sim rolls 2.95 on them too.

Part of this count is players with no earlier tablet stream on disk, in reports from 2026-12-03 on. On their own they
read:

- Weapon hits: 2.96 [2.93, 3.00], 79,686 procs on 720,063 rolling hits, 280 wearers.
- Casters' spell hits on cast time: 3.30 [3.06, 3.65], 804 procs on 9,297 lone units, 25 wearers. The interval is above
  2.95, and neither cast time nor a flat chance clearly fits better.

Dropping the swapped stretches (828 active minutes, 2% of hits, in 49 runs) moved the read from 2.87 to 2.93. Left out:
52 of 1,036 runs in Cat or Bear Form. 19 runs logged in two reports count once.

The one-hand white rate reads on the melee delivery's window, [-20, 452] ms (a median 136 ms, 98th percentile 442 ms,
12,512 isolated hits). The lone Auto Shots read on the ranged delivery's window, [-20, 1358] ms. That window has a
median 633 ms, 98th percentile 1348 ms and 3,307 isolated hits. Both are past 400 ms, and so is the specials' longest
window. So no lone-unit rate checks the rate by EV-0183 §Method. The owner takes the rate as measured (2026-11-23).

Casters' spell hits, each priced on its cast time and 1.5 s at least, read 3.01 [2.84, 3.20]. That is on 1,715 procs
over 21,887 lone units of 60 wearers. They fit better than a flat chance per spell hit, 7.84% [7.39, 8.42].

Arcane Explosion rolls it on each target: 1,167 procs on 15,780 lone units (7.40%), 47 wearers. The rate on 1.5 s gives
7.38%.

Of the hits no cast logs (direct hits in the log, not periodic ticks), Flamestrike's rolls it: 129 procs on 1,551 lone
units, 110 predicted. These roll nothing, with no proc on any lone unit: Rain of Fire (2,018 units, 143 predicted),
Ignite (609 units, 43 predicted), Blizzard (297 units, 21 predicted), Fire Nova (186 units, 13 predicted).

Thunder Clap never rolls it. The tablet investigation on the 2026-11-22 sweep's v16 run (`runs/2026-11-22-2335-v16`)
found 0 procs on 1,370 lone Thunder Clap hits. Its per-kind fit attributes 0 across 3,929 Thunder Clap hits. A warrior's
Thunder Clap always lands batched with its debuff. So the lone count is a pass over those batches.

Debuff-only landings roll nothing. They show 5 procs on 3,175 lone melee landings and 1 on 4,511 lone ranged ones. The
white chance predicts 302 and 616 on those.

Leave out per-class reads, since casters' runs mix spell procs into the weapon-hit count. Reports from 2026-11-10 to
2026-12-10.

Reports and fights: 12MCBnGNPTK9pwZD 1-22; 12Rqtm39JhzTLpnf 1-6; 17AwJDhXbM3Wy26P 3-10; 17pakDrQfgCHwNVR 1-8, 10-13,
15-25; 1AmLzHRhZKWCJVab 1-41; 1BG3RTZ7HdjxWwNk 4-8; 1GBhzTR8CZwcJfFV 89 fights from 1 to 99; 1GHft4AFdgV9BXZr 36-39,
41-51, 53-67, 69, 71-73; 1J6DaW8d9wAHcBjm 12-54; 1JLq46yg7wYNhan9 1-28; 1MTZ324bJV6FQxDz 1-6; 1N6apHVXGzgJTRqv 1-28,
30-35, 37-42; 1N8qGXMhjdJWKmVt 1-15; 1TJz8QX7RB2PxaK9 6-79; 1Wc4yTf2MQPxwXDa 1-4; 1X37tZRzgkmd9rNP 1; 1XWvgNdmLrVTx2jP
8-34; 1Xxzyja9VHq268Fb 4; 1aDTAnKBgHrM8ck7 15-55, 57-60; 1bGCzwfk2N6RjDtm 1-10; 1nwD739NkAFq2Wgv 14, 16-22, 24-27;
1r9PcH4YBDdaGvxn 12-37; 1t47fgGwHD632PWB 12-17; 1w3Fd7Ckgm8vYBxJ 1-3, 5-33, 35-44, 46, 48-50; 1wVJcRLDnXBpvxyY 1-5;
1yW89mkYCdGHL3Rh 2; 1z8TVhfbGpAFMwy2 5; 23p9dQ6ctrFBvJAf 1-3; 2786ZxTK9fBNAYGa 1, 3-14, 16-28; 27jYkrTgf6HXpaJG 1-39;
28qBHz36JmrbPnhy 1-11; 2CHbNzhWPj6GFqpA 1-2, 4-94, 96-109; 2HMyR6kfbWKzBhtv 1; 2HzD4B3JAXyGbqRg 4-22, 24-30;
2LbjmzfvYMcHx364 1-14, 16, 18-24, 26-27, 29-39, 42, 44; 2TpfBCAw3DrctKb9 7-33; 2YfdbFMgGhr7zHwQ 1-4; 2ZhaprQgqczPAkHy
1-2; 2cvZyVQwjDJp4Tk1 2-7; 2jVhab7AdFmZ9BcH 1-16; 2kQd7HgWLrmjazcM 3-6; 2mXywBCLNJHRW1xc 47-58, 60-64; 2my7VM6NBvjw1KZP
1-2; 2wJAXGVrykNqT1j7 1-5; 2wMHqVxyJkDbX6T1 2; 2z78YMyLPc6gZAn9 1-31; 34JNTZ7DgF1GYqtQ 1-18; 369Yv2NcqrygTpwX 1-2, 5;
386hHFZzpLCBx1XR 1-18; 39Wm18AtM4QXDGHn 4-11; 3CBqGay6HDMWbcd7 1-4, 6-12; 3CXr8BZMjQV2P6zA 8-9; 3Grndv2fHgw89qYm 1-4;
3Pa4C6wWQZJyjpxG 1-2; 3PynhamkW6ZKA49w 7-8; 3RqtcxY7PAa9yKHD 43-71; 3X9mxgTc246nJGLq 1-2; 3YVKvQybPhLq67cG 1-12, 14-19,
22; 3b7KyXnwPHxRaB4F 2-20; 3crM6wZqp4zay7Pk 1-2; 3dZbrMLKJRcAt74F 15; 3f6byPxGr7FTAn1k 1-2; 3fAz7QP6NXrKvjM1 1-5;
3qfDVTZ1J29zPChn 1-23; 3rbfhnMPDRzg4Zam 2-3, 5-13, 15, 17; 3ynKbjzH826YxNgc 1-2; 4328NbJWX1BKhTFq 1-2; 43AbhrVz128CfqyR
1-31, 33-40; 4DMTHvnFryJ2hPNb 1-21, 24-69; 4F3gXJM9PAHBYj2x 1-2; 4JBczmpHw6h8bWvg 1; 4LzF3wqX2ZA7hB1f 1-7;
4QJzfYwDkXFrbxgB 1-5, 7-11; 4Tc3yBNVYn7wW8RJ 31; 4TgHxrm8XNLtnWz9 2-3; 4Tyb1MmFXWCrcvtz 1-3; 4ZRYJtvPDkdVGWMx 1;
4b1vY2GhAr6QTwpX 9-52, 54; 4f2ygdYCzFAvqc6K 6-9, 11-12, 14-17, 19-31, 33-40; 4qcnZgD2pQTNYM96 58-69; 4tYzPqnHwKcdLFZB
1-33, 35-37; 4trYNmDdjXVQBKHp 33-34, 36-47; 4z7DZ2Qd8Jyg6rCb 2-3; 4zyTBfqQpJ6MrCjv 1-2; 62bxXWGjHdMYgkm7 4-22, 24-27,
29-39; 6FVmWYfq7DG2pzwJ 1-7, 9-10, 12-14; 6RNjVmYAgFQtXBvZ 1; 6RbXGyHh9fPkTp7W 4; 6RyvQntjxJgHZ7rd 1-25;
6VPh1gayXBA4RHcG 3-4; 6aMyN1GmxZd9XDQc 9-45, 47-50; 6gFrh7Zymx2TGLDX 3-26; 6jDxt3YBHmFQLfg7 4-55; 6jYxhgBkp9nXQWb8 1-31,
33-34, 36-41; 6jcxdQpGHvgTmVC2 2-5; 6kN78G2xfqy3vwTP 1-6; 6kZMyGqj2PhpLdT4 1-3; 6phWGAJvXCQZ9m2F 1-7; 6qGnhdvxpg4FYfJW
1-5; 6qtBhwN9grpafnDC 1-5, 7-45; 6tABDWzRhkqH23FJ 1-43; 6wRYhckC9n8tGWxf 1-9, 11-24; 73wQDtZ6y89cqRPY 1-2, 4-51;
78X2hvFYaqw6A4Pg 6-18; 78wWZfmgrJYzFXvD 4-27; 793YHZG1qJXN4xht 6, 8-16; 7BgjpJAzthQLbPXH 3-4; 7D2QvkXTntg1R8xN 1-53, 55;
7VK48RYkWCfb1wQT 15-16; 7YbTpkz4X8Vahvw9 1; 7bA2dTDyBq6YL4Ft 4-32; 7kBfFgCvJKpWVdPw 5-25; 7mMWhvDNP9CkTZGK 1-2, 4-9,
11-37; 7rGZbTJtpAqnBh2Y 1-11; 7tLY1pVK9wRWPABX 1-21; 7vAcRTZVJgLYdkbX 1-16, 18-19, 21, 24, 26-29, 31; 7vBKbr8JNFVYqM6n
1-18; 7xD3CJ4kyjBwdngz 5, 7-9; 82WLwYNzvjB3bXM6 1-2; 83cYV91DARnwWNaj 1-26; 8FBqfvLyWTdKxbZh 1-38; 8GNt2hC7v1rWRXyc
1-10; 8Gw7m39ZXFz1y2fv 1-32; 8QdtT9nWz1rbwJXm 1-3; 8W1AJkgp4aDzZVdL 1-2; 8ZGb4yCDpFg3wrBW 28-71; 8bMYmNnay7AhXZ1j 3-9;
8jzXTaqr732V9DxJ 3-7; 8kJMghFHKnAQdwxt 1-8, 44-54; 8mhtrBYqRJcbZWKA 8-33; 8q96XwxF7ZkDbK4p 1-5; 8vmk2H1AjW6pGTtx 1-7,
9-17; 8yKhLVTHAC26nrdq 3-6; 91a8kyFDQ3d7YCT6 1-2; 94yFjnbBp7TfLkq8 2; 96YFMZPqzHAgWB2v 7-8; 96tBVjg8RYJNMa7r 1-3;
98BAfwmka4xFLWyn 4-14; 9AwC2Dz4qpyVLMj8 7, 9-17; 9BNc8nbtQ2ZyWjkJ 2-3; 9CqWZbF1gKtH4mVv 1-6; 9DhxdRXBnCFQyGJA 1-17;
9H72ZkdBGfhCy6P3 1-21; 9JT1hKA7GmpCjNad 1; 9NTzDvmG27nQWKkH 1-3, 5-10; 9Pz7tXT6hANwjQnZ 3; 9QDMdpt1bmcAaR4q 11-44,
46-49; 9QKHCPLay1fMvtpc 1-6; 9X1RxGgkBanQrKMh 4-38, 40-42; 9aqN37nvRWfHYdbz 2-3; 9c3YtAfgKVja4vF7 1-4, 6-12, 14-35;
9fj2ZhF1zVxgpCYc 1-3; 9kvqL462VaHDpMzR 3-5; 9mTC1vwjF3kxr8fp 27-35; 9pHbTrgMNzj1JnAR 1-5, 7-17, 20-24; 9t8wPDVn1myMcXbL
26-44, 46, 48-54; 9v4mxBa83fnYwjJH 2-45; 9w8LFAHnbXzBQtkD 2-3; 9zxHaWbYT3gqDQvF 8-18; A1f6Nz7wvqTPyWR2 2-3;
A7ahGYbzQ8M1ZtF6 14-22, 24-30; A9cQkxK1nFVqtz3p 4-5; AC27mPQva8YxKZWH 9-21; ACTGrmZgQh38MvFf 2-3, 5-15, 17-19;
AMKFWCRk1jHJVcgq 1-22; APgkD94KpxtjLrWa 2; AQv4R3qDKT18dPcH 25-29, 31-65, 70-72; ARnjT6hzfCKb1rQc 1-2, 4-9;
AT2jv6mC1wL4KFkJ 2-3, 5-7; ATMmnV2tC3ZPb6G8 1, 3; AZ2Vh8njmXcwkbY4 20-35; AdLrCGwkB9pDa78J 3-22; AjLaX3VDnQYpR142 6,
8-22; AmV7NdD3ckGPtCHr 1-4, 6-12; AmdcG1zNvyLhp278 9-20, 22, 51; ApPcfKtbNYh9HLXd 3, 5-7; ArwL37gYH8aBPXNf 1-3;
AvNwTdyBbDncFf2h 1-19; AwCWrpJd37nYzjHZ 1; B3cfM9LWkpNzZDbP 2, 4-10; B8t12yNjZbpvkFgK 1-2, 5-7, 9-39, 42, 45-58;
BACYmQ13942MgZwk 2-5; BDMq1zmbXQW9K6ha 1-2, 4-8; BG4N36RXby1dZWQw 1; BMQaHmP4hTNzZgjn 15-61; BQPVwTa2693LmcYW 14-67;
BRxGa38JnVhPKw4A 1-6; BXn9brwp2RCkxYFT 1-9; BZ8Q1mHKCFJ7YTL6 3-22; BZDzfhJXYF8CQn92 2-3; BgfnkXrhcbvC2JDx 1;
Bhm1dHcrJtR38MDL 1-30; BkfLzJ67KA2PFwt4 1-7; Bm7Ddbw6rMzHqAnc 1-4, 6-9; BrvJkaLAKQ64zmPn 2-28, 30-31, 33-46, 48;
BtQVPcNZ4gXGkqT6 1-12; Bv1wAbztjpXh93Kf 4-12, 14, 16-27; BvYF3zCdcHkpx7AV 1-8; Bzn2YKa87JWLhZC3 1-28; C39RrabHdDgzt84F
17; C8jz2J6r97pQfP4Y 1-5; C8kgn6F4jJ3TwNhD 45-58, 60-68; CD23ZhKnm1ALRy6k 1, 3-5, 7-9; CDKVcP6ghZJtv8AW 3-6, 8-27;
CGD4qWMQJvKcxdg3 1-3; CGKftpJVRBPdkLhv 1-2; CJ8PQgzXn14wdBh6 1, 3-4; CLRHymh7ZtdTvfkc 17-53; CN68qfBaY3MLXkGP 1-2;
CTcx8mt4XabQ1AVr 26-34; CVWrh2cLZQPdXzj4 3-4; CbkrJZ9w16KdyA43 4-20, 22-41, 43, 45-47, 51-52; CcqHPYhMA19vRzTJ 1-22,
24-32; CgHQwvhL9n4MmZWq 1-4; ChKyY27NVxtdXqGk 17-24; CkNvQXz9fJ38Mm2n 6-59; CpQmbG7JzMBZFgwx 2-10, 12-16, 18-19, 21;
CqPk8KgFWYTMnw3D 1-4; CvAxPGwXVypL6QMb 1-37; Cz4Z8A7r9YgH6mp3 3-24, 26-32; D4Ywc39r2hJaHbtk 1-8; DF8QypnPhWAVd9cH 2-3;
DHqLyQkBJmKvTd8A 5; DKhBVzRMxr2qvnPN 4-6, 8-9; DLNprWQT2cqCXRBh 1-13; DLgGKwa4YrM9cykP 1, 3-37; DMmNAqVW3FJHKXz4 1-19,
21-22, 24-34; DZmX2Y9BHftpknxj 2-19; Dbfd6avYpzwTCx3N 5; Ddx2RWnArCKf6mqP 46, 48-54, 56; DhyxXqwHQJYFnCaW 1-2;
DhzFnmd3JvHkw7x4 11-22; DkgbqPc9LhRzvQtT 50; DmjBrYd7M9VZwCHF 18-27; DvhgCrkVJTBNbjwZ 89-96; DyLJQkw7HAjfbWtV 1;
F2GNAyvkbTg9Hwpm 1-61; F6478KRMc9rPz3fd 7-36; F8MqHnY1AxD9k72N 1-33; FAKHg1rxzfVvd4Jp 8-52; FHfyD2Qcr4ZNKA3J 4;
FHqYCNcKntvDAjxg 12-14; FKDA6d4g3v8TbhVB 3-5; FLRypBGk1wCPhqJx 3-18, 20-34; FNWa4Anxvg7zq1rT 1-2; FPZXNVJdw6xW2RCv 1-16,
18-31, 33-36; FPhaTWCG4Yzm613Q 4-7; FT7HQm3AfC64GtXx 1-4; FTnAvKkBfrqWJzPx 1, 3-11; FVacpL6RQkJwz7MH 1-3, 5-18, 20-22;
FW4fr3C7QhwApyYP 2-22; FZQvjCPbwG9MBLgN 1-9, 11-61; FcBHf46gJkzxrw7P 1-6; FjbXpMNWzdr3ca2Z 1-35; FvPGkAXN68YmWZRc 5-43;
Fw9hrWMc7tQ6yV3v 5-9; FxZ3LPJgqfyw6NmB 1-4, 6-19; G29y3QBWV7XDR6mj 2-12, 14-18; G3dqC8AQL2gp4zaj 1; G6MQvKfWzxAdRNVB
10-39; G921gkqV4PQzjHfp 1-32; GAgTXBmKL19Fw3JW 1-23, 25-31; GBzqtHRZJgDnQW8Y 1-2, 4-5; GLnNH2jQa8hT71DR 1-10;
GPaC16rNfRVJMthK 1-3; GTWvLjXyf9qD2rwB 2-6; GTvtDMCHxAJ3R2a4 1-59, 61; GWvB7xNaTbMVrXk9 8-22; GfH7XvV3rDKzT9Ly 1-6;
GhrqkVf4NKXBdL7w 1-21; Gj3BpJ7ayZYk6dvh 1-2; GjHhn9dbmPtxc1BR 1-16; GjLbrVTARKxMdh4w 1-12, 14-30; Grm31RaDY9H6JLz2 1;
GtLgZmQTDyfkW7xd 1-10, 12-24, 26-44; GxtP2YcDNgRZ8BLv 2-7, 9-15, 17-31; H2T7NDqBgm6LxGYK 1-2; H4k1pd8F2b9GmvKM 1-7;
H4zXMRpLWnYGhyCv 10-13; H7ty3WDPFJ8L2Vcq 1-2, 4-20; H8TakpXgcPNbt4Wz 1-10, 12-16, 18, 20, 22-25; H8XbkRvDQZ4p3Ywa 1-7;
HB7yCLD3wvVx4fj9 2-6, 8-16, 19-22, 24-26; HK4bRQ3WdqxmZnr6 10-14, 17; HR9Nv2ZpQWCtBmyg 1-11; HRCk1GPjxgKDTdMW 5, 8-9,
11; HV8qN14BKaRc6k9D 2-4; HVY3K9N7TZRDgMnL 4-32, 34; HVkAmgnMqyw8aWdc 21-45; HbD6tABVYqmjfwXM 2-5, 7-8; HkY3v6wMCAPyJZF8
1-3; HyXPNmtnvjbwd9p7 4-13; J2hyFK3rLQAgXBx4 5-6; J63NRLDhc4wBpKfM 9-71; J81QVY9qCnkXwg4G 1-5; J8YH1pCt7nWbcQha 1-11;
JAh6LPKTk1RYHfjn 1-12; JAqxj8zanf7Zk1gX 1-2; JBtCDYzLrFfx7And 1-6; JDNR7M2HrbTWdthG 2-5, 7-32; JDY9vR13h7QPGbKF 3-27,
29-47; JPjRwmcXGfZvnK9r 1-3; JQwbjnVYyGcP4rg8 16-22, 24-46; JYy7zcFGCghnA4BX 28-37, 39-48, 50-76; JaYfAVBPxRXr6mnM
25-26; JbQyngR8NWXKardc 3-5, 7-10, 12-17, 19-25, 28-45, 47-48, 50-63, 65-119; JgqGDR1m9aypjXQn 1-8; JhdA1gvHr439pDXC
1-9; JjVCDg6WNKXm2qz3 1-2, 4-14, 16-62; Jmh4c83d7rnxBT1P 12-19, 21-28, 30-34; JnxZq3gWFbCpPyhc 4; Jt4W3VdG7ML2hxgR 1-23,
25-34; JygKFc6M2LVn9N37 9-23; K3bAhZnRVaJCdpq8 9-19, 21-62; K4cP8prDwtYVXg7Q 2-5; KG62VXF3a97CxtAg 5, 7-9;
KJ3c7bhXzmY9tWxw 1-12, 14-44, 46-50; KP7C3w2YQbRrHjkg 1-4; KPRc1NJ7n2rFvyLG 1-18, 20-37; KTFjqc18vtZR6bY2 24-46, 48-88;
KVLgwAr9bB1dJyNR 1-18, 20-26; KVf2QnxhtyaPCwHL 1-44; KdQtvTWfGpD97NMc 1; KfgyHLbX6Zr4QTFa 1-5; Kfnaky2vF3xcDCTq 1-3;
Km9kGjNR6vAz4wFH 1-6; KqZ6xWAfDLGrVjYJ 1-3; KqjwWn3L4VGxrcgT 2-4; KxQM6NBVz1nqZ83g 1-13, 15, 17-32, 34-54;
L1Q7Zva6jw2HD43P 15-52, 54-55, 57-73, 75-102; L3HY2c4bzBtWpjVv 1, 3-18; L6XGbAdMqBc19KQ7 1-9; L7tdvhcYjgwHTrMz 1-32,
34-37, 39-44, 47-49, 51-61, 63-120; L8AzmQfqGN49BYTb 1-2, 4-6; L9fAZv6Yy3gCaXjP 2-6; LCJr8hR23BxjZ6PF 1, 3-4;
LFNZrg2Cpty63BnK 1-2; LMRd36cFJZwmWA8G 1-2; LQzF3wMDGkr6jgTn 6-7; LR9tJ8ZjYvyBPcQg 21-23; LVpxTafkz8AGwY1n 1-2;
LWNxtDgAhBdPcVj7 1-37; LZX87zpVhd1FJ9f2 36-87, 89-94; LanvdKf9YGVczDQ6 6, 8, 10-14; Lhd1BYxPTz9ny8Qw 11-50, 52-57;
LjPhkpVDtR1v72bc 1-28, 30-57; LkYjKP3HpcG7ZDVA 4-5; LqzyDYrZXPRGcC2k 48-72; LwNngyc6DQJKPt3G 2-3; Ly42hMWvZzK6Pd93 2,
4-38, 40-56; LyjHDc4nCYmBMRNX 1-2; LzVJcMYDhqfb8KFA 2-11; M3PjgdWBFatVDCvN 5-26; M4w7Z8g2C9yrLA3d 2-8, 10-53;
M9N1nWXraCA6zcBP 8-20; MAcatzW7rKRgLP8H 2-6; MHB4mVkPhTxXCtRw 1-38; MNnYRQjXHVdaLbtf 1-5; MPkB3vJmA9f6LgGn 2-22;
MWrPDAVFCBXzh8Z6 1-9; MbdCXB4KQ3tvVFxT 1, 3-4; MdcBfTHVnJyP3b4v 4, 6-40, 42-50; MfRva7kdFyWYj9Cm 1-2; MgnJP3NRTpVtq69L
1-4, 6; MhBjzq3vfKnmQHD9 1-6, 8-26, 28-42; MmwZ62PXHx4AWyLK 1-8; MwZcfaRyHb7PJhCW 7-8; MyAVf9BYX4Fq1mcT 34-54;
MypmYhB3RX9FJ7Kx 1-7; MzNCYtb3T2j4GRHQ 1-17; N7xp13VCTLWPqfBv 51-92; NB4ag2CcKryDT91x 1-5; NDcvBqy3rgkdVCfA 65 fights
from 2 to 75; NJt8GDXhrgz1pPm7 5-10; NKf89LT6ChzRQPMt 1-5; NQgc7H6wZA824mkV 1-5; NRYPbAMFc82pWXCa 1, 3, 5-23;
NV2Azam8FkhBZXRP 14-21, 23-46, 48-69; NVn2Gd7F1j9Z4cpr 9-12; NVtyQGT3hXrZv2f6 1-5, 7-50, 52-59; NXB1qdGJfa6CbHj2 1-3;
NXMZV9xjvWpB7GtP 154 fights from 1 to 163; NaRT92HhVXQZ13dt 11-26, 28, 30-53; NbwyAxHKzhYXV6L2 1-2; NcxbzW4kJYQ7DGhj
1-13; NdTXJzkWHLZrVQYm 1-3; NkhmzpbxcP7nC3t4 1-6; NqcH79bYBkx6vJmz 1-12; NqzkyL6jhaZKJXwC 1; P2r6JnBhkmdZfL4z 1-4, 6-8;
P4GWrnq9T8jNAxHd 1; P9zJQBwZVDfLvXh7 4-22; PDFVdp172Kwz8aqj 2, 4, 6-24; PHpZRvkJBDhX7wQA 2; PT3WyVFHKzYj4kv2 1-2;
PV7rqy9Zzn68GKCA 1; PVDgpGb83YxkXndz 3-12; PWAwZgV9LTDrFy6M 1-12; PfHh7bnG1QX6tmWg 1-5; PfWGTzQ1RyYc2FDX 1-9;
PmFf2CWnHVXh4zGg 2-13, 15-22; Pp1TFvyrLBKmN37A 1-2, 4-34, 36-37; PrBTCZn6yXGhqc3F 4-7; PzCarcw3TDQ6p7YH 1-23;
Q6xr3yPgXYam7RVJ 16-17, 19-20, 22-51, 53-54, 56-57, 59-63; Q7V24RA9HTg6F38p 1, 3-14; Q7fn64cVCFWZvrdj 2-6;
QAqvNHwD3Yt4VZf1 1-3; QDaBR8pV4dmwqnr9 1-17; QDhJnx9CctRbAwNX 5, 7-10; QHYbMNGhc6z9VP1a 11-13, 16, 18-29;
QL8pzw4fmRNF2aBD 1-13; QMLY8q2XNVry7bpj 42-44; QMx6abZcjpRXgK3q 9-26, 28-31, 33, 35-49, 51-75; QRCgnhck3KVq6vBT 1-2;
QZ3hRyAMbDrj9cHz 7-9; QbhWxjGRkF9Lmzq4 1-4; QjwpA7DPVfCZKkMy 1-42; QqKMnRmb7DrFXC36 1, 3-6, 8-9, 11-12, 14, 17-19;
QtNPHb9RaCY4j8Gq 1; QwmphLYJXT7GazMd 9-40, 42-48, 50-58; Qx47pDMPaJB3nFRm 2-8; QzjNR43MZh6XWDkP 1-2; R3Jr1Gf2YnTtDpyc
1-24; R792cjGCzgx4NaTM 1-2; R7f8rPp6tAYqBkVm 1-6; RFhn4YTrxBLXfCmc 1-2; RFnx9vPGgApd4TL8 2, 5-13; RFtjqcPd9yKr26wh 1-4;
RGXVBz8Lgmxnh76p 3-7; RLday7CnfvqTYXjp 12-21, 25-40, 42-45, 47-56, 58; RQVnvFMGYdhx6ajg 2-6, 8-9; RY9qdZmKhWr7JXnx 2-10;
RYmXFtrWGa2Qbxyz 2-4; RYqVD8yKzMtA6Ghw 1-3, 5-31, 33-35, 37-38, 40, 42-53, 55-57, 59; RcBpQfPZ8JkAFwrL 2-6;
RcvBQDwjqyGK8ba2 2, 4-7; RfTKQrhNXbMaL63W 1-2; RjcdWYXNLZPKvbJC 4-46; RkBZ4v3N1jyPLDFA 1-6; Rkx2G4MnL3K9NgbB 138 fights
from 6 to 152; RrWqjc1kdMhm24Az 31-51, 53-62, 64-75, 77-85; RtDB3yCnzpqgmQdG 1-2; RwQJ7PY8qc962Df1 32; RwTqBY8aAWr4ZhHv
4-11, 13-14, 16-19, 21-26, 30-41; T92NqcgBXaZrKvCm 1-5; TFARWN4Pc1JzGwZx 1-2; TKcDfnHxXN1RdWqj 2-13, 15, 17-43;
TQkV4WByzMKXn9LJ 1-25, 27-41, 43-45; TW89DBVmaGPpH1qn 1-12, 14-21, 23-34; TXJYbgZAVFaxKRvw 7-42, 44-58; TXPtrbV2Y9ZWHLvM
1-13; Ta4fLJj32kWzmXgw 1-29; Tg2zJMAW1Lrf4VQx 2-3; TgjQGW4NHzaDFZmb 2; ThPXZNnc6rBLdbKQ 8-27, 29-36, 38-40, 42-44,
46-59; TjHvzpa62dMbP3Q4 4-52, 54, 56-58; TjaBzQfq8P2VdrC9 3-8; TndRkm9YK7XpjP1B 1-18; Tpc1ZkmdXr8FqawA 4-5, 7-36;
V3qTK2XjgLaAm6kw 42-52; V8CWdb79mMRDLB3t 1-4; VBmvNhRDFpWjfPtM 7-9; VCxjkrnMGvBhHYma 4-12; VGPA46grJMw9fhbF 5-26;
VHcK8Y9DLNzfypnh 1-12; VLz78BfZyWa3Cxr2 1-9; VNrFbmHCRTpkxZW1 1-11; VT4pwPGxKFZmnkfa 8-14; VTGmWXnbAK9Q1jHp 2-16, 18,
20-27, 29-32; VfpmtQk9c1jwFPZh 2-23; VgczmkvDf9QGNX8B 1-11; VhcWMb9Y14ZLaq8A 26-43, 46-58, 60-73; Vj9dHXz1kDBWA8m4 1-8,
10-16; VkLX4CZnc68R2Gb1 1-13; VmMJjZpB2tqDbCQ6 1-10; VwC7K3aq4YzmMjQR 1-7; VwFH9tabJM41D3g2 1-2; Vy7gftxMDpBcWhZA 1-4,
6-21, 23-26, 28-29; W2yAwDjxHmqKYvrt 1-46; W3vrMfVBzat8N4XC 43-50, 52-57, 59-81; W7c3F8aZ4HCPfx1V 1, 3; WAfGpZkCv8QhKJYa
1-38; WAkGNjrPtxYhqyFv 1-10; WBnZxPyaq9rpwX18 1, 3-20, 22-27, 29-37, 39-54; WBvXwpxMZGfg4mCj 1-3; WCBy6aYMzA4GPnFQ 2-5;
WCJfxgnm1vVkXM4r 13-18, 20-48, 50-64, 66-69; WGbpC3Qz84JPa7jN 1; WLpth4a1KwbjNB3f 32-74; WQJxZbhf8rFBv4t2 3-40;
Wa7fGgc4nTmjHRVM 1-24; WhGHTVv4yfXRZc9K 1, 3-4; WpwxrdM1aGXF6P8q 4-33; WqfyDhVHxT93Q7Pt 9-31; WvG3x1jAzndwQyqC 1-17;
X3v8V14wrnzdGyFA 1; XCRAJ3rfFwHmNYtz 12-39; XFCacxY6QRkzntTw 10-15, 17-34; XFckDpbV2LB8dQzy 15-55; XHNCy4Kn3b8hYfrj 1-4;
XMCPG2V3vcWBHxRN 2-12; XPa9KbVjnHpFzqgv 1-48; XQDYTCwN8JkqgVWa 1, 3-5; XWbYtZ6mTHND2G3P 1-3; XWmZRFH2NMK4aQ6Y 1-20,
22-40; XZDRrA8CapYHf7v1 51-52, 54-57, 60, 62-87; XaCWt1nKhjrH8ZBD 1-13; XgLF4nf279qdDNbx 1-3; XgjJymYx6Fw3r7zH 40-51;
XhdywYgf8b1LMp24 2-6; XrpxL4B8mPTWQkFK 1-4; XvjpYan3qxF9WRgz 1-9; Xzxwq9AhBHLpPMyD 1-2, 4, 6-42; Y3Wbf6zy78GcTPwv 2-9;
Y42hyZvzr6qW9Hwf 2-16; Y4dPFkq3xjQwmL8R 1-11; Y74AgtbrWTvyNHQk 1-22; Y84VqrtmGyA2Ww9Q 1-19; Y9ZGyCL6Axa1DTKw 1-6, 8-16,
18-28; YBKtZ29PJdyw7rvW 1-7; YGJ7Kv4m2gXHQrBf 1-25; YKNhMnvZaJc6WDAk 14-15, 17-22, 24-32; YKW8A9BCPcLMkyTZ 1-28;
YLMWaXG7A3984g6f 2-5; YLrzygKNBV1c2F8C 1-4; YLthdnw12Vb4gvGR 9-16; YLtqfA8mbC2V6gNy 1-2; YN9J6b8qQk1KZawj 5-6, 8, 10-20,
22-24; YNFycvDZzaVPRfTJ 1-2, 4-5, 7-15, 17-21; YQCKJVP3d9GagMAf 2-4; YWPhxAy4gvMLcnrw 1-8; YayJMw7X92RGqBHT 1-7, 9-10,
12-14, 16-26, 29-41; YbFknm1Rhtvc76Nr 1-13, 15-29; Yg2NAJRtQhfTz7j1 24-35; YkzAVG1bJ4MDdg8h 2-3, 5; Ym2zZCM76DQqphJn
1-7; YmDQRkyM1AbLrTfj 2-5; YmTFGMK1dg7XBz32 1-2; Yq67b1KDRtWngmQ9 1-2, 4; Yw2g3dnFKcVvCRk8 5-18, 20-24; YwJVCfGj3hnFpRy1
1-4; Yx8kp1gBjX4mwcRP 8-40, 42-54, 56-98; Z1bGFxm7Pnq2Mdh3 1-2; Z2chqzgvNbFKYRD4 5-44; Z6K7m9FDbJCrBhpd 1-2;
ZNDRxkBWhyL8VY1A 16-24; ZRBV9yATwxar8Dd2 2-4; ZV9NHvY6Mf4tkGhD 5-20; ZXmwjbFfx7d1aq9z 1-7; ZaAcHgRv41frqVzT 20-36, 40,
42, 44-55; ZaHJXbKA7W8yrwPd 28-44, 46; ZaPqVJn1bQ894pxT 1-3, 5-17, 19-52; ZdTAmcKBayvQ2Yw7 1-3, 6-18; Zg9x1y3dchADqMjR
3, 5-7, 9-22; Zh9LTdGmgbW1BXw3 3-4; ZjLdqM9BDgTRNWx3 14-45, 47-56, 60, 62-72, 74-76, 78, 80-83, 85; ZjvFQgWJwanf3L2X
5-27; ZqNzxt9BaW2V6rKP 1-30, 32-58; ZqtpzHLbAQKWMcwN 1-5; ZxGp3QN1qj4PX62c 2-6; a1ZGpngJX3DBVPNM 3-4; a3AnWzH8yvrftYBN
1-8; aFJV3TvHpWLyP4rB 5, 7-29; aGAjdpw4gkvDBWKh 1-4; aH1W2pBw7cGdRVvj 1-4; aNd1ZKjt4YpcVyv7 6-9, 11-62; aPjh4xwB2cDgTLCb
2-11; aPpzGKnyB72x9fYc 1-4; akbvGwcL21ZAhCjf 2; akfCQbA17HcmNMTn 3-9; am7LGQqT3c6npD4P 2-3; apNB26JmYPyhFWjH 1-37,
39-89; apcNj7QY8tPhLw2B 13, 15; awFbKGZRxBLPn8jH 5-33, 35-55, 58-60; axF4GP8LYtk3DKcf 2-5, 7-18, 20-22; axKdk9ZzXWH3wthb
1-2; b1z7MgQY6KB3hG94 1-2; b2c16WdMLCP8Tqak 2; b96QyvNAWYXwzFK8 4-5, 7, 9-28, 30-35; bB8wkXy3G6mxnL4p 7-12;
bChMzXKrvHVBnZPJ 2-8, 10-17, 19-20, 23, 25-30, 32-35, 37-40, 42-48; bDYzrZB1RPWct8HT 1, 3; bF6pjmfaGNMnPgHc 1-5;
bGTptRMWJyg4N7HQ 1-11; bGq3mN7JgCDzcyMZ 1, 3-5; bKGM2kLrYBZnx4dh 1-80, 82-113; bMVJtkRrhZpYfa8d 2-3; bTNXKRBGcdQHVWaL
1-10; bTyvJLmDH1MxaY8j 2-3; bVKJvRxNfc3LkTQ1 2-4; bVPnMhQFvmjpd9wD 12-20, 22-30, 32-74; bWH41fw8CDQAch3K 6-7;
bdq9MakTpZ3K76fA 1-52; bf1C6RKrVM7TJqhg 1-2; bfJaHXdPj6tqT87v 1-31; bhZd8fwTt3yPnz74 7-47; bptfrGvcgPdWL147 5-19, 21-40,
42-45, 47-49; bt74WwCDTVPkj1g9 2-5; bxMRd1XNcAKLDgyn 1-24, 26-38, 40-45; byvnpga9tMq3BfX6 1; c18YvwR3bQf6CykX 1-2, 4-6;
c2pg17TAXmaPC4WV 1, 3; c6KRy3W4hAYdG7mZ 1-10, 12-17, 19-24; c8H6BNdtAxCDnvTF 5-7; cAy84TxZktvhKLPB 7-10;
cCnLHNrQTWqPMvRK 2-4; cD6JqWvBhk19xL3r 1-2; cRQ2bmL4rfV9jqaK 1-7, 9-15; cYWnBwGh1jyPpr7v 1-2; cbTt1zxajFfNVPDA 1-4;
cbaF9ZxDRBQVdXWN 1-26; cf9LwRYktpgvZdH8 4-6; ch87CPWVqaxZYfz3 3, 6-17; cjGwa2nJHNFLfdmb 13-52, 54-59; cq8RpXDxwhtTW2PF
1-2; cyaKmJXhnTqZW6rL 1637 fights from 635 to 2321; czPHf8XJRwyWBtMb 14-28; dRHaY1PKrZn4z3mp 6-7; dV9zwj7TgBPfXMJ8
12-66, 68-85; dZGRQtba7CNM9k3J 1-7; dZrvCbxhJD1YGnHB 1-20; daT4FcQgCYw2WBq6 1-2; dbHC8GPMjmJnLv6w 1-3; dfwCZkxJr84vRBYj
1; dnDg7j9kRw6WtbML 55-61, 63-69; dwTXVP2pcGDhy1gJ 8-35; dwa2J98Tq6WFkHbY 1-13, 15-21; dxZCXJvPLKAB3cnQ 1-2;
dzr1HL29byW6vJgV 4-9; f2mhta48CHn67GQv 5-15, 17-22; f9Fnvhzx2XdapwjZ 1-19; fCP4gAhDLrt28wW6 16, 18-44, 46-61;
fMPL97aCA1ngvKQk 16-20; fMrn8D1GwgYymXdL 1-15; fPzjcAxWtgHyK4YQ 1-11; fRTNJb781KrnYmjH 2-12, 14-16; faFVrqWx2dwzk7AN
2-37; fbCDkHxVaJNnK6rj 20; fd3wPtTgQmV2KBDF 1-2, 4-30; fjPTxNBrbkJ6v3Q1 14-48; fpDK9xP6djmzF1bN 1-4, 6-33, 35, 37;
g6Jk7qHhpFrGtCf3 4, 6-25, 27-47; g7ZWhALb3rT6ctfq 1-19; g8nkGxV9CHafzRyq 1-6, 8-14; gBDMLv8J1K7nqkpd 3-25, 27-70, 72-76,
78-81, 83-302, 304-317; gBvkpC7D8cRwF9yx 2-10; gFnZNhfJvGmXVBcx 1; gH1dXhx82VAbBQDk 1-14; gHjaWn2pCzLrvB14 1;
gKJ4QjZNbthv1r26 7-24; gMWZY1JvQTw9k6XA 15-33, 35-62, 64-88; gRrPYMv7waz4jQKb 1-3; gacHv6MtdjQq4wGP 11-13;
gbGpK6hx7Xq2rVdn 1, 4-8, 11-13, 15-17, 19-21, 23-34; gkNaZLPnjB7M4mqd 1-4, 6-7, 9-23; gnP16tJQqhpAaZ8j 7-24;
gw61RyzFfdArxvhW 1, 3-9, 12-15; gw8fpa1YVkv4WP32 1, 3; gxYkDbGTaB78pVPn 1, 3-23; h1VNvd4f36BpjQmR 1-15, 17-22, 24-33;
h2fz6jDRBbtxcZTk 1-4, 6-12, 14-18, 20-34; h46ycT7FNdRxjP2p 1-4; h7fvmbPQHGVgTwCj 1, 3-11; h9txYKraHwfn26MB 2-9;
hGb327PxKAYdQW8D 1-10; hL36CjzbZGQcr7MW 1-12; hTfJDPcK1j6QAgpX 1-20, 22-30; hW9cwq6QmxRBJ7TK 1-4; hWG1cD4L3JNrFZwM 1-15;
hYZGyv2Bkm8xjHWL 1-2; hYv34dpLa7AtxnBb 4-30; haDLkyJGrm9vqdQf 2-4; hdLab1JPV742N3RQ 11-16; hgmcV2xfkQFbWMN8 1-3;
hkTQL31AzrD4tnNq 15-51; hmTAM6Q8qF7Nr2cg 13-24; hnZqDRzfyXtvPkw1 1-13; htdbVWkmNancD3qv 1-18; hwLAavdWX92T67bm 1-12;
hy3mwRF9GAcfzJ4P 1-2; j2GWDLaZw63n9Xvg 2, 4-6, 8-19; j2Tx7ZGWhaDgtzVK 2-5; j3JCBKG1ZQzP4q6V 1-2; j8Gz2whkvyXtLZ9p 1-2;
jF1nQcPvpmD6dyJt 1-7; jFHJRQrPtW42BAZ9 1; jJD6xy2QzFtawRpZ 1-3, 5-23, 25-36; jJGhbrtcqMPNHznQ 4-10, 12-16;
jKYD6FWBR4Mx9CTA 1-44, 46-54; jLgx4FdBJm7XVDqy 1-5, 7-9, 11-19; jMtHLRQJn9whDd7p 1-12; jNxBC7zK6bh9Qykv 2-25;
jRfWb2qM6prCTDPy 4-17; jTX2kZ1K7gzt3dcL 1-7; jTdGXA7KYBMnhZCq 5-6; jTmX9Dg4FCNWyd7q 1-21; jXTVfy3ApWKPYwDG 1-22;
jc2kpDnPKxQAYJqZ 2-17, 19-43, 45-58; jdrpwKPZAh6TYqy2 6-38, 40; jhdWzCacNDp4xrYb 1-35; jkdhPY2JQwA1CG6L 1-66, 68-69;
jq2WJ4PBy6FGAXgV 1-2, 4-15, 17-28, 30-32; jrTKDZcxNBvtdAP6 1-12, 14-20, 22; jxhKtaMVncyPrqFf 1, 3-27, 29-35;
jyc42dzkJDxgNqaB 13-25; k12z7AdtHvrNga4K 1-2; k2WAQzCg4D31jHY7 2; k4K3LG9jNv1YhJmb 1-5; k6aMb43VT9ACzQ1v 297 fights from
3 to 319; k8jfHmG1dVYNvxwh 1-9; k8wLc3FA7nRrbYyz 1-34; kJrF19MvRbwDTYtG 1-8, 10-27, 29-39, 41-54; kKnRGh31LD9QYJFz 1-16;
kLFwtfGYXp2yC3rK 8-9; kNDzgqdc4nQB9vpA 1; kPRVnhwvyWaHbm3j 1-12; kT1PNbfgAKvY84rz 1; kTqZMVcnDKtm7YFC 2, 4-5, 7-9;
kaPpXgt1bWJBr4z2 1-3; kjTL7Gv9zVNDPwAX 54 fights from 2 to 63; kqgpT8J2hK9vHCxM 2-6; kwApyXnbvBR7QjCY 10-14, 16-40, 42;
m3R9WqwtPKZ4NVdp 1, 3, 5-18, 20-24; m9c8Ghy23qbt1fCF 2-3; mDfBWP3bv1HtzChw 17, 19, 21, 23-25; mDtg7CTxPqhKzGvQ 1;
mL3P26cHxKZGF1fC 1-7, 9-13; mLvFHr346ab2nT9c 1-8; mQHNjdZaFVDpn621 18-52; mRFwpbrzV3htjZy2 2-18; mRk9za7tNXA8Wd6g 2-8;
mX9K2GpRCyqzDhP8 1-4; mYT1dtFbhAMZBVW2 45-47, 49-53, 56-61, 63-69, 71-79; mdLA4DahbkyzZPRn 9; mfMP6xrvLZa1yJDb 1-11,
14-19, 21-22, 24-28, 30-33; mhbXcFqf9xTaA1NP 1-8; mhdWLyQDatKp6NqC 1-2, 4-14, 16-21, 23-32; mqwavGfrb27dBKz1 1-4;
mrvAt2CLnBqx8Q76 1-6; mtDZRqAF3dTa7hwX 1-2, 4-12, 14-22; mtZq8wxgLTAYR36j 1-38; mx3Ckba8RQKqf1V2 1-20; mx9fFpBZq6Ac4Nhg
14-67, 69; mzYrQXBx6Gy9b8KR 1-4; n4gLtJ3kPfb2VQw8 2-3; n6wmthBATdpVczfP 1-28; nJDNV6Md3bqpXZT9 1-3; nJZvaYCj2brRc7Fw
1-24; nLaDbq19dgpv4Hhf 2-3; nPdc8gt9GHT41fzM 4-51; nVCmdZjhgQM296T7 40-93; nVfZgvFbMyH26T4w 1-9; nWNyfB9zLvGad8xT 2-20,
22-48; nX1qbatTzGZ3CAwB 1, 3-7; nXgwzBPdj7qF8y29 1-13, 15-68; nYaPpvJbCTdZ9FGK 1-11; nZBfMADvjgVrWwz3 1, 3-31;
naBWZRr1JgfkC4jy 4-8; nd1FMWNDjY4xawqG 21-46, 48-56, 58-68; nhtYVjb7CAw9DvQR 1-20; nyAx3XNDVmYWGdrh 1-6;
p2Cjh8r1LXzkqAgM 39-74; p7n6YycZLtBGMx8N 1-5; pAhy2K8cnVMtkYbR 1-2; pGP8QxMzYZTt7VR1 3-8; pQxYvP8khVb7ZMwB 1-3;
pRrzgtMGjnmTNWqy 1-2, 4-8; padTLMjHv8bgy31Q 4-48; pdWJ6XyYAMrVaL1Q 54-60, 62-76, 78-86; pgN9QwMLYVfrqGbv 1-4;
pqGnM8tKz4JvQ3YV 2-14; prGRAQNfTdxFBk72 2-44; ptTk1cMFjxaAhnPK 1-10; pxXFGzB8KntT3qad 2-3; pxmt74XRjndqc9Z2 1-4;
q1ZDLydCMB2QP9jg 1-2; q6AdLM3jTaC7gnGf 1-7, 9-10, 12-58; q6dtFhGKBpTPxmLV 1; q9cYkDjhpaKNAGXx 6, 8-63; qCZwWn2pJ3zVGKkj
2; qHmnktRhjdPLMWCc 2-36, 38-46; qQtWPd7JyGcbKhfZ 17-85, 87-96; qRpxz8QC6htnV241 1-6; qVf8TkhNMxKCtvy4 1-21;
qVvZxP3gNp12KWyb 1-6; qWHrMjaLC13yYfwP 1-11; qXT3VBRhcPHYNdZC 1-17, 19-41; qbtZdThvBCXVcfAW 1-6; qdV7bgPBwtnGcRxQ 1, 3,
5-17; qfBM2NdADXntvzFY 1-22, 24-25; qm2nMQF9kXBHzYw8 1-6; qzY9wMPZ62bV38BH 2-6; r8kdCj6PyhGbHWmN 8-32; rFcnNYAD3tKzpyTB
1-6; rGBd64ZL9P7wmR1x 1-2; rLnMDmKtHGVQ7baN 2-3; rPpHYfq3tNnwJRMd 5-19; rXak6mZ9CpVMybP1 3-11; rYAcza4N7dntgJKW 40;
rZb96xV81pHchvKN 1-28, 30; rfvtaC13gNqRx4Az 1-3; rk6aK7xZ12H9VChF 1-21; rphdM14FbnTBaj3V 1-29; rwWyjVacYqFT4k67 3-39;
ry41NG3KdBnRzCAw 1-22; t3b8rm9h7CNXag26 1-9; t8c7fKBkMbar2AQP 2-3, 5-55; tGmMYvxQADVcbJRK 1-5; tHY4kdPzKpwBhyRr 1;
tHpACXRafZc4Vz7r 1-2; tN9FHpqPmJb6YX3K 6-12, 14-39; tNJhA7y3jx2pnFVG 1, 3-23, 25-33, 35-40, 42-53; tNRG3Jp8vF9fq2xT
1-19, 21-28; tNjpX1d9L4A8CJBw 2, 4; tPbh63Rc4J8xdv1Q 1-8; tQVkWwfY9TG1XHNz 1-16, 18-28, 30-33, 35-39, 41-43, 45-47,
50-55; tQw7hfVn3drK9zAg 1-27; tRgZfn7yCxXw3QM1 6-7, 9-58; tRj7da2vhnPmFXDM 1-3, 5-7; tab98nm76wpBdhxG 7-8;
td3BqWDf1r78YKnH 2-5; tdvFrCbm4pcAHXDG 17-18; tdvx1BbaYf6JPTQH 1-2; tf9jCYDHzayRNBZF 1-9, 12-23, 25-28; tfVvJR3aZFgz2CXn
2-3; tjPq8mMAYFwpfKy1 11-12; tmHdvqxYj1z28PFy 1-9; tpXZTLVFkd2BYx3q 1-14; tpZ1Aj7zh6cDnGBx 26-32; tyB3KvwkhqA9MJax 1;
v1Ga73m8Fnqkyx2d 2-11, 13-15; v1bPdgDtXypHncfN 1-4; v6Z1Hc9Mb8hYV2Kt 1-10; v8T2nBjK6AVxGD7m 1-14; v9zMwmJhdA4HQgn2 2-7;
vGJMahXtgTzFRmCQ 1-8, 10-14; vGPYMmW2haydbK8w 2-3; vGp9HFWy2ka1nzP6 1-3, 5-6, 8-12; vQKhT6YyVq7kPNmH 1; vYG8F6tbwynzAacN
1-29; vfBK4pHa9TtyG67w 1-3; vpqA1J427aKbXdfR 1-2; vrXpAHBgVMY1LZkT 4-14; vtrNpJGH6fAXmc1d 8-21; vtxXbaApHZk42FhC 1;
vyWAYhM3CFkRf12B 1-8; wAPd921GjWkZYbfq 47-76, 78-85; wAbTZ4cMa8t3NXH2 5-6; wAqP1FvVRgrTMWzZ 6-16; wCq9WYgbmvy68H1A 1-47;
wDkZ829XMYLnmKFc 1-10; wDxf1Z8tRWdBa3XM 1-19; wFPpBR3kVG2W4cxd 1; wPCkhjfdmMazV9gG 1-7; wV4hmpGgkPNZHKF2 1-15, 18-24;
wZ496zTLY3yM2aVR 1-7, 9-13, 15-29; wh1HxcRWNyVPgKaq 10-13; wpkhyHrJPqdfYTa6 34-35, 37-40; wrcJNqYah3BvnVmW 10-44;
wt2pD1mQkC697znH 7-21, 23-24, 27-55, 57-60; x29vrWkf6RQZzGhD 1-10; x6FmbGV74gKn38J1 1-5, 7-22, 24-56; xCM4K3rGVhA27PpZ
1, 3-12; xFD7cvCGjKpBhMnq 2-3; xGkz3D67KphYvaXg 1-10, 12-16; xWDkmwXKrRcdM7Jv 3-4; xWqJ64PbAMzwNdc8 7, 9-15, 17-21;
xYVML4AmD6jCXJrh 1-5; xbJBZj14NWCXrhAm 1-4; xfDKz9YWGndrV4qT 1-2; xgFj72n49bRqXBYV 1-7; xkJHt3fAbjrXG8ZN 1-12, 14-51;
xn2C1vzFTGdgAhHP 1-2, 4-16; xpbM16WYVktTz3mn 7-13, 15; xy2Va7jMb9P1vDcX 16-22, 24-30, 32-37, 39-42, 44-49, 51-52, 55,
57-61; xyGf9QY4dwT8JHMp 7-8; xyRtCfznYk8N1wa9 1-13, 15-21; xzgPHQXMkmByKdNw 4, 6-18; y2XQ6am8TtH1JdWN 1-3;
y6XMfJCKjv8x9dzg 11-20; y6cwd1HtDYNvKkX9 6; y96QdBx7JbMVDHw1 1-27; y9CQGhjDfXLq7nwM 1-30; yATbz1ha9JK4r8XP 5-24, 26-37;
yFGXLWVAKxw61gDP 1-8; yHpWNV2KXjk3TJYc 21-28; yJ641RrL3dqF2fAg 3-30, 32-41; yJx2WpNkaXGTP9jg 9-16; yLWbjcRANdFpmTJ7
6-30, 32-42; yPVkKpqtfJM27WFB 6-7; yRxghYCFdB1Pqn3V 1-6; yX3Vrmc1DzWJ4TwZ 3-16, 18-21, 23-41, 43-69; ya61L9CjgmMWAQTJ 1;
yjkxhWaLN1VCHZnc 6-7, 9-18; yn38TqKbFMXQDGdP 2-10; yr3jKhvR8LHd6Mwa 1-11; ytfD2rcR4Zp68ChH 7-13, 15-19; yvd6JgG3tkQDVw8b
1-6; yzR8wDpHYgF1MJqT 1-11; zANpjD2vRn7q8YH9 1-18; zGhMVZyjBd3Nta2R 1-8; zKgGQA6BqvcJtYZ9 1-8; zM4Dd8QKwBATnJR9 1-33,
35-38, 40-43, 45-50; zMTkNwHhjbBPCamf 1-45; zPNJYQCGWBm3b9ka 5; zRtFPvfgr8qDjkAc 1-9; zVAHZcQtTdbhMfLN 7-8;
zVmpR4aJYQZA2Nj6 1-40, 42-55; zYHV73MLDyFNvZKr 107-115, 117-122; zd4rcDQ7f2j1bJ3K 5-13; zjdwCLYxN42A8mqP 1-6;
zkrdPn3bVy6fAmcL 8-19; zrhqdyZA1XJY9cMn 1-37, 39-48, 50-59; zyF7WfbwGVCg68cH 6-8, 10-38, 40-41.

§Method's count of the 55 reports also reads these hits:

| Hits                                          | Procs / isolated hits | Wearers | Rate     | 95%, hits    | 95%, wearers | Margin    |
| --------------------------------------------- | --------------------- | ------- | -------- | ------------ | ------------ | --------- |
| Druid forms, on the form's speed              | 206 / 3471            | 6       | 2.83 PPM | 2.47 to 3.22 | 2.45 to 3.53 | ±0.70     |
| Wand Shoot, as a flat chance                  | 38 / 426              | 7       | 8.92%    | 6.57 to 12.0 | 7.09 to 11.1 | ±3.09 pts |
| Periodic ticks                                | 0 / 1307              | 36      | 0%       | 0 to 0.29    |              | +0.29 pts |
| Damage shields (Thorns, auras, shield spikes) | 0 / 379               | 29      | 0%       | 0 to 1.00    |              | +1.00 pts |

Wand Shoot spans too few speeds to tell a rate per minute from a flat chance.

## Auto Shot and haste

Hunters shot faster than their bow's speed. Three in four Auto Shots came 10 to 50% faster. An unbroken string is a
run of Auto Shots each 0.5 to 1.15 times the bow's speed after the one before. Over 2,415 Auto Shots fired in such
strings, three models fit equally well, within 0.2 of each other in log-likelihood:

- A rate on the bow's speed: 2.54 PPM, 95% 2.27 to 2.82.
- A rate on the hasted interval: 3.06 PPM, 95% 2.74 to 3.40.
- A flat 12.1% chance.

Most wearers shoot a 2.8 s bow, so the speeds span too little to tell them apart.

| Bow speed over interval | Shots | Procs | Chance | 95%          |
| ----------------------- | ----- | ----- | ------ | ------------ |
| below 1.10              | 405   | 61    | 15.06% | 11.9 to 18.9 |
| 1.10 to 1.25            | 1023  | 125   | 12.22% | 10.4 to 14.4 |
| 1.25 to 1.50            | 792   | 81    | 10.23% | 8.3 to 12.5  |
| 1.50 and above          | 195   | 26    | 13.33% | 9.3 to 18.8  |

## Damage

Ancient Power crits at the wearer's own rate: 12.4% over all procs, from 5.5% for warriors to 16.2% for druids. 2.7% of
procs miss or are resisted. The median hit per class runs from 70 to 81, against the row's 69 to 81. A mage's median
(77) sits inside the row's range, as a warrior's (70) does. So spell power adds nothing.

## Count of the 2026-11-10 to 2026-12-10 reports

- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3003), the 915 reports and fights §Rates lists, from
  every wearer stream on disk for the tablet
- Game build: 1.60.1.70888 (the 2026-11-10 report possibly 1.60.1.70862) to 1.60.1.71346 by report date (70888 from
  2026-11-10 15:11 UTC in the US and 2026-11-11 02:19 UTC in the EU, 70938 from 2026-11-13 01:36 UTC, 70959 from
  2026-11-17 15:19 UTC, 71037 from 2026-11-20 18:23 UTC, 71091 from 2026-11-24 15:21 UTC in the US and 2026-11-25 02:19
  UTC in the EU, 71139 from 2026-11-25 19:14 UTC, 71309 from 2026-12-05 00:57 UTC, 71346 from 2026-12-09 00:58 UTC); the
  hotfix each player ran is not recorded
- Date: 2026-11-10 to 2026-12-10
- Pull request: #1509

The count is EV-0183 §Method, run on the tablet with `analyze.py` version 21. Version 21 takes the hand of a dual
wielder's Whirlwind hit from its spell id.
