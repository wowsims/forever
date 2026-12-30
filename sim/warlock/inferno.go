package warlock

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

var subjugateDemonRow = spellData.InfernoTriggered.ByID(20882)
var infernalLandingRow = spelldata.MustFind(22703)
var infernalImmolationRow = spelldata.MustFind(19483)

// Level 60 readings in EV-0353.
const infernalSwingSpeed = 2.0
const infernalSwingVariance = 0.14
const infernalMeleeMultiplier = 2.6 // on the creature's swing and on attack power it gains
const infernalFirstSwing = time.Second * 2

var infernalSwingAverage = core.CreatureStatsByLevel[core.CharacterLevel].AutoAttackDps * infernalSwingSpeed
var infernalStats = stats.Stats{
	stats.Health:              2.0 * core.CreatureHealthMaxLevel,
	stats.Armor:               1.43 * core.CreatureArmorMaxLevel,
	stats.PhysicalCritPercent: 5,
}

// The demon Inferno summons. It takes none of the warlock's stats, haste, talents or party buffs (EV-0353).
type InfernalPet struct {
	core.Pet
}

func (infernal *InfernalPet) GetPet() *core.Pet                   { return &infernal.Pet }
func (infernal *InfernalPet) Reset(_ *core.Simulation)            {}
func (infernal *InfernalPet) OnEncounterStart(_ *core.Simulation) {}

// An Infernal only swings and burns: its rotation sleeps for as long as it can be up.
func (infernal *InfernalPet) ExecuteCustomRotation(sim *core.Simulation) {
	infernal.WaitUntil(sim, sim.CurrentTime+subjugateDemonRow.Duration())
}

func (warlock *Warlock) newInfernal() *InfernalPet {
	infernal := &InfernalPet{Pet: core.NewPet(core.PetConfig{
		Name:               "Infernal",
		Owner:              &warlock.Character,
		BaseStats:          infernalStats,
		StatInheritance:    func(_ stats.Stats) stats.Stats { return stats.Stats{} },
		IsGuardian:         true,
		StartsInMeleeRange: true,
	})}
	infernal.EnableAutoAttacks(infernal, core.AutoAttackOptions{
		MainHand: core.Weapon{
			BaseDamageMin: infernalSwingAverage * (1 - infernalSwingVariance),
			BaseDamageMax: infernalSwingAverage * (1 + infernalSwingVariance),
			SwingSpeed:    infernalSwingSpeed,
			MaxRange:      core.MaxMeleeRange,
		},
		AutoSwingMelee: true,
	})
	infernal.AutoAttacks.MHConfig().DamageMultiplier *= infernalMeleeMultiplier
	infernal.SetStartAttackDelay(infernalFirstSwing)
	warlock.AddPet(infernal)
	return infernal
}

// The Infernal hits the enemies around it as it lands, then burns them on Immolation's period. Subjugate Demon slows
// its swing.
func (infernal *InfernalPet) Initialize() {
	infernal.Pet.Initialize()

	landing := infernal.registerAreaHit(infernalLandingRow)
	burn := infernalImmolationRow.EffectN(1)
	immolation := infernal.registerAreaHit(burn.Trigger())

	subjugated := infernal.RegisterAura(spelldata.AuraConfig(subjugateDemonRow))
	spelldata.ParseEffects(&infernal.Character, subjugated, subjugateDemonRow)

	var burning *core.PendingAction
	infernal.OnPetEnable = func(sim *core.Simulation) {
		subjugated.Activate(sim)
		landing.Cast(sim, infernal.CurrentTarget)
		burning = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period:   burn.Period(),
			OnAction: func(sim *core.Simulation) { immolation.Cast(sim, infernal.CurrentTarget) },
		})
	}
	infernal.OnPetDisable = func(sim *core.Simulation) {
		burning.Cancel(sim)
	}
}

func (infernal *InfernalPet) registerAreaHit(row *spelldata.Spell) *core.Spell {
	config := spelldata.SpellConfig(&infernal.Unit, row, spelldata.Magic(core.ProcMaskSpellDamage), spelldata.Proc(), spelldata.Triggered())
	config.ApplyEffects = spelldata.DealAreaDamage(row)
	return infernal.RegisterSpell(config)
}

// The meteor's hit is the warlock's own. The Infernal takes the place of the demon out, and Demonic Sacrifice's effect
// stays (EV-0353). It stays for all of Subjugate Demon, which can break early in game. The Infernal Stone the cast uses
// is not counted, and the sim does not check that the fight is outdoors.
func (warlock *Warlock) registerInferno() {
	row := spellData.Inferno.Highest()
	impactRow := spellData.InfernoTriggered.ByID(22699)

	impactConfig := spelldata.SpellConfig(&warlock.Unit, impactRow, spelldata.Magic(core.ProcMaskSpellDamage), spelldata.Proc(), spelldata.Triggered())
	impactConfig.ApplyEffects = spelldata.DealAreaDamage(impactRow)
	impact := warlock.RegisterSpell(impactConfig)

	config := spelldata.SpellConfig(&warlock.Unit, row, spelldata.Flags(core.SpellFlagAPL))
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		impact.Cast(sim, target)
		warlock.dismissDemon(sim)
		warlock.Infernal.EnableWithTimeout(sim, warlock.Infernal, subjugateDemonRow.Duration())
	}
	warlock.Inferno = warlock.RegisterSpell(config)
}
