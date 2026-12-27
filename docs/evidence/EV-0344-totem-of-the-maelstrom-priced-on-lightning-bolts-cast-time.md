# EV-0344: Totem of the Maelstrom priced on Lightning Bolt's cast time

- Claim: with Totem of the Maelstrom 272432, a landed Lightning Bolt grants a Maelstrom Weapon stack at half the talent's
  procs per minute, 5 at 5/5, priced on the bolt's own cast time, an instant bolt on 1.5 s, and never on weapon speed.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), the stored streams of the totem's
  wearers, 477 reports, listed below
- Game build: 1.60.1.71139 to 1.60.1.71619 by report start, as EV-0136 dates them. The reports are other players', so
  the hotfix each player ran is not recorded. The 16 December class tuning (push 115073) falls inside the window
- Date: 2026-11-30 23:31 to 2026-12-27 04:19 UTC
- Pull request: not opened yet

- Item: Totem of the Maelstrom 272432, equip 1291078, "Your Lightning Bolt ability can now also trigger the Maelstrom
  Weapon talent, but with a 50% reduced chance". The talent 408498 states 2 procs per minute a rank, priced on weapon
  speed. The buff is 408505.

## Method

1. Take the fights whose gear lists the totem, from every wearer stream on disk. Count an event that two overlapping
   fights repeat once.
2. Take each landed Lightning Bolt with no other damage event of the shaman within 250 ms either side. Leave out ticks,
   the overload 408477 and the item bolt 19874.
3. Count a proc when 408505 is applied, stacked or refreshed on the shaman from 5 ms before to 100 ms after the bolt
   lands. Of the 7,038 gains in the 150 ms after a bolt with nothing else within 400 ms, 7,024 log in the first 75 ms.
4. Take the cast time from the bolt's `begincast` to its `cast`. Under 50 ms is an instant.
5. Read the talent's rate from each shaman's lone landed white swings. Keep the shamans at 8.5 procs per minute or
   more, which 5/5 gives.
6. Leave out each run, one shaman in one report, with 30 or more hardcasts. In several of them no hardcast procs while
   the instants do. The gear is listed once a fight, so a totem swapped out for the hardcasts does not show.
7. Take the interval from draws that resample the shamans.

The scripts are `bolts.py` and `rates2.py` in `requests/forever-totem-storm-1227` in the log parser's folder.

## Results

396 shamans in 506 runs. Their lone white swings read 9.94 [9.88, 10.01] procs per minute, 87,455 procs on 149,947
swings.

| Cast time     |   Mean |  Procs / bolts | Chance [95%]       | PPM on the cast time [95%] |
| ------------- | -----: | -------------: | ------------------ | -------------------------- |
| Instant       |      - | 6,275 / 50,322 | 12.5% [12.1, 12.8] | 4.99 [4.84, 5.13] on 1.5 s |
| Under 0.5 s   | 0.47 s |       25 / 733 | 3.4% [2.0, 5.1]    | 4.40 [2.58, 6.55]          |
| 0.5 to 1.0 s  | 0.58 s |       45 / 933 | 4.8% [3.2, 6.7]    | 4.97 [3.28, 6.86]          |
| 1.0 to 1.5 s  | 1.19 s |       29 / 252 | 11.5% [7.3, 15.8]  | 5.81 [3.67, 8.05]          |
| 1.5 to 2.0 s  | 1.74 s |       28 / 179 | 15.6% [9.2, 22.4]  | 5.39 [3.16, 7.72]          |
| 2.0 to 2.4 s  | 2.07 s |        18 / 77 | 23.4% [12.7, 33.7] | 6.78 [3.68, 9.69]          |
| 2.4 s or more | 2.51 s |       63 / 369 | 17.1% [12.7, 21.8] | 4.07 [3.02, 5.19]          |
| All           |      - | 6,484 / 52,866 | 12.3%              | 4.98 [4.84, 5.12]          |

| Main hand speed | Instant bolts with a proc | Chance [95%]       |
| --------------: | ------------------------: | ------------------ |
|           2.0 s |                 124 / 918 | 13.5% [11.3, 15.2] |
|           2.7 s |                  94 / 805 | 11.7% [9.5, 11.9]  |
|           3.1 s |                  91 / 680 | 13.4% [11.0, 15.3] |
|           3.3 s |               332 / 2,533 | 13.1% [11.1, 14.8] |
|           3.5 s |               522 / 4,725 | 11.0% [9.9, 12.4]  |
|           3.6 s |            3,517 / 27,809 | 12.6% [12.2, 13.1] |
|           3.7 s |               962 / 7,709 | 12.5% [11.5, 13.5] |
|           4.0 s |               431 / 3,552 | 12.1% [11.1, 13.3] |

- Rate: 4.98 procs per minute is half of the talent's 10.
- Weapon speed: it does not change the chance. The cast time fits every bolt better by 106.9 in log-likelihood.
- Short hardcasts: they roll on their own cast time. A floor of 1.5 s fits the 2,544 hardcasts worse by 28.4 in
  log-likelihood.
- Haste: the cast times are as logged, so cast speed is in them. The count does not price a bolt on its unhasted time.
- Runs with 30 or more hardcasts: with them in, the instants of 533 shamans read 12.0% [11.7, 12.4] (7,026 of 58,430).

Reports: 16nHmyqk8NJWA9VB; 1DFYPNpHwxV6btd2; 1JhBx4cQMgAFR7GX; 1JykhnDp7d8KYB9F; 1LYFMdQghG3j84kC; 1N6apHVXGzgJTRqv;
1PXtg8Qf4wnaKTDF; 1axgyPCYRDjHtLpK; 1vB9WrR2zhckaYpy; 1vYZB2qGkdAcNXLF; 24ZcRDM17tgWJjLK; 28WLRFVkzpawKHTn;
2CLg7ZBxPNdrVMw3; 2FNQ1hG4XBa6Rvzj; 2Hj3F7wnKkqtxC1g; 2JDPgmZCfYQjV9yB; 2K4JTPfq9RhgQbFm; 2KjahcAkCbWBqrDR;
2LkC1t79VyGB6qYh; 2TnprmwzbWLBDjgq; 2VyR17GdTPMAX8vJ; 2W6dqGvRH8hytVCK; 2XNHjRfTyJFtPawD; 2jHnqBDkTPQGYyZt;
2kHxZtXM8qAyWGfY; 2r93zCbBtVfPhkyN; 2x4Zhk8nRfFyCVa6; 3PZ6rRWtbDQqkNF2; 3Qw2Ha9yACdkPLrV; 3VdthR46XCx1bFQ8;
3XnFaKfNhAGbk9QT; 3XyCjhPxmFrLz2Wn; 3bn6YVPG2cQWZt9k; 3dmnQZcrV6Wqwxz8; 3q4XLvwh1V2KWTPJ; 3wxGCjcf6ZnyJMvW;
3yQg8wAMvcRFjra4; 47NvaKxzFbrV6Y9C; 4H1C9tf8RWjawBJM; 4VKAwxJPBzGjbt2h; 4Vcb9kB2vLrZPxzM; 4qM8T7B9brdG2WJR;
4tVzD982mpgLdRPZ; 64Ay9XnWq3wT8hNY; 698WXhxvYwFcKZTL; 6AxHZgatp3bWwTBN; 6JaKfwTn1yQV38Av; 6XKNhHQPW7ngcTyB;
6gZN72cBkhQKv9pA; 6nTPRbyjpXhC3rDk; 6wF1YPGXvctdyTbz; 6ztn3PNmaC1q8hkK; 73YjzWXTGB6dNqgD; 78Ry9JFzGD64kHZh;
7CTmRQjABq4YaMPH; 7FRgMQ28YcdzV9Zh; 7G9znF3aPZdA8YQv; 7QGPzAwnCVZF9mjq; 7cgCMtd3pZqzTHhK; 7hAH4M3PtZWz96NG;
7qXWNQbCzaHPkpm1; 7wRLCqFcgQTApy2X; 8BZkNtfdKY7nc61T; 8CHWrnVwGfPhQYbx; 8Nm3zvF6fLVtGBrP; 8QBDR6HZh41qyLVN;
8TP9RvD1qYfBgy62; 8WtrKnZAXTwdFR6f; 8ZWjCDHtbc3Vqm2M; 8kHv61CjVXrJFGTL; 8pdVXFk7bRWh4ZAY; 8wgDvRb3xZX7QrTP;
8zfGr1RNLwap6Wqc; 93kf6D7LrmpRjgwJ; 96jqFDgdwaYPQA71; 9FtZXTLvzmqYajVp; 9X3ywLCb8RGVMgmY; 9dPc4rbGgW8zN6xJ;
9hwBbnQ3mc2zxJLW; 9vPYmnR3zHaKy4p1; A42CYGPxtHkfRWgB; A9ybBfZzvwM4P76j; AFywvZf8raPbgCkj; AJxQNnaCPwjb2yDz;
AKz1frvRtLVbCHYZ; ARHcyhwbx974rQZ1; AVKpTzCHZXg29QYD; AXaRkNT3VYgZPKWJ; AZ2Vh8njmXcwkbY4; AnBNT7ry1mXFzxhk;
Ax7pCG2nZa9RmhrX; B6FRa9mAxyZVcjwH; B8mjChTny6FxQtNc; BHTyPMzvtG4NkWD3; BRMJAFnNXWL6HT8z; BqzNgjXTcHn1tP8k;
BrvJkaLAKQ64zmPn; C2MFrJtDKPymhYvN; C4TRbJFtmgd1A2f7; C4dw962QyxT8Kbqh; C8kgn6F4jJ3TwNhD; CJmFN9qjP7BaRMr6;
CKWFZjH27zxNY1cb; CPcHwZQ4YtGJ2kBn; CWLpyVYjmg9cZrA6; CatThWxXbfywAqkR; CngPjGacNrKb8hfv; CyQnK41RTg3m8Jf6;
D2A6MpCP73aBYrwF; D6BzAM7aGPnrbYXp; DNLTKatmHzxVPw7c; DT1zgrM8pJByXZNt; DWVJrQPmvaXnGgkM; Dg3jnQGxAm1976hc;
DqJwa12CrLAGKfnt; DrLRfwdKJW2hZpg3; F8MqHnY1AxD9k72N; F8g7bwXRt9jCMN1h; FBVtCR36yxKLgZPH; FHG1z9bxyvKdtNTq;
FHmpMZ7NVQL8anPf; FNjbRAVy9paY6M8r; FTrAbjWwfkz6C1R8; FYZHMQP1gWAT6ydq; Fcn39ZD7GmqACfRK; FhgHZC9GyWKLA1P4;
FtzYAnTmLxC1wyKv; FyMv1nmkYt8phx2L; Fyj7wDWbgpRcP8xf; GBy2RdvFxtpKLhwT; GDCjtwqpdBcTXWVk; GTrBhFJALx7D63pd;
Gdg4wbTACWLDnqBy; Gm7njv9PTLrAqcJ3; Gn6BQJzjfV2FCpyW; H3KDW1jpyvTM9RzN; HDTPgydw7Q13bpCZ; HF2YnNCBJ7XqpyRz;
HMAv4TfNbQ3GrFXq; HQ4zJKtvXab2fhck; HnLbaTJBmQ91A4qh; HwfcF7N9jP6zRVpr; HyaG3z7Qbf8PdrcB; Hz7K3J9GbPhwMqmL;
J2aWNjR7h6f4QM1t; J2n97ahRt4fF6mwX; JAk3R7gYFq2LcfyT; JDk3ZNayYq4bVFng; JHP6YaxbrAcQjX8p; JKPDjXWpynAVvBfC;
JM9ZwAVDCKak7f3F; JVwYBvKAkXbaHzGL; JWrhjQyZ3DX9FTbd; JXFjQrx8HbdtwMKD; JdbwAPYvapcfQr9x; JgXtfanmNQ1xBhbT;
Jp8BXcAYqZ9Wh6VH; Jwxa8DAyPHKZY97F; JxdRFKMBzP3GhH1v; K4rcxLw7jRfn8zXt; K94gHhjcJq8GfwrM; KTZA8q2a1Md7zRnk;
KX8g1dTtxLr97qA6; KdLT1k3AjGgrXxcm; KgQ8h9zCavbR2qyT; Kh9DnvCJqNRfFpZd; KqMmDh96ZyjG7tCH; KxVfj8gPdkYWB3ZR;
L26K7J8DFvjB1NTr; L3A7vyTqGWdn9zBr; L3TpFfvPg49DhMaj; L7JBc4pH9Qyn2RYt; LXyvJcBDMWtKbzV1; LYXjA9HpTrmDbfNa;
LaBY7jgpfZQ1HKty; Ld9Z4yGHvFWjmYkc; LdQJ9AVyqkcz76v8; LvBtknzR3749mafd; LvMRT6bj1F9tkGYH; MPz1n7tW9akwLZr8;
MRDdNjbG3Tnm86tB; MYydaq1xLgV2CZrD; Mgd8tKPqAzGFbNHf; MktLXC64vNVbYBDR; MmLyVhPNvqH8xt6b; NKkV27hRxGrgMAfn;
NRL7XF9Hj4yZQGac; NTrdqgHKLDaMx3VQ; NZnq3fBacL7x69gW; NbJD9LkKZr6QdAhC; Nm3z4QbJAGyRqcTr; NtVYydD6rxLTX8mg;
P19NzH8yRY6XptfJ; P62Tw1fgm4dWaXQk; PCjLa7mXprFKVWJN; PFcA3NYyCGd2khaq; PGVWn4DbFYKZkAT6; PKG1QBXtmr6k2WgD;
PtgKp6q8wCJc2xQb; Q2CxVJ7wMfRz9TpN; Q48NWgBP6wFLRGtb; Q49abzcGKNygwrJd; QCrxk1H7jLMwFy3n; QD1brVkWCnjzqKcP;
QMHAazB8nxptJ7vq; QThRtZPKYNnkmqV1; QTpxkDzbnGwW2NvY; QcFZNVvWmtbCRPLx; Qn46cYm3GgHvP7Bk; QnjyhwXCAba4VMWr;
R4PjqWYzw36pmLyg; RLday7CnfvqTYXjp; RMAbcavKDPpLFJ4t; RNX79TdJca4LnWvk; RQYLcvzFHq8a6yV1; RQx2WZw3gaKfHNvn;
RVKTr4jtMbBqNAZv; RXKLwC1QH7nPGFyM; RkN2c7whdAvGVmjQ; Rr7Hf4wN13mxQTk8; RrT8DWpjtVfLkHFC; RtaxKAzHLp98nk4J;
RxTaK3Zfv6g948bF; RxYqDwX3PpHad9jf; T24DqaJP6Lm8bcXY; T2Cb97KnRFj1GZXB; T8KvVNcnJqDMPp3R; TDjnb6MQC7tRxPvL;
TGJBPZbzhcyCQXvt; TLd3PGbc1nYhKWfX; TVLqA7gc1mw6xBWb; TdDAVBt6c1Cwv3Pj; TgXFK8jnv7zfrbJV; Tjmagt9Gx2B7q43k;
TmVH8x2JgyqK4WFQ; TpfFAQPWg8hb7C9k; Ttgb7aZLdc23wf6q; V6CGK7z1BdPtY83A; VN8AXQxTCdgtaRLM; VbMdxTnZHzmgQ8yt;
Vj9dHXz1kDBWA8m4; Vz9AMgKkaYThdG7W; W1KLv2CdX6paQ4Hj; W38HRg1AFn2zh6GJ; W3ZhRya16Dfp4nGP; W4LnmVqjDNBh9Cb8;
W8FH13cvLBdx2tVZ; WAVyFB3jmdHwGnLR; WBnZxPyaq9rpwX18; WJp1K48NFCPBfAqR; WTQDVjwPgcJ6Md23; WdMRGmpT67qHnV4z;
WmygCxdHtQbP8v2Z; WncVgQbkq4fHCXm1; WvG8mjnqhd7k1Jrf; X3xBGD2ZY9M6rVjQ; X7FQCrBNcxG4dqkV; XBpj9NRb2vhMfDF4;
XTpzMtq1BJKvgRW3; XZ27xKgNBQHFafbJ; XZ6QFm2rqMC8nKpd; Xcx432VWgMH7Lnkz; XhQrLMRAW4mDJZGp; Xk9mYcTZzywa876f;
Xm4Yp8yZVALctdWT; XmDQW4RbphA1atMG; XpCctKxvFfD8JbVm; XpqagkTdLwbMvJBc; Y9Gm1qrDRxtBJjvW; Y9pW1t6LkrhBxb8m;
YAH8gT3rd9BabLnh; YGvKgNhR9f2V1awF; YHMvdBjnPqcGfCRp; YMW4VrQXwF3RTjap; YmW4dqx8QA9J6byK; YxfhXNTPGFHr9J2n;
Z7A2LWNYJ6mbV8jc; Z9DtW3Hzh7crjJTP; ZRJN6hAdQB2bW81v; ZbkNpF6AXPD1HVcr; ZdGYKWCRcgktJ8b6; ZndDVRzrh2wWXKjJ;
Znkt3G6vBdQgJVjf; ZtFTGA4jw8LynpPv; Zv792rzqLNa1KAT4; a3Mx8QDtvzJXdyKB; a8DYK6NtvkBgzwhH; aF1cgXnTkjyAC8bV;
abvtyg8jPqDFGfA6; b2tzA4JBHNdcTgnC; bJCRkqBjpxwAhTvd; bJF8nYTHKf3c9RXV; bKGM2kLrYBZnx4dh; bQnANgykahVPY1dp;
bRvW3VfwPM8py9aJ; bTYjt4VR1KnFhwB9; bVXqgtnPY4TCyQWm; bfhJNjymxBFn1aYA; br64TMZLyFKGvh2W; brj34aXzfJcwmMHg;
bw1mrzMKt8aJA9F7; c4wt9XDkxLyfTGbm; cW926yKdjwPJvXMG; cd9B1Hj7NLRZQaDF; cfn7b3tRYNWMwHhQ; cmAD2Rpjdb7Gx4XZ;
cpC3AvMDL6bH8hqR; cz3HWKprNqBGwTDn; dNxjJLTG2z4gBvD1; dRHaY1PKrZn4z3mp; dV9zwj7TgBPfXMJ8; dZaQCBmn79VrXb38;
dvHPbKjNAWQp814J; dwYQqx3nJyMCgXzr; f7AnXhTVxMzgdQLk; fRz1QaCHXFAZnV3r; fVmQjqJK8WYNP46c; fYLBVXtdTj2qpPcK;
fZAXH298G6wBPjrp; fzDLNmJG4dhH1A3g; g2qfpJGRH8vW1zFA; g2x3j1Ay8vLTYNGb; g3JBYh6ZCyfF2N1V; g4zhXpLrJaW9TQBA;
g7jzbwXJZCAn3RdG; gAXmMWkjCZRHyfqx; gCmjVRFcwGxdyh9n; gJNzVrbXD7TjmQcp; gQYJaZrB42dqkwt7; gT4VRPr2bHGNYnA6;
gXYQWNjf2DV1ZPTH; gYXf1jmc4WLqzyHA; gYaG1mbjv6TKNRQL; ghW1qQatfmMxyZKH; gkBTbth97P3FVcJm; gnh8cXA6pD7xNaCL;
gpmQdqzfvXF9jycx; grXLZq4wDMtjdA3T; gy3D1fXk8Rwa9Jj4; h3DMK4J6BrnzjPqp; h46jbpQVA7LfqrwD; hCG3Pyb1WjXVAnHm;
hDBpwgy2zc9RxPnr; hDcXAzt1MP9qfmQ2; hJ4rZ6YkBHMqAVg7; hL2G8Wnv3yw7QNAg; hNjAWyt4wLDXr3mH; hk7XYK4xC3Hc2PnG;
hz3n2gTyQpZHvDrV; hztHD6cfmXRJFGdP; j3AtaP41FYWCnTKZ; j9CKzaZ31c46r2Lg; jFbVBQvYJKG9CyrP; jJvXn7GLrcMbYQ3Z;
jKhN16xmdFLc9yfX; jNzgd8D6wmVYBhny; jRFhJbTk4YxABMg9; jTdbfhLnYcQgztwZ; jhCJnq9NGaymFd3b; jhk8bWRdfHLTMCQr;
jmaVQYkg9b12vCRN; jrCYvgWhfpAabx27; jtrPHF6DQnBCzmLV; jxZ7kPaAY3q2gTW8; kDFL9Vj6wfTZaqyn; kJah2gbqGr6Y4F7P;
kPGYMmX8AxLdZFT6; kamBMwXz9yrLfgWb; kbyYFw2LKDXHB4fd; kz4x2qC3HLBMn1XV; m4ZfLBkwJXtrd3Qb; m8M2yNjcAdhrQJTx;
mAfB3b6cTh1MLtpn; md2qVBGrNwz6LCXc; n6wmthBATdpVczfP; n87vzZd4R3D6QAVq; nFAD9fLhRXCkBTjQ; nKvgJ4A2dRZ6pBzf;
nLXWbyKZx49Ypwq1; nPVMQDYmxGj7X14w; nZ9v2tBayzQGb6MR; nZhyWwaFXcrY6j3H; nZzR3H8awBvTbYXN; nbNRXg4Qr97zFGvd;
nj9C1qxvYJtGpFDW; nqM63HLT7kgDCftA; nzparC7htYGBVDfg; p7MtLnFbjHWwcCNG; p8QjZW9GgtMvFTRa; pB13j4gb7Q8wLMft;
pF3gjGLADJ21xfzW; pGNyv6rwf1Dm3ka7; pcTAgth1xymCrZYq; py2Qg8n4mj36kHVh; qGPwkVCDQB46tyLN; qNkPTdfKW6yhQJRB;
qTcQvJz9baHXwrpA; qZHkWbwD8gv1LB2V; qfrR6kygHwNGnQV4; qtcJ7XpjGCRKmvbA; qxn8jJ46FANVdfmk; qz28XG1QJTYx7bZh;
r2yJK8MxBZqCkwzc; r6KTLdhcAPHMYGaw; rCTJfF748NRK3Ddc; rFqBThXjpWzaLRkb; rGJzva4jDwd7mQbt; rPf3Z9WntBVyzR6N;
rTfPWJdjZyH6FQBX; rWfNxztMCjXFBqTL; rWmj7zp16PqadbBL; rhamF4XvwCdKVAf7; rxZw7zd3WKjQpAYm; ryM6cDPYJzLkTFnh;
t3Dzk4Y1C6WFQRpm; t7J2ThYFZaGr8KCn; t7gZYd4M3zapH2kv; tBJdAqN8Z4TKxQgM; tFprPa8kAQBf2xqN; tMAwYVBDzjaZR3L4;
tZHhN9MGmWq4ABaR; thxWazXQfrATZ6GJ; tzQMRjn2aq9c7ZPL; v1YMt9WAgfa8R3rq; v3JLKAqaWwH2714n; v6Jy97XDpCtZRxwY;
vQCtLcPZTd4jAgDa; vakMLxFP4KZ1t6gD; vpJyxDMTPGLkCnaH; vwc7MzRjWyk1dmT2; w3ycjTqWvNkxdhKr; w4LmhDyPJtK8daFr;
w6Nr3vAy8cGxqLh4; w6hBa2ZRqxgP19HQ; w7YVjFLJn9KZ8AX6; wCVavrGfjkWAb1Ld; wKWVp9qXNMT3jJzf; wQgWzbqvY4CjJZRG;
wWdcvNhFkKmfxp3M; wgh1AnD2rjJ69mVk; wrQ4XxhN7DRdAzp8; x6CNjpahrHDRAk2b; x8vJ19qTWkRgjwP3; xPwg12qbpmRFfAhM;
xR42yLnB8jVK31d7; xTzpfPMFXWnLhrcy; xaJYckXm1MKBC4dn; xaLFKBXZncJzdRQT; xjTFMYdKWtqJGkVf; xmndB8jKbwzgAP4X;
xnYg9MvFk7Pzrft1; xqh9QMKc7YjRZrkW; xtAWaM9ZkcD7LQGX; xvpkBLtDNnwqdKPc; xyRtCfznYk8N1wa9; y2FND9Cvdj1cZVBX;
y3jWmhKdMNQ7fpXR; y7zwF9TbN6MZ81xR; yMh1ZWBzTnbvQYcC; yPLrYRcNVhqMzxak; yTBG8ntfDdQYNWM3; ymF9NZzBW2XY4Dgh;
yqK1nPtzDJNHQA4r; ytfD2rcR4Zp68ChH; yx2rLaH8MKD7QnNT; yzdWmhMgJBLxVrtf; z9P38LwV26HZgMaA; zBAZhRdt9yrpM8w7;
zG3aLNyTCqXfHAB6; zJN3r4Kfag7QFGTB; zLY1xp2mNZCJPcWG; zQKM3N4w8HRp1vrB; zWLaHhfG3VNt4Q86; zda1rQDHht9bR74W;
zrhqdyZA1XJY9cMn; ztf8dx4LFpbNcg72; zvLdTfCqngw2b9YJ.
