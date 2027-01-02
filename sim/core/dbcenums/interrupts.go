package dbcenums

// SpellInterrupts.InterruptFlags bits.
const (
	// Damage taken while casting pushes the cast back. The bombs state 0x5 without it, and the
	// grenades and dynamite have no row at all.
	SPELL_INTERRUPT_FLAG_PUSHBACK uint32 = 0x2

	// The cast resets the auto attack timers.
	SPELL_INTERRUPT_FLAG_AUTO_ATTACK uint32 = 0x8
)

// SpellInterrupts.ChannelInterruptFlags bits.
const (
	// Moving ends the channel.
	CHANNEL_INTERRUPT_FLAG_MOVING uint32 = 0x8

	// Damage taken while channeling cuts the channel short.
	CHANNEL_INTERRUPT_FLAG_DAMAGE_CHANNEL_DURATION uint32 = 0x4000
)
