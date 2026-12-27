# EV-0344: Totem of the Maelstrom priced on Lightning Bolt's cast time

- Claim: with Totem of the Maelstrom 272432, a landed Lightning Bolt grants a Maelstrom Weapon stack at half the talent's
  procs per minute, 5 at 5/5, priced on the bolt's own cast time, an instant bolt on 1.5 s, and never on weapon speed.
- Sources: Warcraft Logs (forever.warcraftlogs.com, zones 3000 to 3006), the stored streams of the totem's
  wearers, 700 reports, listed below
- Game build: 1.60.1.71139 to 1.60.1.71619 by report start, as EV-0136 dates them. The reports are other players', so
  the hotfix each player ran is not recorded. The 16 December class tuning (push 115073) falls inside the window
- Date: 2026-11-30 23:31 to 2026-12-27 05:23 UTC
- Pull request: #1837

- Item: Totem of the Maelstrom 272432, equip 1291078, "Your Lightning Bolt ability can now also trigger the Maelstrom
  Weapon talent, but with a 50% reduced chance". The talent 408498 states 2 procs per minute a rank, priced on weapon
  speed. The buff is 408505.

## Method

1. Take the fights whose gear lists the totem, from every wearer stream on disk. Count an event that two overlapping
   fights repeat once.
2. Take each landed Lightning Bolt with no other damage event of the shaman within 250 ms either side. Leave out ticks,
   the overload 408477 and the item bolt 19874.
3. Count a proc when 408505 is applied, stacked or refreshed on the shaman from 5 ms before to 100 ms after the bolt
   lands. Of the 6,743 gains in the 150 ms after a bolt with nothing else within 400 ms, 6,729 log in the first 75 ms.
4. Take the cast time from the bolt's `begincast` to its `cast`. Under 50 ms is an instant.
5. Read the talent's rate from each shaman's lone landed white swings in the same fights. Keep the shamans at 8.5 procs
   per minute or more, which 5/5 gives.
6. Take the interval from 2,000 draws that resample the shamans.

The scripts are `bolts.py` and `final.py` in `requests/forever-totem-storm-1227` in the log parser's folder.

## Results

534 shamans in 755 runs, a run being one shaman in one report. Their lone white swings read 9.96 [9.89, 10.02] procs per
minute, 102,639 procs on 175,626 swings.

| Cast time     |   Mean |  Procs / bolts | Chance [95%]       | PPM on the cast time [95%] |
| ------------- | -----: | -------------: | ------------------ | -------------------------- |
| Instant       |      - | 7,056 / 57,255 | 12.3% [12.0, 12.6] | 4.93 [4.81, 5.05] on 1.5 s |
| Under 0.5 s   | 0.47 s |     45 / 1,220 | 3.7% [2.5, 5.1]    | 4.74 [3.16, 6.55]          |
| 0.5 to 1.0 s  | 0.60 s |     77 / 1,623 | 4.7% [3.6, 6.0]    | 4.76 [3.66, 6.02]          |
| 1.0 to 1.5 s  | 1.17 s |       53 / 508 | 10.4% [7.6, 13.5]  | 5.34 [3.89, 6.92]          |
| 1.5 to 2.0 s  | 1.71 s |       57 / 376 | 15.2% [11.1, 19.9] | 5.31 [3.88, 6.96]          |
| 2.0 to 2.4 s  | 2.06 s |       48 / 247 | 19.4% [15.2, 25.8] | 5.67 [4.35, 7.42]          |
| 2.4 s or more | 2.52 s |      119 / 642 | 18.5% [15.1, 22.2] | 4.41 [3.60, 5.28]          |
| All           |      - | 7,455 / 61,871 | 12.0% [11.8, 12.3] | 4.93 [4.81, 5.05]          |

| Main hand speed | Shamans | Instant bolts with a proc | Chance [95%]       |
| --------------: | ------: | ------------------------: | ------------------ |
|           2.0 s |      15 |               138 / 1,029 | 13.4% [11.2, 15.1] |
|           2.7 s |       5 |                  97 / 835 | 11.6% [9.6, 11.8]  |
|           3.1 s |      12 |                 104 / 810 | 12.8% [10.5, 14.7] |
|           3.3 s |      38 |               407 / 3,144 | 12.9% [11.7, 14.1] |
|           3.5 s |      50 |               593 / 5,191 | 11.4% [10.5, 12.5] |
|           3.6 s |     305 |            3,928 / 31,586 | 12.4% [12.0, 12.9] |
|           3.7 s |     106 |             1,095 / 9,012 | 12.2% [11.3, 13.0] |
|           3.8 s |       5 |                 106 / 940 | 11.3% [8.6, 12.4]  |
|           4.0 s |      35 |               457 / 3,674 | 12.4% [11.5, 13.4] |

- Rate: 4.93 [4.81, 5.05] procs per minute fits half of the talent's 10.
- Weapon speed: it does not change the chance. Over all bolts, the cast time fits better by 162.3 in log-likelihood.
- Short hardcasts: they roll on their own cast time. A floor of 1.5 s fits the 4,616 hardcasts worse by 51.8 in
  log-likelihood.
- Haste: the cast times are as logged, so cast speed is in them.
- Without the totem: 0 of 5,288 lone bolts proc in the wearers' other fights, whose gear does not list it. This count
  takes every talent rank.

Reports: 12RcX9zMdN4qnZ6Y; 16nHmyqk8NJWA9VB; 1DFYPNpHwxV6btd2; 1JhBx4cQMgAFR7GX; 1JykhnDp7d8KYB9F; 1LYFMdQghG3j84kC;
1N6apHVXGzgJTRqv; 1PXtg8Qf4wnaKTDF; 1PgX6ah2cAm39Ydv; 1WZJzqX8twYA3yaP; 1Wq6DVLPgwta9kXj; 1Xr8KJBNCjYyTwGz;
1Yt9zPfhTn7RkgZL; 1axgyPCYRDjHtLpK; 1vB9WrR2zhckaYpy; 1vYZB2qGkdAcNXLF; 24ZcRDM17tgWJjLK; 28WLRFVkzpawKHTn;
2CLg7ZBxPNdrVMw3; 2DvPqLCfXGN4FVMn; 2FNQ1hG4XBa6Rvzj; 2Hj3F7wnKkqtxC1g; 2JDPgmZCfYQjV9yB; 2K4JTPfq9RhgQbFm;
2KjahcAkCbWBqrDR; 2LkC1t79VyGB6qYh; 2TnprmwzbWLBDjgq; 2VyR17GdTPMAX8vJ; 2W6dqGvRH8hytVCK; 2XNHjRfTyJFtPawD;
2hXkYnwr7yQ6g1DJ; 2jHnqBDkTPQGYyZt; 2jmvc6NVMknQJwP7; 2kHxZtXM8qAyWGfY; 2mY8qQPRTFayCtBw; 2qZktHDj4vLKNmA1;
2r93zCbBtVfPhkyN; 2x4Zhk8nRfFyCVa6; 3FPjAgaQ4ntxZDKJ; 3KWLRVd1k62HgDmT; 3PZ6rRWtbDQqkNF2; 3Qw2Ha9yACdkPLrV;
3VdthR46XCx1bFQ8; 3XnFaKfNhAGbk9QT; 3XyCjhPxmFrLz2Wn; 3bn6YVPG2cQWZt9k; 3dmnQZcrV6Wqwxz8; 3q4XLvwh1V2KWTPJ;
3tfWk2Y7QvFACHbr; 3wxGCjcf6ZnyJMvW; 3xHad1LyRtrCnBNj; 3yQg8wAMvcRFjra4; 41YQptfHPB83yMgA; 43WbB1wkgJqF2drz;
47NvaKxzFbrV6Y9C; 4H1C9tf8RWjawBJM; 4VKAwxJPBzGjbt2h; 4Vcb9kB2vLrZPxzM; 4Xc3tVC2YjJgpPFM; 4cv9jFCM7XmVRJZK;
4qM8T7B9brdG2WJR; 4qmczCbWPA8YG912; 4tVzD982mpgLdRPZ; 64Ay9XnWq3wT8hNY; 64FWYgMrDcQqTLZ9; 698WXhxvYwFcKZTL;
6APGfVWKJ3FkCdyp; 6AxHZgatp3bWwTBN; 6BMpXRDyvwF4TGrq; 6G4HMjzB1KDdhLJn; 6JaKfwTn1yQV38Av; 6QPD18WhxV2R7TGH;
6XKNhHQPW7ngcTyB; 6gZN72cBkhQKv9pA; 6nTPRbyjpXhC3rDk; 6wF1YPGXvctdyTbz; 6ztn3PNmaC1q8hkK; 73YjzWXTGB6dNqgD;
74C6wntKW9Njf3Hm; 74HNX8fYbtzpd6xc; 74r2dnL8JKQg16fh; 78Ry9JFzGD64kHZh; 7CTmRQjABq4YaMPH; 7FRgMQ28YcdzV9Zh;
7G9znF3aPZdA8YQv; 7GbqHnrZaXB4ytMz; 7MDmQHb6T3gcpxCX; 7QGPzAwnCVZF9mjq; 7Rj2G914aAtvHfcy; 7cgCMtd3pZqzTHhK;
7dFqWgtAHjnZy3cN; 7hAH4M3PtZWz96NG; 7j1QxgKVTdqhJG8k; 7qXWNQbCzaHPkpm1; 7wRLCqFcgQTApy2X; 8BZkNtfdKY7nc61T;
8CHWrnVwGfPhQYbx; 8MKWv3Hab4XmgLVD; 8Nm3zvF6fLVtGBrP; 8QBDR6HZh41qyLVN; 8TP9RvD1qYfBgy62; 8WtrKnZAXTwdFR6f;
8ZWjCDHtbc3Vqm2M; 8hpta2qFNX6AnrHg; 8j4MAJ7gGLnRdwYm; 8kHv61CjVXrJFGTL; 8pdVXFk7bRWh4ZAY; 8wgDvRb3xZX7QrTP;
8zfGr1RNLwap6Wqc; 93kf6D7LrmpRjgwJ; 96jqFDgdwaYPQA71; 9FtZXTLvzmqYajVp; 9X3ywLCb8RGVMgmY; 9dPc4rbGgW8zN6xJ;
9h2R8xcdXzy7MbwT; 9hwBbnQ3mc2zxJLW; 9mKPMf8j6wG7DC3g; 9rM4bVg27zxHBWhy; 9vPYmnR3zHaKy4p1; 9y3adv12fGh6KQY4;
A42CYGPxtHkfRWgB; A9ybBfZzvwM4P76j; ADQaby9w2WHzfGXc; AFywvZf8raPbgCkj; AG21WNnzRKfPQxDy; AJxQNnaCPwjb2yDz;
AKz1frvRtLVbCHYZ; AMQRqnWj7kGaPdLr; AQ7JcvfagNr2PZjW; ARHcyhwbx974rQZ1; AVKpTzCHZXg29QYD; AXaRkNT3VYgZPKWJ;
AZ2Vh8njmXcwkbY4; AbRHx3Wqm2N9h4f7; AgcbVjx9JW4ZrGyD; AhxF2ByRK1GjtDvr; AnBNT7ry1mXFzxhk; Ax7pCG2nZa9RmhrX;
B6FRa9mAxyZVcjwH; B72gHNMvzDwLQPAF; B8mjChTny6FxQtNc; B8zPW9DtXANH2q6K; BCH3f9PzTV1akw4x; BGhHRF382r4pQW9k;
BHTyPMzvtG4NkWD3; BMQaHmP4hTNzZgjn; BRMJAFnNXWL6HT8z; BTPg429YN3qkZXfH; BYMgCcnWvHVD9brt; BqzNgjXTcHn1tP8k;
BrvJkaLAKQ64zmPn; C2MFrJtDKPymhYvN; C4TRbJFtmgd1A2f7; C4dw962QyxT8Kbqh; C8kgn6F4jJ3TwNhD; CJmFN9qjP7BaRMr6;
CKWFZjH27zxNY1cb; CPcHwZQ4YtGJ2kBn; CWLpyVYjmg9cZrA6; CatThWxXbfywAqkR; Cb94AKrkXd2VTqnY; CngPjGacNrKb8hfv;
CyQnK41RTg3m8Jf6; D2A6MpCP73aBYrwF; D6BzAM7aGPnrbYXp; DGaAqNcgfd3bj2LH; DNLTKatmHzxVPw7c; DT1zgrM8pJByXZNt;
DWVJrQPmvaXnGgkM; Dg3jnQGxAm1976hc; DqJwa12CrLAGKfnt; DrLRfwdKJW2hZpg3; Drm38B29LPNMAaqb; F8MqHnY1AxD9k72N;
F8g7bwXRt9jCMN1h; FBVtCR36yxKLgZPH; FHG1z9bxyvKdtNTq; FHmpMZ7NVQL8anPf; FMHBWzPgc1RDxa6T; FNjbRAVy9paY6M8r;
FTrAbjWwfkz6C1R8; FYZHMQP1gWAT6ydq; Fcn39ZD7GmqACfRK; FgfKPDVyhkpXAnNa; FhgHZC9GyWKLA1P4; FtzYAnTmLxC1wyKv;
FyMv1nmkYt8phx2L; Fyj7wDWbgpRcP8xf; G4jH6a9NJ7cnRYgF; GBy2RdvFxtpKLhwT; GDCjtwqpdBcTXWVk; GNwgBJ6KMDkfy1L4;
GPYQAw89TCb1Kzvm; GRbMxQhw7cXDBmZ8; GTrBhFJALx7D63pd; GW32jVzR9DTZw7dM; GXPtdB1RNhT8pWvF; Gdg4wbTACWLDnqBy;
Gm7njv9PTLrAqcJ3; Gn6BQJzjfV2FCpyW; Gr2CBpkJfdFv1zWX; GwKfLAVBRXNbqm2v; H1VkmjMp28DQxaBK; H3KDW1jpyvTM9RzN;
HDTPgydw7Q13bpCZ; HF2YnNCBJ7XqpyRz; HMAv4TfNbQ3GrFXq; HP8BbC4jhANX6dfV; HQ4zJKtvXab2fhck; HnLbaTJBmQ91A4qh;
HngLjdvbQ1pRJ3Za; HwfcF7N9jP6zRVpr; HyaG3z7Qbf8PdrcB; Hz7K3J9GbPhwMqmL; J2aWNjR7h6f4QM1t; J2n97ahRt4fF6mwX;
JAk3R7gYFq2LcfyT; JDk3ZNayYq4bVFng; JHP6YaxbrAcQjX8p; JKPDjXWpynAVvBfC; JM9ZwAVDCKak7f3F; JVwYBvKAkXbaHzGL;
JWrhjQyZ3DX9FTbd; JXFjQrx8HbdtwMKD; JdbwAPYvapcfQr9x; JgXtfanmNQ1xBhbT; Jp8BXcAYqZ9Wh6VH; JvKFXgnWL1ybfRtM;
Jwxa8DAyPHKZY97F; JxdRFKMBzP3GhH1v; K4rcxLw7jRfn8zXt; K92QzPT3AmdBnvbh; K94gHhjcJq8GfwrM; K9PrfzQZvqc2WTnk;
KQJFrNhpn4aXb9T1; KTZA8q2a1Md7zRnk; KX8g1dTtxLr97qA6; KbxkQ7ypHd2w6MAa; KdLT1k3AjGgrXxcm; KgQ8h9zCavbR2qyT;
Kh9DnvCJqNRfFpZd; KjpTv2yH8VBqChR6; KqMmDh96ZyjG7tCH; KxVfj8gPdkYWB3ZR; L26K7J8DFvjB1NTr; L3A7vyTqGWdn9zBr;
L3TpFfvPg49DhMaj; L3qBG2WA7fNxgXDR; L6B9YbXwVmqPzZ8k; L7JBc4pH9Qyn2RYt; L7dzNhv3QT9xb6BP; LA9jvzxkRc2tCYPV;
LX8Jj2wAF6kHfRP7; LXyvJcBDMWtKbzV1; LYXjA9HpTrmDbfNa; LaBY7jgpfZQ1HKty; Ld9Z4yGHvFWjmYkc; LdQJ9AVyqkcz76v8;
LjMVrH3cAmyaGJT8; LvBtknzR3749mafd; LvMRT6bj1F9tkGYH; LzytFV8Z3hJq6fYD; MCVBjGP64QtxKqhY; MNjxpDAYPzfwtFhG;
MPz1n7tW9akwLZr8; MQ3fq6Lp9t2ATFd8; MRDdNjbG3Tnm86tB; MXATWgPvH9yhp8nF; MYydaq1xLgV2CZrD; Mgd8tKPqAzGFbNHf;
Mj47abx6fTJpXC2Z; MktLXC64vNVbYBDR; MmLyVhPNvqH8xt6b; MtpyA6h8bjnYGTcJ; N3grJCQbaDMKy9dB; N6ab7QWTAMhZHtqP;
NHdznFA734qVRk2K; NKkV27hRxGrgMAfn; NMdqbxTQX36t7AV8; NRL7XF9Hj4yZQGac; NTrdqgHKLDaMx3VQ; NZnq3fBacL7x69gW;
NbJD9LkKZr6QdAhC; Nm3z4QbJAGyRqcTr; NtVYydD6rxLTX8mg; NvkPDj6RZqrBT3gd; P19NzH8yRY6XptfJ; P62Tw1fgm4dWaXQk;
P7V2BTF3wdvjLAYZ; P8CdAJhNmXzqbZ9R; PCjLa7mXprFKVWJN; PDTRm2YCxLkAK4N9; PDZtX9WLB7xagYQR; PFcA3NYyCGd2khaq;
PGVWn4DbFYKZkAT6; PKG1QBXtmr6k2WgD; PdHt7Z3G8TDx6gzw; PrqDjKHMx13NpX2A; PtgKp6q8wCJc2xQb; Q2CxVJ7wMfRz9TpN;
Q48NWgBP6wFLRGtb; Q49abzcGKNygwrJd; QCrxk1H7jLMwFy3n; QD1brVkWCnjzqKcP; QMHAazB8nxptJ7vq; QThRtZPKYNnkmqV1;
QTpxkDzbnGwW2NvY; QXyqp17CJnfbAv9r; QcFZNVvWmtbCRPLx; QhJC3K26ctANGvDw; Qn46cYm3GgHvP7Bk; QnjyhwXCAba4VMWr;
R4PjqWYzw36pmLyg; RBAP7kZKzx19wWyT; RFtrAM4X8pHDKwBV; RLG3vndyfQtZhc6b; RLday7CnfvqTYXjp; RMAbcavKDPpLFJ4t;
RNX79TdJca4LnWvk; RQYLcvzFHq8a6yV1; RQx2WZw3gaKfHNvn; RVKTr4jtMbBqNAZv; RXKLwC1QH7nPGFyM; RkN2c7whdAvGVmjQ;
Rr7Hf4wN13mxQTk8; RrT8DWpjtVfLkHFC; RtaxKAzHLp98nk4J; RxTaK3Zfv6g948bF; RxYqDwX3PpHad9jf; Rxf4pwgMh9LYacm7;
T24DqaJP6Lm8bcXY; T2Cb97KnRFj1GZXB; T8KvVNcnJqDMPp3R; TDjnb6MQC7tRxPvL; TGJBPZbzhcyCQXvt; TLd3PGbc1nYhKWfX;
TVLqA7gc1mw6xBWb; TdDAVBt6c1Cwv3Pj; TgXFK8jnv7zfrbJV; Tjmagt9Gx2B7q43k; TmVH8x2JgyqK4WFQ; TmVhf3adBpC2g47y;
TpfFAQPWg8hb7C9k; Ttgb7aZLdc23wf6q; V4KLkcDFgZdjntTm; V6CGK7z1BdPtY83A; V6nYmtBK2XkaJ8PF; VN8AXQxTCdgtaRLM;
VWZDhjkP2nzy7v8d; VbMdxTnZHzmgQ8yt; Vc1BCzhvXYq862JW; Vgt4aqbwvjz6XhrG; Vj9dHXz1kDBWA8m4; Vz9AMgKkaYThdG7W;
W1KLv2CdX6paQ4Hj; W38HRg1AFn2zh6GJ; W3ZhRya16Dfp4nGP; W4LnmVqjDNBh9Cb8; W8FH13cvLBdx2tVZ; W8Tz7Z4nRwVFM92J;
W9DnCLRJVa2fTZgN; WAVyFB3jmdHwGnLR; WBnZxPyaq9rpwX18; WC1wgdPkDGtfV3Nc; WCjvnxpc1zJY9ABf; WJp1K48NFCPBfAqR;
WTQDVjwPgcJ6Md23; WYyQv8g6FctC934q; WZYvrPw1kmAGt78K; WdMRGmpT67qHnV4z; WmygCxdHtQbP8v2Z; WncVgQbkq4fHCXm1;
WvG8mjnqhd7k1Jrf; WxhKjgPdqw21QZvy; X3hKt7br2wzPHx6c; X3xBGD2ZY9M6rVjQ; X7FQCrBNcxG4dqkV; XBpj9NRb2vhMfDF4;
XHQ3VdM7vNmZq4Gy; XN2cpRVrbdJwkYKB; XTpzMtq1BJKvgRW3; XZ27xKgNBQHFafbJ; XZ6QFm2rqMC8nKpd; Xcx432VWgMH7Lnkz;
XhQrLMRAW4mDJZGp; XjkHBvJ9CqPtV7Y1; Xk9mYcTZzywa876f; Xm4Yp8yZVALctdWT; XmDQW4RbphA1atMG; XpCctKxvFfD8JbVm;
XpqagkTdLwbMvJBc; XwMVKfy3rcPWNGdH; Y9Gm1qrDRxtBJjvW; Y9pW1t6LkrhBxb8m; YAH8gT3rd9BabLnh; YGvKgNhR9f2V1awF;
YHMvdBjnPqcGfCRp; YMW4VrQXwF3RTjap; YPpd2X9gJAG1Zr8b; YZ6RdJhF8WrVz2bP; YmW4dqx8QA9J6byK; YxfhXNTPGFHr9J2n;
Z1DrvnYhpzcA7LfG; Z7A2LWNYJ6mbV8jc; Z9DtW3Hzh7crjJTP; ZNfcCXHMykj6J2gp; ZRJN6hAdQB2bW81v; ZbkNpF6AXPD1HVcr;
ZdGYKWCRcgktJ8b6; ZfLy2JnP1dbA7Tx3; ZndDVRzrh2wWXKjJ; Znkt3G6vBdQgJVjf; ZtFTGA4jw8LynpPv; Zv792rzqLNa1KAT4;
ZzaYk4pDy6QnMhwH; a3Mx8QDtvzJXdyKB; a8DYK6NtvkBgzwhH; aF1cgXnTkjyAC8bV; aH1dYtKJ6R3LGnkF; aH2FhQbVCAXmPJ6R;
aJGQVN1HcrbDPkTj; aTx7y6KRWJZH8DYQ; abvtyg8jPqDFGfA6; akXQBmc2Tf9JxtvP; b1j2BzVnHYyhgmP7; b2tzA4JBHNdcTgnC;
bJCRkqBjpxwAhTvd; bJF8nYTHKf3c9RXV; bKGM2kLrYBZnx4dh; bQnANgykahVPY1dp; bRvW3VfwPM8py9aJ; bTYjt4VR1KnFhwB9;
bVXqgtnPY4TCyQWm; ba164KYXyLAQRx9P; bfMDh1xkBLtydJ2T; bfhJNjymxBFn1aYA; bhPjFDgw8JWL4mnc; br64TMZLyFKGvh2W;
brj34aXzfJcwmMHg; bw1mrzMKt8aJA9F7; c4wt9XDkxLyfTGbm; cW926yKdjwPJvXMG; cb69txP2DRGnJZfH; cd9B1Hj7NLRZQaDF;
cfn7b3tRYNWMwHhQ; cmAD2Rpjdb7Gx4XZ; cpC3AvMDL6bH8hqR; cqyxf1NPnC8WQJL9; cz3HWKprNqBGwTDn; dDzPGWTKFvXghMw9;
dNxjJLTG2z4gBvD1; dRHaY1PKrZn4z3mp; dV9zwj7TgBPfXMJ8; dZaQCBmn79VrXb38; dh8NpvTFfz9tQ7bx; dmjBZqaQbhgDrXN4;
dn3cFPpLJACmXaZG; dvHPbKjNAWQp814J; dwYQqx3nJyMCgXzr; f7AnXhTVxMzgdQLk; fBF9cmaxknzGvjdq; fRz1QaCHXFAZnV3r;
fVmQjqJK8WYNP46c; fYLBVXtdTj2qpPcK; fZAXH298G6wBPjrp; fj8qbFyKn4P3RhcW; fnDZd9qPLt1RWFvb; fpDv8Lk4aTNmx2wM;
fzDLNmJG4dhH1A3g; g1w8XdGVBfHZRjMW; g2qfpJGRH8vW1zFA; g2x3j1Ay8vLTYNGb; g3JBYh6ZCyfF2N1V; g4zhXpLrJaW9TQBA;
g69p4TnDKqHPWMdY; g7jzbwXJZCAn3RdG; gAXmMWkjCZRHyfqx; gAft2c97kyVT4C3B; gCmjVRFcwGxdyh9n; gJNzVrbXD7TjmQcp;
gP8jBv1RKYDZdVAJ; gQYJaZrB42dqkwt7; gT4VRPr2bHGNYnA6; gXYQWNjf2DV1ZPTH; gYXf1jmc4WLqzyHA; gYaG1mbjv6TKNRQL;
gbhy9T24VCARzMwX; ghW1qQatfmMxyZKH; gkBTbth97P3FVcJm; gmJGj6LKapn42wtv; gnh8cXA6pD7xNaCL; gpmQdqzfvXF9jycx;
gq2jwPdVvkfrWRBp; grXLZq4wDMtjdA3T; gxzBKDTAcqarQN29; gy3D1fXk8Rwa9Jj4; h3DMK4J6BrnzjPqp; h46jbpQVA7LfqrwD;
hCG3Pyb1WjXVAnHm; hCqTYc7LBzWMgwNm; hDBpwgy2zc9RxPnr; hDcXAzt1MP9qfmQ2; hJ4rZ6YkBHMqAVg7; hL2G8Wnv3yw7QNAg;
hNjAWyt4wLDXr3mH; hfLqR7trTCFAXNxV; hk7XYK4xC3Hc2PnG; hz3n2gTyQpZHvDrV; hztHD6cfmXRJFGdP; j3AtaP41FYWCnTKZ;
j9CKzaZ31c46r2Lg; jCVvtgDH1KQ6Xn3f; jFbVBQvYJKG9CyrP; jJvXn7GLrcMbYQ3Z; jKhN16xmdFLc9yfX; jNzgd8D6wmVYBhny;
jRFhJbTk4YxABMg9; jTdbfhLnYcQgztwZ; jZ2z1aAmwNDfLF48; jZy4Lwm1NM9R2AKn; jh2vZQzKfCB4gFVA; jhCJnq9NGaymFd3b;
jhk8bWRdfHLTMCQr; jmaVQYkg9b12vCRN; jrCYvgWhfpAabx27; jtrPHF6DQnBCzmLV; jxZ7kPaAY3q2gTW8; jxhKtaMVncyPrqFf;
k9cdxZTHV7Jmghwz; kDFL9Vj6wfTZaqyn; kDjJx1zHhyZVpatv; kGNmxMTPyj7w8KcX; kJah2gbqGr6Y4F7P; kMvcxpWy84gtQfjP;
kPGYMmX8AxLdZFT6; kamBMwXz9yrLfgWb; kbyYFw2LKDXHB4fd; kcYDNVwh9bJKm4g2; kz4x2qC3HLBMn1XV; m4ZfLBkwJXtrd3Qb;
m8M2yNjcAdhrQJTx; m8tV1N6TxXWfnJrc; mAfB3b6cTh1MLtpn; mC6XcpTD9Q7HBjrw; mKQ8AHhwfajTcZJt; mYT7WjqdwQyzR1kC;
maXGDgrhY4yL9RNt; md2qVBGrNwz6LCXc; mhycGwvFtDKfx4YP; mktnF6VhPCQAZjT7; mvXkqpJ46Fbx8Ga9; mvnqfdTpZ8xYKWb2;
n6wmthBATdpVczfP; n87vzZd4R3D6QAVq; nFAD9fLhRXCkBTjQ; nFQKD3J9m7W8pw6L; nGhx2LWBkzaPgqHV; nKvgJ4A2dRZ6pBzf;
nLXWbyKZx49Ypwq1; nPVMQDYmxGj7X14w; nRHGhgzT6fy74MNd; nWTz6jZm2VcGdqh1; nZ9v2tBayzQGb6MR; nZhyWwaFXcrY6j3H;
nZzR3H8awBvTbYXN; nbNRXg4Qr97zFGvd; nh4x9Bt7VXkQyDbR; nj9C1qxvYJtGpFDW; nqM63HLT7kgDCftA; nzparC7htYGBVDfg;
p7MtLnFbjHWwcCNG; p8QjZW9GgtMvFTRa; pB13j4gb7Q8wLMft; pF3gjGLADJ21xfzW; pGNyv6rwf1Dm3ka7; pX6G2MmjnV4rxkTR;
pcTAgth1xymCrZYq; prb3qmjTR8MNtHyG; pvcqf9WgCAmJDFjw; pwZMK1jPyJ6qnBDg; py2Qg8n4mj36kHVh; pzVGhrmZDXncxF6a;
q3d8RJHV4Cnpvzy2; qGPwkVCDQB46tyLN; qNkPTdfKW6yhQJRB; qTcQvJz9baHXwrpA; qZHkWbwD8gv1LB2V; qavkQNPdB4xgfFAL;
qfrR6kygHwNGnQV4; qmTXHWph6tzN91fM; qtcJ7XpjGCRKmvbA; qxn8jJ46FANVdfmk; qz28XG1QJTYx7bZh; r2yJK8MxBZqCkwzc;
r6KTLdhcAPHMYGaw; rCTJfF748NRK3Ddc; rFqBThXjpWzaLRkb; rGJzva4jDwd7mQbt; rPf3Z9WntBVyzR6N; rTfPWJdjZyH6FQBX;
rWfNxztMCjXFBqTL; rWmj7zp16PqadbBL; rhamF4XvwCdKVAf7; rnTAtmH8W2hvKYkL; rvRJnxmDBQNAcWbZ; rxZw7zd3WKjQpAYm;
ryM6cDPYJzLkTFnh; t1FXPwhmrQvazDjG; t3Dzk4Y1C6WFQRpm; t7J2ThYFZaGr8KCn; t7gZYd4M3zapH2kv; tBJdAqN8Z4TKxQgM;
tFprPa8kAQBf2xqN; tHX4vk3gfTNZmGYz; tMAwYVBDzjaZR3L4; tPjXbwqNWayhgCdL; tZHhN9MGmWq4ABaR; tb19YJ6KyNTdVZ4G;
thxWazXQfrATZ6GJ; tray8qQT7N3XxY4H; twkYr3cqXGbv8x92; tzQMRjn2aq9c7ZPL; v1YMt9WAgfa8R3rq; v3JLKAqaWwH2714n;
v6Jy97XDpCtZRxwY; vDjPGmxJ1ABkwpLK; vJDRzqt9bgcYHrx6; vQCtLcPZTd4jAgDa; vRZamP6XWbTH3qf1; vakMLxFP4KZ1t6gD;
vpJyxDMTPGLkCnaH; vwDKmP1dYJxzTAkB; vwc7MzRjWyk1dmT2; w19ZKnjBxYCJFTfN; w2MYzavbWT7BCJj6; w3ycjTqWvNkxdhKr;
w4LmhDyPJtK8daFr; w6Nr3vAy8cGxqLh4; w6hBa2ZRqxgP19HQ; w7YVjFLJn9KZ8AX6; wCVavrGfjkWAb1Ld; wKWVp9qXNMT3jJzf;
wQgWzbqvY4CjJZRG; wWdcvNhFkKmfxp3M; wdmFYjLaCNrZz26v; wgh1AnD2rjJ69mVk; wmr8nHqhNJf34vCp; wqAf4YZJV38HnLjg;
wrQ4XxhN7DRdAzp8; wy6N3AacXT9gGv1P; x6CNjpahrHDRAk2b; x8vJ19qTWkRgjwP3; xCFwLXWmA7j2gYh1; xPwg12qbpmRFfAhM;
xR42yLnB8jVK31d7; xTzpfPMFXWnLhrcy; xXmY6DQMF7HVztRJ; xaJYckXm1MKBC4dn; xaLFKBXZncJzdRQT; xf4NLmR8V1gjKBzH;
xjTFMYdKWtqJGkVf; xmndB8jKbwzgAP4X; xnYg9MvFk7Pzrft1; xqh9QMKc7YjRZrkW; xtAWaM9ZkcD7LQGX; xvpkBLtDNnwqdKPc;
xwpfQXJzqYKnFyP2; xyRtCfznYk8N1wa9; y2FND9Cvdj1cZVBX; y2kfFdNjahL9G1cr; y3jWmhKdMNQ7fpXR; y7zwF9TbN6MZ81xR;
yMh1ZWBzTnbvQYcC; yPLrYRcNVhqMzxak; yQPLZzcwBAxNWqm8; yTBG8ntfDdQYNWM3; yfrXBMPZLkVw9qdJ; yktrDBK1JgzAG2nV;
ymF9NZzBW2XY4Dgh; yqK1nPtzDJNHQA4r; ytfD2rcR4Zp68ChH; yx2rLaH8MKD7QnNT; yzdWmhMgJBLxVrtf; z9P38LwV26HZgMaA;
z9rBKpg6YynxmFkb; zBAZhRdt9yrpM8w7; zC7XAYPc6hpxvMLD; zG3aLNyTCqXfHAB6; zJN3r4Kfag7QFGTB; zLY1xp2mNZCJPcWG;
zQKM3N4w8HRp1vrB; zWLaHhfG3VNt4Q86; zWcDypMRbCZr3JqT; zZqWA7yvfCagBHxm; za8hHw4WFxN2qMTZ; zda1rQDHht9bR74W;
zhmdDYakZ18M3F4g; zrhqdyZA1XJY9cMn; ztf8dx4LFpbNcg72; zvLdTfCqngw2b9YJ.
