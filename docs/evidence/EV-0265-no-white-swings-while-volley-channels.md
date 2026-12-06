# EV-0265: No white melee swings while Volley channels

- Claim: a hunter swings no white melee attack while Volley channels; the swings start again once the channel ends.
- Sources: Warcraft Logs (forever.warcraftlogs.com), the 40 reports in the table, every fight in them where the
  hunter channeled Volley
- Game build: 1.60.1, the build live on each report's date (1.60.1.71139 on 2026-12-04); the hotfix each player ran is
  not recorded
- Date: 2026-11-11 to 2026-12-04
- Pull request: #1419

A channel starts at the hunter's Volley cast. The channel ends at the last Volley damage event within 7 s of the cast,
where the channel ran out or was cut short. A swing is any Melee event of the hunter, from either hand and with any
outcome.

When both of these are true, count the channel:

- The hunter swung in the window of the same length just before the cast. That swing shows the hunter stood in melee
  when the channel began.
- No other Volley cast of the hunter falls within 7 s of the cast.

Compare each counted channel's swings with the swings in the windows of the same length before and after the channel.
The 40 reports are the hunter reports with the most counted channels, out of those fetched up to 2026-12-04.

| Report           | Date       | Channels | Channel s | Swings before | Swings during | Swings after |
| ---------------- | ---------- | -------: | --------: | ------------: | ------------: | -----------: |
| QPxz6Mw13rpdGybD | 2026-11-23 |       50 |       246 |           164 |             0 |          125 |
| jYbkKrGZA38LnThz | 2026-11-20 |       49 |       202 |           110 |             0 |           70 |
| vyna9XkWc2GpD1rV | 2026-11-20 |       45 |       175 |           117 |             0 |           98 |
| gBDMLv8J1K7nqkpd | 2026-11-11 |       45 |       219 |            47 |             0 |           10 |
| 4Jyxhd3YkT9ABa2q | 2026-11-24 |       42 |       212 |            43 |             0 |           18 |
| qkctgyRMaFxXVnmz | 2026-11-19 |       42 |       166 |           113 |             0 |           93 |
| 7fy93LdcwQhvF2gP | 2026-11-15 |       42 |       170 |           100 |             0 |           63 |
| BjyVTt6wG4YamQvd | 2026-11-26 |       35 |       165 |           161 |             0 |          128 |
| wz46qKkG19hmBY8T | 2026-11-26 |       34 |       194 |            52 |             0 |           41 |
| dZkY4NtKAJCDgTrM | 2026-11-19 |       34 |       177 |            83 |             0 |           84 |
| T8JKMZh1WwyazjHY | 2026-11-18 |       34 |       139 |           110 |             1 |          103 |
| q38PjpNH9WmL6zCd | 2026-11-17 |       34 |       167 |            93 |             0 |           67 |
| P6GLNM3n27dtcYJD | 2026-11-16 |       33 |       145 |           102 |             0 |           70 |
| QRCgnhck3KVq6vBT | 2026-11-15 |       32 |       157 |           126 |             0 |           85 |
| QHXdBJRj2GPpC3n1 | 2026-11-14 |       32 |       133 |            66 |             0 |           35 |
| hxp4F8HyNrQnBG6g | 2026-11-24 |       31 |       154 |            31 |             0 |           13 |
| 97wxhXLvAaGKYz18 | 2026-11-24 |       30 |       139 |            30 |             0 |           12 |
| Pr6vfwKL713bYZHC | 2026-11-19 |       30 |       123 |           118 |             0 |           77 |
| VjrAGFkTvNy2W98B | 2026-11-15 |       30 |       137 |            31 |             0 |            6 |
| z6LMfrpbwhyVCAJK | 2026-11-14 |       30 |       148 |            30 |             0 |            8 |
| y41acAtRrmbTpCM6 | 2026-12-04 |       29 |       150 |           122 |             0 |          141 |
| 9TtNqcjaBvHFYQ61 | 2026-11-21 |       29 |       125 |            85 |             0 |           48 |
| RHgxPaQbVWjDTc4K | 2026-11-17 |       29 |       126 |            66 |             0 |           63 |
| 9AKatWHpNxnkhBQC | 2026-11-24 |       28 |       123 |            99 |             0 |           62 |
| FV7tAyzm8Y3Kh6rn | 2026-11-18 |       28 |       144 |            33 |             0 |           27 |
| kARmvTGg7V1W9J4X | 2026-11-26 |       27 |       122 |            91 |             0 |           66 |
| qrwtb1GNA8W7L6Xm | 2026-11-14 |       27 |       103 |            54 |             0 |           42 |
| BFm724ahJxPNZDVv | 2026-11-25 |       26 |       114 |            31 |             0 |            7 |
| mpx92zHCYLnTKfAv | 2026-11-24 |       26 |       123 |            83 |             0 |           34 |
| CtMF9BgnAmWkTbfd | 2026-11-15 |       26 |       123 |            42 |             0 |           20 |
| pW8CdNZtPrbQfqGV | 2026-11-26 |       25 |       117 |            52 |             0 |           45 |
| PvTg8dk24FwzX1hZ | 2026-11-24 |       25 |       101 |            75 |             0 |           32 |
| 4nkW7JDxV12waMfr | 2026-11-14 |       25 |       110 |            78 |             0 |           51 |
| nDNT9zhcQ8trJbwf | 2026-11-14 |       25 |       110 |            78 |             0 |           51 |
| 6PN8t7yDdwrVncJb | 2026-11-24 |       24 |       115 |            78 |             0 |           54 |
| TfQNdmGZHnx6aLrb | 2026-11-21 |       24 |       104 |            69 |             0 |           50 |
| rjMPpLXcgH31NCWa | 2026-11-25 |       23 |       117 |            76 |             0 |           74 |
| xN8bgQ7Gtf4p2dA9 | 2026-11-25 |       23 |       105 |            26 |             0 |           11 |
| mDfBWP3bv1HtzChw | 2026-11-22 |       23 |        97 |            51 |             0 |           34 |
| 63xFBybH7AqDKwzt | 2026-11-21 |       23 |       108 |            26 |             0 |           10 |
| **All 40**       |            | **1249** |  **5709** |      **3042** |         **1** |     **2128** |

The one swing counted during a channel has the same time stamp as the cast.
