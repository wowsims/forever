# R-0048: A charge buff that names its spells is used at the end of a channel that hits it

- Skill: wowsims-procs
- Code: `sim/core/spelldata/charges.go`, `AttachChargeSpender`, `sim/common/forever/enchants.go`
- Pull request: #658
- Evidence: EV-0149, EV-0162

If the wearer's channel hits a charge buff, the buff is reserved and used at that channel's end (`Unit.OnChannelEnd`),
an interrupted channel included. If the buff gains a charge while a channel its class flags name is running, that charge
is used at the channel's end.

These two rules hold for a buff whose row names the spells that use it by class flags. Revelation keeps nothing for a
channel's cast (EV-0149):

- The channel's first tick uses its charge, whether the tick casts a spell of its own or is the channel's own periodic
  damage.
- Arcane Missiles' charge goes to the first missile launched after the gain.
- Penance's heals leave the charge.

If Revelation gains a charge while a channel whose ticks cast a spell of their own runs, the charge goes to the next
tick. No log counts a charge gained during a channel of periodic ticks, and the sim gives it to the next tick too. A
charge no tick takes, in Volley or Penance's heal, is still used at the channel's end.

A buff whose row names no spells keeps nothing for a channel. The first hit the buff hears uses the charge as the hit
lands. Weakness Analyzer's charge goes with the first Arcane Missiles missile that crits, mid-channel.
