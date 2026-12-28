package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

func (druid *Druid) registerRestorationTalents() {
	// Tier 1
	// The chance a hit does not push back a hardcast of the spells its class flags name.
	spelldata.ParseStatic(&druid.Character, spellData.NaturesFocus.Rank(druid.Talents.NaturesFocus))
	druid.applyHeartOfTheWild()

	// Tier 2
	spelldata.ParseStatic(&druid.Character, spellData.Naturalist.Rank(druid.Talents.Naturalist))
	spelldata.ParseStatic(&druid.Character, spellData.Reflection.Rank(druid.Talents.Reflection))
	spelldata.ParseStatic(&druid.Character, spellData.NaturalShapeshifter.Rank(druid.Talents.NaturalShapeshifter))

	// Tier 3
	spelldata.ParseStatic(&druid.Character, spellData.Subtlety.Rank(druid.Talents.Subtlety))
	druid.applyGiftOfNature()
	druid.applyBloom()

	// Tier 4
	druid.applyTranquilSpirit()
	druid.applyImprovedRejuvenation()
	druid.applySwiftmend()

	// Tier 5
	druid.applyNaturesSwiftness()
	spelldata.ParseStatic(&druid.Character, spellData.LivingSpirit.Rank(druid.Talents.LivingSpirit))
	druid.applyImprovedTranquility()

	// Tier 6
	druid.applyImprovedRegrowth()

	// Tier 7
	druid.applyWildGrowth()
}

func (druid *Druid) applyHeartOfTheWild() {
	if druid.Talents.HeartOfTheWild == 0 {
		return
	}
	// The bear Stamina ($s2) and cat Strength ($s3) are dummies the forms carry.
	spelldata.ParseStatic(&druid.Character, spellData.HeartOfTheWild.Rank(druid.Talents.HeartOfTheWild))
	row := spellData.HeartOfTheWild.Rank(druid.Talents.HeartOfTheWild)
	strength := druid.NewDynamicMultiplyStat(stats.Strength, 1+row.EffectN(3).Percent())
	if druid.CatFormAura != nil {
		druid.CatFormAura.AttachStatDependency(strength)
	}
	stamina := druid.NewDynamicMultiplyStat(stats.Stamina, 1+row.EffectN(2).Percent())
	for _, aura := range []*core.Aura{druid.BearFormAura, druid.DireBearFormAura} {
		if aura != nil {
			aura.AttachStatDependency(stamina)
		}
	}
}

// TODO: To be implemented. Needs the Forever tooltip and a spellData ladder before
// the effect can be modelled.
//
// The heals it reaches in EV-0274.
func (druid *Druid) applyGiftOfNature() {
	if druid.Talents.GiftOfNature == 0 {
		return
	}
}

// TODO: To be implemented. The heal on a Rejuvenation or Regrowth expiry needs those heals, which
// the sim does not register.
//
// Amount and trigger in EV-0274.
func (druid *Druid) applyBloom() {
	if !druid.Talents.Bloom {
		return
	}
}

// TODO: To be implemented. Needs the Forever tooltip and a spellData ladder before
// the effect can be modelled.
func (druid *Druid) applyTranquilSpirit() {
	if druid.Talents.TranquilSpirit == 0 {
		return
	}
}

// TODO: To be implemented. Needs the Forever tooltip and a spellData ladder before
// the effect can be modelled.
//
// Multiplier in EV-0274.
func (druid *Druid) applyImprovedRejuvenation() {
	if druid.Talents.ImprovedRejuvenation == 0 {
		return
	}
}

// TODO: To be implemented. Needs the Forever tooltip and a spellData ladder before
// the effect can be modelled.
//
// Heal amount and choice in EV-0274.
func (druid *Druid) applySwiftmend() {
	if !druid.Talents.Swiftmend {
		return
	}
}

// TODO: To be implemented. Needs the Forever tooltip and a spellData ladder before
// the effect can be modelled.
func (druid *Druid) applyImprovedTranquility() {
	if druid.Talents.ImprovedTranquility == 0 {
		return
	}
}

// TODO: To be implemented. Needs the Forever tooltip and a spellData ladder before
// the effect can be modelled.
//
// Crit on the ticks in EV-0274.
func (druid *Druid) applyImprovedRegrowth() {
	if druid.Talents.ImprovedRegrowth == 0 {
		return
	}
}

// TODO: To be implemented. Needs the Forever tooltip and a spellData ladder before
// the effect can be modelled.
//
// Each cast rolls Omen of Clarity once for each target it lands on (EV-0020).
// The owner rules that this covers every rank.
// Tick step in EV-0274.
func (druid *Druid) applyWildGrowth() {
	if !druid.Talents.WildGrowth {
		return
	}
}
