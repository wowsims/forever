package priest

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func (priest *Priest) registerVampiricEmbrace(_ int32, rank *spelldata.Spell) {
	healFraction := rank.EffectN(1).Percent()
	// "You receive $s2% increased healing on yourself from this effect": the priest's own heal only.
	selfHealMultiplier := 1 + rank.EffectN(2).Percent()
	healingBySource := make(map[*core.Spell]*core.Spell)

	veAuras := priest.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.RegisterAura(spelldata.AuraConfig(rank, spelldata.RankLabel(rank, &priest.Unit)))
	})

	// The party heal 15290 the debuff casts, a heal with no base of its own on the caster's party.
	// TODO: Read the heal off spell 15290 once the store carries it.
	priest.OnSpellRegistered(func(sourceSpell *core.Spell) {
		// The same Shadow spells the trigger below hears; heals, the Vampiric Embrace heal among them, deal no damage.
		if !sourceSpell.SpellSchool.Matches(core.SpellSchoolShadow) || sourceSpell.ProcMask.Matches(core.ProcMaskWhiteHit) ||
			sourceSpell.Flags.Matches(core.SpellFlagHelpful) {
			return
		}

		tag := sourceSpell.ActionID.SpellID
		if tag == 0 {
			tag = -sourceSpell.ActionID.ItemID // An item effect without a spell id.
		}
		healingBySource[sourceSpell] = priest.RegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: 15290, Tag: tag},
			SourceActionID:   sourceSpell.ActionID,
			SpellSchool:      core.SpellSchoolShadow,
			DefenseType:      core.DefenseTypeMagic,
			ProcMask:         core.ProcMaskSpellHealing,
			Flags:            core.SpellFlagHelpful | core.SpellFlagPassiveSpell | core.SpellFlagNoOnCastComplete,
			DamageMultiplier: 1,
			ThreatMultiplier: 1, // TODO: Verify in game whether the heal causes threat.
		})
	})

	priest.MakeProcTriggerAura(core.ProcTrigger{
		Name:               "Vampiric Embrace Heal",
		Callback:           core.CallbackOnSpellHitDealt | core.CallbackOnPeriodicDamageDealt,
		ProcMaskExclude:    core.ProcMaskWhiteHit, // A Shadow wand's Shoot heals nothing (EV-0242).
		RequireDamageDealt: true,
		CanProcFromProcs:   true,
		// The tooltip's "Shadow spell damage you deal": every Shadow spell, racials and item procs included (EV-0242).
		ExtraCondition: func(_ *core.Simulation, spell *core.Spell, result *core.SpellResult) bool {
			return spell.SpellSchool.Matches(core.SpellSchoolShadow) && veAuras.Get(result.Target).IsActive()
		},
		// Each party member's heal is a heal of its own, which on-heal listeners hear one by one.
		Handler: func(sim *core.Simulation, sourceSpell *core.Spell, result *core.SpellResult) {
			heal := healingBySource[sourceSpell]
			if heal == nil {
				return
			}

			amount := result.Damage * healFraction
			for _, agent := range priest.Party.PlayersAndPets {
				member := &agent.GetCharacter().Unit
				if member.IsEnabled() {
					heal.CalcAndDealHealing(sim, member, amount*core.TernaryFloat64(member == &priest.Unit, selfHealMultiplier, 1), heal.OutcomeHealing)
				}
			}
		},
	})

	config := spelldata.SpellConfig(&priest.Unit, rank, spelldata.Magic(core.ProcMaskSpellDamage))
	alwaysHits := rank.AlwaysHits()

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		outcome := spell.OutcomeMagicHit
		if alwaysHits {
			outcome = spell.OutcomeAlwaysHit
		}
		result := spell.CalcAndDealOutcome(sim, target, outcome)
		if result.Landed() {
			veAuras.Get(target).Activate(sim)
		}
	}
	config.RelatedAuraArrays = veAuras.ToMap()

	priest.VampiricEmbrace = priest.RegisterSpell(config)
}
