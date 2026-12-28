package priest

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (priest *Priest) registerPrayerOfHealing(_ int32, rank *spelldata.Spell) {
	heal := rank.HealEffect()

	config := spelldata.SpellConfig(&priest.Unit, rank, spelldata.Magic(core.ProcMaskSpellHealing))
	config.ClassSpellMask = PriestSpellPrayerOfHealing
	config.BonusCoefficient *= core.HealCoefficientShare(priest.Level, int32(rank.MaxLevel))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		party := priest.Party
		if targetAgent := priest.Env.Raid.GetPlayerFromUnit(target); targetAgent != nil {
			party = targetAgent.GetCharacter().Party
		}

		// Every member of the target's party and their pets, guardians left out, with no cap on the count (EV-0242).
		targets := make([]*core.Unit, 0, len(party.PlayersAndPets))
		for _, agent := range party.PlayersAndPets {
			if pet, isPet := agent.(core.PetAgent); isPet && pet.GetPet().IsGuardian() {
				continue
			}
			if member := &agent.GetCharacter().Unit; member.IsEnabled() {
				targets = append(targets, member)
			}
		}

		if priest.PrayerOfHealingMode == proto.PrayerOfHealingMode_Dynamic && len(targets) > 1 {
			count := 1 + int(sim.RandomFloat("Prayer of Healing target count")*float64(len(targets)))
			for i := len(targets) - 1; i > 0; i-- {
				j := int(sim.RandomFloat("Prayer of Healing target selection") * float64(i+1))
				targets[i], targets[j] = targets[j], targets[i]
			}
			targets = targets[:count]
		}

		for _, target := range targets {
			spell.CalcAndDealHealing(sim, target, heal.Roll(sim), spell.OutcomeHealingCrit)
		}
	}

	priest.RegisterSpell(config)
}
