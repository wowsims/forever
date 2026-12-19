package encounters

import (
	"time"

	"github.com/wowsims/forever/sim/core"
)

const umbrinothDoomDispelDelay = 2 * time.Second

func (ai *umbrinothAI) registerMarkDamage() {
	ai.chaosFlames = ai.boss.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: 1295809},
		SpellSchool:      core.SpellSchoolFire,
		ProcMask:         core.ProcMaskSpellDamage,
		Flags:            core.SpellFlagFullResistanceTicks,
		DamageMultiplier: 1,
		Dot: core.DotConfig{
			Aura:          core.Aura{Label: "Legion Flames"},
			TickLength:    time.Second,
			NumberOfTicks: 8,
			OnTick: func(sim *core.Simulation, tank *core.Unit, dot *core.Dot) {
				dot.Spell.CalcAndDealPeriodicDamage(sim, tank, 344, dot.OutcomeTick)
			},
		},
	})
	ai.doomSplash = ai.boss.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: 1296053},
		SpellSchool:      core.SpellSchoolShadow,
		DefenseType:      core.DefenseTypeMagic,
		ProcMask:         core.ProcMaskSpellDamage,
		DamageMultiplier: 1,
	})
}

func (ai *umbrinothAI) castMarkDamage(sim *core.Simulation, tank *core.Unit) {
	// Exposure to the ground flames and dispel splash follows the tank hits per mark (EV-0317).
	if sim.Proc(0.73, "Legion Flames on tank") {
		ai.chaosFlames.Dot(tank).Apply(sim)
	}
	if sim.Proc(0.51, "Mark of Doom splash on tank") {
		sim.AddPendingAction(core.NewDelayedAction(core.DelayedActionOptions{
			DoAt: sim.CurrentTime + umbrinothDoomDispelDelay,
			OnAction: func(sim *core.Simulation) {
				if ai.boss.IsEnabled() && tank.IsEnabled() {
					spell := ai.doomSplash
					spell.CalcAndDealDamage(sim, tank, sim.RollWithLabel(2304, 2532, "Mark of Doom damage"), spell.OutcomeEnemySpellHit)
				}
			},
		}))
	}
}
