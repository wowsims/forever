package core

import (
	"cmp"
	"fmt"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

type TargetDummy struct {
	Character

	damage         *proto.TargetDummyDamage // nil when the dummy has no health and takes no damage
	damageHit      *Spell
	damageInterval time.Duration
}

func NewTargetDummy(dummyIndex int, party *Party, partyIndex int, damage *proto.TargetDummyDamage) *TargetDummy {
	name := fmt.Sprintf("Target Dummy %d", dummyIndex+1)
	td := &TargetDummy{
		Character: Character{
			Unit: Unit{
				Type:        PlayerUnit,
				Index:       int32(party.Index*5 + partyIndex),
				Level:       CharacterLevel,
				PseudoStats: stats.NewPseudoStats(),
				auraTracker: newAuraTracker(),
				Metrics:     NewUnitMetrics(),

				StatDependencyManager: stats.NewStatDependencyManager(),
				ReactionTime:          NeverExpires,
			},
			Name:       name,
			Party:      party,
			PartyIndex: partyIndex,
			baseStats: stats.Stats{
				stats.Health: 10000,
			},
		},
	}

	if damage.GetHealth() > 0 {
		td.damage = damage
		td.baseStats[stats.Health] = damage.Health
		td.AddStats(td.baseStats)
	}

	td.Label = fmt.Sprintf("%s (#%d)", td.Name, td.Index+1)
	td.GCD = td.NewTimer()
	td.RotationTimer = td.NewTimer()

	return td
}

func (td *TargetDummy) GetCharacter() *Character {
	return &td.Character
}
func (td *TargetDummy) AddRaidBuffs(raidBuffs *proto.RaidBuffs)    {}
func (td *TargetDummy) AddPartyBuffs(partyBuffs *proto.PartyBuffs) {}
func (td *TargetDummy) ApplyTalents()                              {}
func (td *TargetDummy) Reset(sim *Simulation)                      {}
func (td *TargetDummy) ExecuteCustomRotation(sim *Simulation)      {}

// With damage set, the dummy has health that damage lowers and heals raise, down to 0 at the lowest: a dummy never
// dies. Its hits come from the encounter's first target as physical damage that ignores the target's own
// modifiers, so shields absorb them as they absorb any hit.
func (td *TargetDummy) Initialize() {
	if td.damage == nil {
		return
	}
	td.EnableHealthBar()
	loseHealth := func(aura *Aura, sim *Simulation, _ *Spell, result *SpellResult) {
		if result.Damage > 0 {
			aura.Unit.RemoveHealth(sim, result.Damage)
		}
	}
	MakePermanent(td.RegisterAura(Aura{
		Label:                 "Target Dummy Damage Taken",
		OnSpellHitTaken:       loseHealth,
		OnPeriodicDamageTaken: loseHealth,
	}))
	interval := DurationFromSeconds(cmp.Or(td.damage.HitInterval, 2))
	perHit := td.damage.Dps * interval.Seconds()
	spread := min(1, max(0, td.damage.Spread))
	td.damageHit = td.Env.Encounter.AllTargetUnits[0].RegisterSpell(SpellConfig{
		ActionID:    ActionID{OtherID: proto.OtherAction_OtherActionAttack, Tag: targetDummyDamageTag + td.Index},
		SpellSchool: SpellSchoolPhysical,
		ProcMask:    ProcMaskEmpty,
		Flags:       SpellFlagIgnoreAttackerModifiers | SpellFlagNoOnCastComplete | SpellFlagPassiveSpell,

		DamageMultiplier: 1,
		ThreatMultiplier: 0,

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			amount := perHit * (1 + spread*(2*sim.RandomFloat("Target Dummy Damage")-1))
			spell.CalcAndDealDamage(sim, target, amount, spell.OutcomeAlwaysHit)
		},
	})
	td.damageInterval = interval
}

// The tag of the encounter's hits on a target dummy is this plus the dummy's raid index.
const targetDummyDamageTag = 1000

// The first hit lands at a random point of the first interval, so the dummies' hits do not line up.
func (td *TargetDummy) OnEncounterStart(sim *Simulation) {
	if td.damageHit == nil {
		return
	}
	StartPeriodicAction(sim, PeriodicActionOptions{
		Period:         td.damageInterval,
		FirstTickAfter: max(1, DurationFromSeconds(sim.RandomFloat("Target Dummy First Hit")*td.damageInterval.Seconds())),
		OnAction: func(sim *Simulation) {
			td.damageHit.Cast(sim, &td.Unit)
		},
	})
}
