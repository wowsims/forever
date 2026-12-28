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
	// Healing Touch's and Regrowth's direct heals, and the Rejuvenation, Regrowth and Wild Growth ticks.
	// Swiftmend, Tranquility's ticks and Bloom are out of its reach (EV-0274).
	spelldata.ParseStatic(&druid.Character, spellData.GiftOfNature.Rank(druid.Talents.GiftOfNature))
	druid.applyBloom()

	// Tier 4
	// The mana cost of Healing Touch and Tranquility.
	spelldata.ParseStatic(&druid.Character, spellData.TranquilSpirit.Rank(druid.Talents.TranquilSpirit))
	// Rejuvenation's ticks, multiplied with Gift of Nature and Genesis (EV-0274).
	spelldata.ParseStatic(&druid.Character, spellData.ImprovedRejuvenation.Rank(druid.Talents.ImprovedRejuvenation))
	druid.applySwiftmend()

	// Tier 5
	druid.applyNaturesSwiftness()
	spelldata.ParseStatic(&druid.Character, spellData.LivingSpirit.Rank(druid.Talents.LivingSpirit))
	// Tranquility's threat and cooldown.
	spelldata.ParseStatic(&druid.Character, spellData.ImprovedTranquility.Rank(druid.Talents.ImprovedTranquility))

	// Tier 6
	// Regrowth's crit chance, which its ticks take as well as its direct heal (EV-0274).
	spelldata.ParseStatic(&druid.Character, spellData.ImprovedRegrowth.Rank(druid.Talents.ImprovedRegrowth))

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

// The heal on a Rejuvenation or Regrowth expiry registers with the heals, in registerBloom (EV-0274).
func (druid *Druid) applyBloom() {}

// The spell registers with the heals, in registerSwiftmend (EV-0274).
func (druid *Druid) applySwiftmend() {}

// The heal registers in RegisterHealingSpells. Each cast rolls Omen of Clarity once for each target it
// lands on, in registerOmenOfClarity (EV-0020). The owner rules that this covers every rank.
func (druid *Druid) applyWildGrowth() {}
