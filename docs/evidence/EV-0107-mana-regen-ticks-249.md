# EV-0107: Mana regenerates in 100 ms ticks

- Claim: mana regenerates in 100 ms ticks, and a paid channel holds regen until the later of its start plus 5 s and its end.
- Sources: nothing recorded
- Game build: not recorded
- Date: not recorded
- Pull request: #249

The pull request body states the rule. Mana regenerates every 100 ms at the current rate, like energy. A channel that
costs mana holds regen until it ends. A free channel, such as Shoot, never holds it. The body records no measurement,
log or count.
