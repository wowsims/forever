package forever

import (
	"time"

	"github.com/wowsims/forever/sim/common/shared"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/buffs"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// The Arcanite Dragonling 12473 that Arcanite Dragonling's 19804 summons. Health, armor, swing and spell timing in
// EV-0270. When both spells are due, Flame Buffet comes first.
var arcaniteDragonling = shared.GuardianCreature{
	Name:   "Arcanite Dragonling",
	Health: 700 / core.CreatureHealthMaxLevel,
	Armor:  1.0,
	Swing:  shared.GuardianSwing{Damage: 115, Speed: 2.0},
	Casts: []shared.GuardianCast{{
		FirstMin:   buffs.FlameBuffetFirstMin,
		FirstMax:   buffs.FlameBuffetFirstMax,
		WaitMin:    buffs.FlameBuffetWaitMin,
		WaitMax:    buffs.FlameBuffetWaitMax,
		FirstLabel: "Flame Buffet First",
		WaitLabel:  "Flame Buffet Wait",
		Config:     flameBuffet,
	}, {
		FirstMin:   2 * time.Second,
		FirstMax:   65 * time.Second,
		WaitMin:    40 * time.Second,
		WaitMax:    60 * time.Second,
		FirstLabel: "Flame Breath First",
		WaitLabel:  "Flame Breath Wait",
		Config:     flameBreath,
	}},
}

func flameBuffet(dragonling *shared.Guardian) core.SpellConfig {
	row := spelldata.MustFind(9658)
	hit := row.DamageEffect()
	debuffs := dragonling.NewEnemyAuraArray(buffs.NewFlameBuffetAura)

	config := spelldata.SpellConfig(&dragonling.Unit, row, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcAndDealDamage(sim, target, hit.RollAt(sim, dragonling.Level), spell.OutcomeMagicHitAndCrit)
		if result.Landed() {
			debuff := debuffs.Get(target)
			debuff.Activate(sim)
			debuff.AddStack(sim)
		}
	}
	return config
}

// The cone in front of the dragonling, which faces its target in melee range, reaches the enemies around that target.
func flameBreath(dragonling *shared.Guardian) core.SpellConfig {
	row := spelldata.MustFind(8873)
	damage := row.DamageEffect().AverageAt(dragonling.Level)
	config := spelldata.SpellConfig(&dragonling.Unit, row, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.CalcAndDealAoeDamage(sim, damage, spell.OutcomeMagicHitAndCrit)
	}
	return config
}
