package shared

import (
	"fmt"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// An on-use item whose spell restores the wearer's mana, rage or energy, at once or over time. Each aura
// the spell triggers on the wearer goes up with the gain. The cooldown manager uses it once the whole
// gain fits under the bar's maximum.
func NewSpellDataEnergizeOnUse(itemID int32) {
	registerSpellDataOnUseCooldown(itemID, func(character *core.Character, row *spelldata.Spell) (core.SpellConfig, core.MajorCooldown, bool) {
		effect := row.ProcEnergizeEffect()
		power := dbcenums.PowerType(effect.Misc)
		bar, ok := energizedBarOf(character, power, core.ActionID{ItemID: itemID})
		if !ok {
			return core.SpellConfig{}, core.MajorCooldown{}, false
		}

		amountBonus, _ := row.AreaBonus()
		area := character.RegisterArea(core.ActionID{ItemID: itemID}, proto.VersusEffectKind_VersusEffectKindRestore, amountBonus)
		amount := func(sim *core.Simulation) float64 {
			return barAmount(power, effect.Roll(sim)*area)
		}

		var triggered []*core.Aura
		for _, trigger := range WearerAuraTriggers(row) {
			buff := trigger.Trigger()
			triggered = append(triggered, spelldata.RegisterBuff(character, buff))
		}
		activateTriggered := func(sim *core.Simulation) {
			for _, aura := range triggered {
				aura.Activate(sim)
			}
		}

		config := spelldata.SpellConfig(&character.Unit, row)
		ticks := 1.0
		if effect.Aura == dbcenums.A_PERIODIC_ENERGIZE {
			config.Hot = spelldata.DotConfig(row, effect)
			config.Hot.SelfOnly = true
			config.Hot.OnTick = func(sim *core.Simulation, _ *core.Unit, _ *core.Dot) {
				bar.add(sim, amount(sim), bar.metrics)
			}
			config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
				spell.SelfHot().Apply(sim)
				activateTriggered(sim)
			}
			ticks = float64(config.Hot.NumberOfTicks)
		} else {
			config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
				bar.add(sim, amount(sim), bar.metrics)
				activateTriggered(sim)
			}
		}

		whole := barAmount(power, effect.Max()*area*ticks)

		return config, core.MajorCooldown{
			Type: bar.cdType,
			ShouldActivate: func(_ *core.Simulation, _ *core.Character) bool {
				return bar.room() >= whole
			},
		}, true
	})
}

// The on-use spell's E_TRIGGER_SPELL effects whose spell puts auras on the wearer.
func WearerAuraTriggers(row *spelldata.Spell) []*spelldata.Effect {
	var triggers []*spelldata.Effect
	for i := range row.Effects {
		e := &row.Effects[i]
		if e.Type == dbcenums.E_TRIGGER_SPELL && LandsOnTheUser(e) && putsAurasOnTheUser(e.Trigger()) {
			triggers = append(triggers, e)
		}
	}
	return triggers
}

// The bar a gain fills: the room left in it, the character's own gain on it metered under the item,
// and the cooldown type core files a gain of that bar under.
type energizedBar struct {
	room    func() float64
	add     func(*core.Simulation, float64, *core.ResourceMetrics)
	metrics *core.ResourceMetrics
	cdType  core.CooldownType
}

func energizedBarOf(character *core.Character, power dbcenums.PowerType, actionID core.ActionID) (energizedBar, bool) {
	switch {
	case power == dbcenums.POWER_MANA && character.HasManaBar():
		return energizedBar{
			room:    func() float64 { return character.MaxMana() - character.CurrentMana() },
			add:     character.AddMana,
			metrics: character.NewManaMetrics(actionID),
			cdType:  core.CooldownTypeMana,
		}, true
	case power == dbcenums.POWER_RAGE && character.HasRageBar():
		return energizedBar{
			room:    func() float64 { return character.MaximumRage() - character.CurrentRage() },
			add:     character.AddRage,
			metrics: character.NewRageMetrics(actionID),
			cdType:  core.CooldownTypeDPS,
		}, true
	case power == dbcenums.POWER_ENERGY && character.HasEnergyBar():
		return energizedBar{
			room:    func() float64 { return character.MaximumEnergy() - character.CurrentEnergy() },
			add:     character.AddEnergy,
			metrics: character.NewEnergyMetrics(actionID),
			cdType:  core.CooldownTypeDPS,
		}, true
	}
	return energizedBar{}, false
}

// One roll of the effect's gain into the bar its misc value names, metered under the action, or false
// where there is no effect or the character has no such bar.
func effectGain(character *core.Character, gain *spelldata.Effect, actionID core.ActionID) (func(*core.Simulation), bool) {
	restore, ok := scaledEffectGain(character, gain, actionID)
	if !ok {
		return nil, false
	}
	return func(sim *core.Simulation) { restore(sim, 1) }, true
}

// One roll of the effect's gain, multiplied by a factor, into the bar its misc value names.
func scaledEffectGain(character *core.Character, gain *spelldata.Effect, actionID core.ActionID) (func(*core.Simulation, float64), bool) {
	if gain == spelldata.NilEffect {
		return nil, false
	}
	power := dbcenums.PowerType(gain.Misc)
	bar, ok := energizedBarOf(character, power, actionID)
	if !ok {
		return nil, false
	}
	return func(sim *core.Simulation, factor float64) {
		bar.add(sim, barAmount(power, gain.Roll(sim)*factor), bar.metrics)
	}, true
}

// Whether the power type is one of the bars a gain fills: mana, rage or energy.
func EnergizesABar(power dbcenums.PowerType) bool {
	switch power {
	case dbcenums.POWER_MANA, dbcenums.POWER_RAGE, dbcenums.POWER_ENERGY:
		return true
	}
	return false
}

// An item or enchant proc whose trigger fires a spell that restores the wearer's mana, rage or
// energy, read off the trigger alone the way FiredSpellUnsupported reads it.
func NewSpellDataEnergizeProc(cfg SpellDataProc, variants []ItemVariant) {
	forEachSpellDataVariant(cfg, variants, registerSpellDataEnergizeProc)
}

func registerSpellDataEnergizeProc(cfg SpellDataProc) {
	refuses := func(trigger *spelldata.Spell) bool { return len(FiredSpellUnsupported(trigger)) > 0 }
	registerSpellDataRowProc(cfg, refuses, func(agent core.Agent, source effectSource, trigger *spelldata.Spell, _ *spelldata.Spell) {
		character := agent.GetCharacter()
		var versus *core.VersusBonus
		handler := firedSpellHandler(character, source.actionID(), trigger, func(target *core.Unit) float64 { return versus.Against(target) })
		if handler == nil {
			return
		}
		// Kept for the stats sheet only once the wearer has the bar the gain fills.
		versus = RegisterVersus(character, source.versusSource(trigger), proto.VersusEffectKind_VersusEffectKindRestore, trigger)
		config := spellDataProcListener(character, cfg, source, trigger)
		config.Handler = handler
		source.registerTrigger(character, config)
	})
}

// Why FiredSpellHandler cannot build the spell a proc fires, or nil where it can: the proc's spell states
// no effect beside its trigger, and the spell it fires (FiredSpell) puts mana, rage or energy into the
// wearer's bar at once or changes the cooldown of one of the wearer's spell categories.
func FiredSpellUnsupported(row *spelldata.Spell) []string {
	unsupported := effectsBesideProc(row)
	fired := row.FiredSpell()
	gain, cooldown := fired.EnergizeEffect(), fired.CategoryCooldownEffect()

	switch {
	case fired == spelldata.Nil:
		unsupported = append(unsupported, fmt.Sprintf("%d fires no spell the store carries", row.ID))
	case gain != spelldata.NilEffect:
		if gain.Target[0] != dbcenums.TARGET_UNIT_CASTER {
			unsupported = append(unsupported, fmt.Sprintf("%d's gain lands on implicit target %d, not the wearer", fired.ID, gain.Target[0]))
		}
		if !EnergizesABar(dbcenums.PowerType(gain.Misc)) {
			unsupported = append(unsupported, fmt.Sprintf("%d fills power type %d, not mana, rage or energy", fired.ID, gain.Misc))
		}
	case cooldown != spelldata.NilEffect:
		if cooldown.Target[0] != dbcenums.TARGET_UNIT_CASTER {
			unsupported = append(unsupported, fmt.Sprintf("%d changes the cooldowns of implicit target %d, not the wearer", fired.ID, cooldown.Target[0]))
		}
	default:
		unsupported = append(unsupported, fmt.Sprintf("%d fires %d, which neither restores a resource nor changes a spell category's cooldown", row.ID, fired.ID))
	}
	return unsupported
}

func effectsBesideProc(row *spelldata.Spell) []string {
	if len(row.Effects) > 1 {
		return []string{fmt.Sprintf("%d states effects beside its proc, which the listener leaves out", row.ID)}
	}
	return nil
}

// What the spell a proc fires does, or nil where the wearer has no bar its gain fills. A
// cooldown change moves the whole category's timer, which is where a spell whose only recovery is
// its category's keeps its cooldown. The game files state a reduction as a negative time, Spark's
// 1306610 -100000.
func FiredSpellHandler(character *core.Character, actionID core.ActionID, row *spelldata.Spell) core.ProcHandler {
	return firedSpellHandler(character, actionID, row, nil)
}

// The same, with the gain multiplied by factor of the hit's target where factor is set.
func firedSpellHandler(character *core.Character, actionID core.ActionID, row *spelldata.Spell, factor func(target *core.Unit) float64) core.ProcHandler {
	fired := row.FiredSpell()
	if gain := fired.EnergizeEffect(); gain != spelldata.NilEffect {
		power := dbcenums.PowerType(gain.Misc)
		bar, ok := energizedBarOf(character, power, actionID)
		if !ok {
			return nil
		}
		return func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			amount := gain.Roll(sim)
			// A cast listener hears no hit, so no target.
			if factor != nil && result != nil {
				amount *= factor(result.Target)
			}
			bar.add(sim, barAmount(power, amount), bar.metrics)
		}
	}

	cooldown := fired.CategoryCooldownEffect()
	timer := character.CategoryTimer(cooldown.Misc)
	return func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
		timer.Set(max(sim.CurrentTime, timer.ReadyAt()+cooldown.TimeValue()))
	}
}

func barAmount(power dbcenums.PowerType, v float64) float64 {
	if power.InTenths() {
		return v / 10
	}
	return v
}
