package forever

import (
	"time"

	"github.com/wowsims/forever/sim/common/shared"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

// The Arcanite Dragonling 12473 that Arcanite Dragonling's 19804 summons. Health, armor, swing and spell timing in
// EV-0270. Flame Buffet comes first when both spells are due.
var arcaniteDragonling = shared.GuardianCreature{
	Name:   "Arcanite Dragonling",
	Health: 700.0 / 4365, // 700 at level 60
	Armor:  1.0,
	Swing:  shared.GuardianSwing{Damage: 115, Speed: 2.0},
	Casts: []shared.GuardianCast{{
		FirstMin:   6 * time.Second,
		FirstMax:   24 * time.Second,
		WaitMin:    7 * time.Second,
		WaitMax:    20 * time.Second,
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

// A landed hit adds a stack of the spell's debuff after its own damage. Each stack raises the damage every caster's
// spells of the debuff's school take by its amount at the spell's coefficient, and the dragonlings of every owner
// stack one debuff on a target.
func flameBuffet(dragonling *shared.Guardian) core.SpellConfig {
	row := spelldata.MustFind(9658)
	hit, taken := row.DamageEffect(), row.FirstAura(dbcenums.A_MOD_DAMAGE_TAKEN)
	perStack := taken.AverageAt(dragonling.Level)
	var schools []stats.SchoolIndex
	for school := core.SpellSchoolHoly; school <= core.SpellSchoolArcane; school <<= 1 {
		if taken.Misc&int32(school) != 0 {
			schools = append(schools, school.SchoolIndex())
		}
	}
	debuffs := dragonling.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		config := spelldata.AuraConfig(row)
		config.OnStacksChange = func(_ *core.Aura, _ *core.Simulation, oldStacks, newStacks int32) {
			for _, i := range schools {
				target.PseudoStats.SchoolBonusSpellDamage[i] += perStack * float64(newStacks-oldStacks)
			}
		}
		return target.GetOrRegisterAura(config)
	})

	config := spelldata.SpellConfig(&dragonling.Unit, row, spelldata.Magic(core.ProcMaskSpellDamage))
	// The roll spreads the base points alone, not the level's gain on top (EV-0270).
	config.DirectVariance = 0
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

// The cone in front of the dragonling, which faces its target in melee range, reaches every enemy.
func flameBreath(dragonling *shared.Guardian) core.SpellConfig {
	row := spelldata.MustFind(8873)
	damage := row.DamageEffect().AverageAt(dragonling.Level)
	config := spelldata.SpellConfig(&dragonling.Unit, row, spelldata.Magic(core.ProcMaskSpellDamage))
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.CalcAndDealAoeDamage(sim, damage, spell.OutcomeMagicHitAndCrit)
	}
	return config
}
