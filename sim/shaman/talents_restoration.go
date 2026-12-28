package shaman

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (shaman *Shaman) registerRestorationTalents() {
	// Tier 1
	spelldata.ParseStatic(&shaman.Character, spellData.ImprovedHealingWave.Rank(shaman.Talents.ImprovedHealingWave))
	spelldata.ParseStatic(&shaman.Character, spellData.TidalFocus.Rank(shaman.Talents.TidalFocus))

	// Tier 2
	spelldata.ParseStatic(&shaman.Character, spellData.Mindfulness.Rank(shaman.Talents.Mindfulness))
	spelldata.ParseStatic(&shaman.Character, spellData.NaturalGrace.Rank(shaman.Talents.NaturalGrace))
	spelldata.ParseStatic(&shaman.Character, spellData.TotemicFocus.Rank(shaman.Talents.TotemicFocus))
	// Effect 3, the health and mana Reincarnation restores, is skipped by the parse.
	spelldata.ParseStatic(&shaman.Character, spellData.ImprovedReincarnation.Rank(shaman.Talents.ImprovedReincarnation))

	// Tier 3
	// Ancestral Healing (16176) raises the healed target's armor through Ancestral Fortitude (16177).
	//
	// TODO: To be implemented as a buff on the receiver, the way Inspiration is in core/buffs.
	// The chance a hit does not push back a hardcast of the healing spells its class flags name.
	spelldata.ParseStatic(&shaman.Character, spellData.HealingFocus.Rank(shaman.Talents.HealingFocus))
	// Water Shield (408510): shields.go, registerWaterShieldSpell

	// Tier 4
	spelldata.ParseStatic(&shaman.Character, spellData.TidalMastery.Rank(shaman.Talents.TidalMastery))
	shaman.applyManaTideTotem()

	// Tier 5
	spelldata.ParseStatic(&shaman.Character, spellData.HealingWay.Rank(shaman.Talents.HealingWay))
	shaman.applyNaturesSwiftness()

	// Tier 6
	spelldata.ParseStatic(&shaman.Character, spellData.Purification.Rank(shaman.Talents.Purification))

	// Tier 7
	shaman.applyRiptide()
}

var manaTideTotemRank = spellData.ManaTideTotem.Highest()

// The talent teaches Mana Tide Totem, a water totem, so it takes down Mana Spring.
func (shaman *Shaman) applyManaTideTotem() {
	if !shaman.Talents.ManaTideTotem {
		return
	}

	manaTideTotem := shaman.registerBuffTotem(manaTideTotemRank, WaterTotem,
		buffs.NewSpellDataManaTideTotemsAura(&shaman.Unit, true, 0))

	shaman.AddMajorCooldown(core.MajorCooldown{
		Spell: manaTideTotem,
		Type:  core.CooldownTypeMana,
	})
}

var naturesSwiftnessRank = spellData.NaturesSwiftness.Highest()

func (shaman *Shaman) applyNaturesSwiftness() {
	if !shaman.Talents.NaturesSwiftness {
		return
	}

	// The spell's mod makes the spells it reaches instant, and the next one cast uses the charge.
	consumes := naturesSwiftnessRank.EffectN(1).ClassFlags

	config := spelldata.AuraConfig(naturesSwiftnessRank)
	config.OnCastComplete = func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
		if consumes.Reaches(spell) {
			aura.Deactivate(sim)
		}
	}
	nsAura := shaman.RegisterAura(config)
	spelldata.ParseEffects(&shaman.Character, nsAura, naturesSwiftnessRank)

	spellConfig := spelldata.SpellConfig(&shaman.Unit, naturesSwiftnessRank)
	spellConfig.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		nsAura.Activate(sim)
	}
	spellConfig.RelatedSelfBuff = nsAura

	shaman.AddMajorCooldown(core.MajorCooldown{
		Spell: shaman.RegisterSpell(spellConfig),
		Type:  core.CooldownTypeDPS,
	})
}

// The talent teaches Riptide (408521).
func (shaman *Shaman) applyRiptide() {
	if shaman.Talents.Riptide {
		shaman.registerRiptide()
	}
}
