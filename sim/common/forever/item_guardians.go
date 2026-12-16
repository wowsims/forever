package forever

import (
	"time"

	"github.com/wowsims/forever/sim/common/shared"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// The guardians item summons put up, by the creature id the summon's E_SUMMON names: what the game files do not
// state, measured in logs. A use item whose creature has no entry here keeps only its stats. A summon on a proc or a
// set bonus is wired by hand, and its creature is listed here as well.
var GuardianCreatures = map[int32]shared.GuardianCreature{
	8776:   emeraldDragonWhelp, // Dragon's Call, EV-0021
	8836:   battleChicken,      // Gnomish Battle Chicken, EV-0241
	11199:  scarletCannon,      // Cannonball Runner, EV-0288
	11200:  summonedSkeleton,   // Book of the Dead, EV-0217
	12473:  arcaniteDragonling, // Arcanite Dragonling, EV-0270
	269862: onyxiaWhelpling,    // Matron's Call, EV-0307
	277729: arcaneElemental,    // Violet Sorcerer's Vestments, EV-0169
}

// A guardian's bolt whose base points are a percent of the creature dps for the caster's level (EV-0021), which is
// what the spell's creature level scaling attribute (0x80000 on Attributes 0) means.
// The cast takes no cost.
func creatureDpsBolt(spellID int32) func(guardian *shared.Guardian) core.SpellConfig {
	return func(guardian *shared.Guardian) core.SpellConfig {
		row := spelldata.MustFind(spellID)
		baseDamage := row.DamageEffect().Percent() * guardian.CreatureStats().AutoAttackDps
		config := spelldata.SpellConfig(&guardian.Unit, row, spelldata.Magic(core.ProcMaskSpellDamage))
		config.ManaCost = core.ManaCostOptions{}
		// A base that is a share of the creature's damage rather than base points rolls by the Variance as a whole.
		config.WholeHitVariance, config.BonusVariance = config.BonusVariance, 0
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			result := spell.CalcDamage(sim, target, baseDamage, spell.OutcomeMagicHitAndCrit)
			spell.DealDamageAfterTravel(sim, result)
		}
		return config
	}
}

// Book of the Dead 13353: "Summons a Skeleton that will protect you for 1min."
// Health, armor and swing in EV-0217.
var summonedSkeleton = shared.GuardianCreature{
	Name:   "Summoned Skeleton",
	Health: 1.0,
	Armor:  1.0,
	Swing:  shared.GuardianSwing{Share: 1.0, Speed: 2.0, Variance: 0.14},
}

// The Battle Chicken 8836 that Gnomish Battle Chicken's 13166 summons. Health, armor, swing and spell timing in
// EV-0241.
var battleChicken = shared.GuardianCreature{
	Name:  "Battle Chicken",
	Armor: 1.0,
	Swing: shared.GuardianSwing{Damage: 1, Speed: 2.0},
	Casts: []shared.GuardianCast{{
		FirstMax:   15 * time.Second,
		FirstLabel: "Battle Squawk First",
		Config:     shared.GuardianBuff(23060),
	}, {
		FirstMax:   30 * time.Second,
		WaitMin:    15 * time.Second,
		WaitMax:    30 * time.Second,
		FirstLabel: "Chicken Fury First",
		WaitLabel:  "Chicken Fury Wait",
		Config:     shared.GuardianBuff(13168),
	}},
}
