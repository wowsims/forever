package paladin

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (paladin *Paladin) registerAuras() {
	paladin.registerDevotionAura()
	paladin.registerRetributionAura()
	paladin.registerConcentrationAura()
	paladin.registerFireResistanceAura()
	paladin.registerFrostResistanceAura()
	paladin.registerShadowResistanceAura()
}

// The rank of a paladin aura as sim/core/buffs wants it: the spell the paladin cast and its rank.
func auraRank(rank *spelldata.Spell) buffs.PaladinAuraRank {
	return buffs.PaladinAuraRank{SpellID: rank.ID, Rank: rank.RankNumber()}
}

// Every rank of an aura: its buff and the spell that casts it.
func (paladin *Paladin) registerAuraRanks(ladder spelldata.Ladder, newAura func(*core.Character, buffs.PaladinAuraRank) *core.Aura, classMask int64) {
	ladder.Each(func(_ int32, rank *spelldata.Spell) {
		paladin.registerAuraSpell(rank, newAura(&paladin.Character, auraRank(rank)), classMask)
	})
}

// The castable aura spell. The aura it turns on already sits in PaladinAuraCategory, so one cast
// replaces the last.
func (paladin *Paladin) registerAuraSpell(rank *spelldata.Spell, aura *core.Aura, classMask int64) {
	config := spelldata.SpellConfig(&paladin.Unit, rank, spelldata.Flags(core.SpellFlagAPL), spelldata.SelfBuff(aura))
	config.ProcMask = core.ProcMaskEmpty
	config.ClassSpellMask = classMask
	paladin.RegisterSpell(config)
}
