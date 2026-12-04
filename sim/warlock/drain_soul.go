package warlock

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Every trainer rank, for downranking, with rank 4 last.
// Effect 1 (A_CHANNEL_DEATH_ITEM) returns a Soul Shard when the target dies with the channel on it,
// whoever lands the killing blow. The spell's PROC_FLAG_KILL at 0% chance grants nothing itself; Soul
// Harvest reads that kill.
// TODO: The tooltip's chance of a Soul Shard from a target Drain Soul damages has nothing in the game files behind it and is not modelled.
func (warlock *Warlock) registerDrainSoul() {
	spellData.DrainSoul.Trained().Each(func(_ int32, rankedSpell *spelldata.Spell) {
		warlock.DrainSoul = warlock.registerDrainSoulRank(rankedSpell)
		warlock.drainSouls = append(warlock.drainSouls, warlock.DrainSoul)
	})

	warlock.MakeProcTriggerAura(core.ProcTrigger{
		Name:     "Drain Soul - Soul Shard",
		Callback: core.CallbackOnTargetDies,
		ExtraCondition: func(_ *core.Simulation, _ *core.Spell, result *core.SpellResult) bool {
			return anyActiveOn(warlock.drainSouls, result.Target)
		},
		Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			warlock.gainSoulShard(sim)
		},
	})
}

func (warlock *Warlock) registerDrainSoulRank(rankedSpell *spelldata.Spell) *core.Spell {
	drainSoulTick := rankedSpell.PeriodicEffect()

	config := warlock.soulSiphonChannelConfig(rankedSpell, drainSoulTick, nil)
	config.ClassSpellMask = WarlockSpellDrainSoul

	return warlock.RegisterSpell(config)
}
