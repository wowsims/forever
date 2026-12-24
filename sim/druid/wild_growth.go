package druid

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Wild Growth (talent)
// https://www.wowhead.com/forever/spell=1238215
//
// Heals for 679 over 7 sec, more at first and less as it runs out.
//
// It heals the target's party, the players and pets that are present (partyOf). Tick k of 7 heals the
// tick's amount plus (4 - k) sevenths of the tick's base, both under the tick's multipliers (EV-0274).
func (druid *Druid) registerWildGrowth(_ int32, rank *spelldata.Spell) {
	tick := rank.PeriodicEffect()
	base := tick.Average()
	ticks := float64(rank.Duration() / tick.Period())

	config := spelldata.SpellConfig(&druid.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.Hot = spelldata.DotConfig(rank, tick, spelldata.RankLabel(rank, &druid.Unit))
	config.Hot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
		step := (ticks+1)/2 - float64(dot.TickCount())
		dot.Spell.CalcAndDealPeriodicHealing(sim, target, base*(1+step/ticks), dot.Spell.OutcomeTickHealingCrit)
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		members := druid.partyOf(druid.healTarget(target))
		druid.wildGrowthReach = int32(len(members))
		for _, member := range members {
			spell.Hot(member).Apply(sim)
		}
	}

	druid.RegisterSpell(config)
}

// The members of the unit's party that a party heal reaches: the players and pets that are present.
func (druid *Druid) partyOf(unit *core.Unit) []*core.Unit {
	party := druid.Party
	if agent := druid.Env.Raid.GetPlayerFromUnit(unit); agent != nil {
		party = agent.GetCharacter().Party
	}
	members := make([]*core.Unit, 0, len(party.PlayersAndPets))
	for _, agent := range party.PlayersAndPets {
		if member := &agent.GetCharacter().Unit; member.IsEnabled() {
			members = append(members, member)
		}
	}
	return members
}
