package forever

import (
	"time"

	"github.com/wowsims/forever/sim/common/shared"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Cannonball Runner
// https://www.wowhead.com/forever/item=13382/cannonball-runner
//
// Use: Summons a Scarlet Cannon that fires at targets, dealing 112 Holy damage. This effect deals 2 times as much
// damage to Undead enemies.
//
// The Scarlet Cannon 11199 that 6251 summons. Spell timing and hits in EV-0288.
var scarletCannon = shared.GuardianCreature{
	Name: "Scarlet Cannon",
	Casts: []shared.GuardianCast{{
		FirstMax:   800 * time.Millisecond,
		WaitMin:    600 * time.Millisecond,
		WaitMax:    640 * time.Millisecond,
		FirstLabel: "Cannon Fire First",
		WaitLabel:  "Cannon Fire Wait",
		Config:     cannonFire,
	}},
}

// Every hit lands, and the logs' crits deal a normal hit's damage (EV-0288).
func cannonFire(cannon *shared.Guardian) core.SpellConfig {
	row := spelldata.MustFind(17501)
	damage := row.DamageEffect()
	config := spelldata.SpellConfig(&cannon.Unit, row, spelldata.Magic(core.ProcMaskSpellDamage))
	config.VersusBonus = shared.RegisterVersus(&cannon.Character, core.ActionID{ItemID: 13382}, proto.VersusEffectKind_VersusEffectKindDamage, row)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		spell.CalcAndDealAoeDamageWithVariance(sim, spell.OutcomeAlwaysHit, func(sim *core.Simulation, _ *core.Spell) float64 {
			return damage.RollAt(sim, cannon.Level)
		})
	}
	return config
}
