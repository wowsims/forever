package shaman

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (shaman *Shaman) registerHealingStreamTotemSpell() {
	rank := spellData.HealingStreamTotem.Highest()
	healRow := spellData.HealingStreamTotemTriggered.Rank(rank.RankNumber())
	tick := healRow.EffectN(1)
	config := spelldata.SpellConfig(&shaman.Unit, healRow, spelldata.Magic(core.ProcMaskEmpty), spelldata.Proc())
	config.BonusCoefficient = tick.Coeff()
	config.DamageMultiplier *= 1 + spellData.RestorativeTotems.Rank(shaman.Talents.RestorativeTotems).EffectN(2).Percent()
	heal := shaman.RegisterSpell(config)
	outcome := heal.OutcomeHealingNoHitCounter
	if healRow.PeriodicCanCrit() {
		outcome = heal.OutcomeHealingCritNoHitCounter
	}

	aura := shaman.RegisterAura(core.Aura{
		Label:    rank.Name,
		ActionID: core.ActionID{SpellID: rank.ID},
	})
	var ticks *core.PendingAction
	aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
		// Party members in the simulated roster are in range of the totem.
		ticks = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: tick.Period(),
			OnAction: func(sim *core.Simulation) {
				for _, agent := range shaman.Party.Players {
					target := &agent.GetCharacter().Unit
					result := heal.CalcHealing(sim, target, tick.Average(), outcome)
					heal.DealPeriodicHealing(sim, result)
				}
			},
		})
	})
	aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
		if ticks != nil {
			ticks.Cancel(sim)
			ticks = nil
		}
	})
	shaman.HealingStreamTotem = shaman.registerBuffTotem(rank, WaterTotem, aura)
}
