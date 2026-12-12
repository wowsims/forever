package encounters

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

const onyxiaID int32 = 10184

// Her spells' damage is a share of the level's creature spell damage, times the modifier her raid's
// tuning gives it (EV-0294).
const onyxiaSpellDamageMod = 1.1

// When each cast first comes ready and how long after one begins the next does, drawn evenly between
// the two (EV-0294). A cast that comes ready while another runs waits for it.
var (
	onyxiaFlameBreathFirst = [2]float64{11, 20.3}
	onyxiaFlameBreathGap   = [2]float64{13.35, 23}
	onyxiaWingBuffetFirst  = [2]float64{11.7, 20.7}
	onyxiaWingBuffetGap    = [2]float64{17, 31.6}
	onyxiaCleaveFirst      = [2]float64{2.5, 6.5} // Then the row's cooldown, and the swing after it.
)

func addOnyxia() {
	core.AddPresetTarget(&core.PresetTarget{
		PathPrefix: "Onyxia's Lair",
		Config: &proto.Target{
			Id:        onyxiaID,
			Name:      "Onyxia",
			Level:     63,
			MobType:   proto.MobType_MobTypeDragonkin,
			TankIndex: 0,

			// Her first ground phase, one tank, no swaps. Health, armor and attack power as the logs
			// read them, her swing before armor in EV-0287 and her swing speed in EV-0294.
			Stats: stats.Stats{
				stats.Health:      6_044_247,
				stats.Armor:       3731,
				stats.AttackPower: 450,
			}.ToProtoArray(),

			SpellSchool:   proto.SpellSchool_SpellSchoolPhysical,
			SwingSpeed:    2.5,
			MinBaseDamage: 6190,
			DamageSpread:  0.115,
			ParryHaste:    true,
			CanCrush:      true,
		},
		AI: func() core.TargetAI { return &OnyxiaAI{} },
	})
	core.AddPresetEncounter("Onyxia", []string{"Onyxia's Lair/Onyxia"})
}

type OnyxiaAI struct {
	Target *core.Target

	Cleave *core.Spell
	Casts  []onyxiaCast
}

// A hardcast and the timer it waits for.
type onyxiaCast struct {
	spell *core.Spell
	ready *core.Timer
	first [2]float64
}

func (ai *OnyxiaAI) Initialize(target *core.Target, _ *proto.Target) {
	ai.Target = target
	boss := &target.Unit

	cleaveRow := spelldata.MustFind(19983)
	cleaveBonus := cleaveRow.EffectN(1).AverageAt(target.Level)
	ai.Cleave = boss.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: cleaveRow.ID},
		SpellSchool: cleaveRow.SpellSchool(),
		DefenseType: core.DefenseTypeMelee,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		Flags:       core.SpellFlagMeleeMetrics,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		Cast: core.CastConfig{
			CD: core.Cooldown{
				Timer:    boss.NewTimer(),
				Duration: cleaveRow.CategoryCooldown(),
			},
			IgnoreHaste: true,
		},

		ApplyEffects: func(sim *core.Simulation, tank *core.Unit, spell *core.Spell) {
			baseDamage := boss.AutoAttacks.MH().EnemyWeaponDamage(sim, spell.MeleeAttackPower(tank), boss.PseudoStats.DamageSpread) + cleaveBonus
			spell.CalcAndDealDamage(sim, tank, baseDamage, spell.OutcomeEnemyMeleeSpecial)
		},
	})
	boss.AutoAttacks.SetReplaceMHSwing(func(sim *core.Simulation, swing *core.Spell) *core.Spell {
		if ai.Cleave.CanCast(sim, boss.CurrentTarget) {
			return ai.Cleave
		}
		return swing
	})

	ai.Casts = []onyxiaCast{
		ai.registerCast(spelldata.MustFind(18435), onyxiaFlameBreathFirst, onyxiaFlameBreathGap),
		ai.registerCast(spelldata.MustFind(18500), onyxiaWingBuffetFirst, onyxiaWingBuffetGap),
	}
}

// One of her hardcasts on her tank: blocked only by a tank that blocks spells, never dodged, parried or
// crit, and resisted in part when it is not physical (EV-0294).
func (ai *OnyxiaAI) registerCast(row *spelldata.Spell, first, gap [2]float64) onyxiaCast {
	boss := &ai.Target.Unit
	ready := boss.NewTimer()
	damage := row.DamageEffect()
	average := damage.Percent() * core.CreatureStatsByLevel[ai.Target.Level].SpellDamage * onyxiaSpellDamageMod
	spread := average * damage.Variance / 2

	spell := boss.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: row.ID},
		SpellSchool: row.SpellSchool(),
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellDamage,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD:      core.BossGCD,
				CastTime: row.CastTime(),
			},
			ModifyCast: func(sim *core.Simulation, _ *core.Spell, _ *core.Cast, _ *core.Unit) {
				ready.Set(sim.CurrentTime + rollSeconds(sim, gap, "Onyxia Cast Gap"))
			},
			IgnoreHaste: true,
		},

		ApplyEffects: func(sim *core.Simulation, tank *core.Unit, spell *core.Spell) {
			baseDamage := sim.RollWithLabel(average-spread, average+spread, "Onyxia Spell Damage")
			spell.CalcAndDealDamage(sim, tank, baseDamage, spell.OutcomeEnemySpellHit)
		},
	})
	return onyxiaCast{spell: spell, ready: ready, first: first}
}

func rollSeconds(sim *core.Simulation, between [2]float64, label string) time.Duration {
	return core.DurationFromSeconds(between[0] + sim.RandomFloat(label)*(between[1]-between[0]))
}

func (ai *OnyxiaAI) Reset(sim *core.Simulation) {
	ai.Target.AutoAttacks.RandomizeMeleeTiming(sim)
	ai.Cleave.CD.Set(rollSeconds(sim, onyxiaCleaveFirst, "Onyxia Cleave Timing"))
	for _, cast := range ai.Casts {
		cast.ready.Set(rollSeconds(sim, cast.first, "Onyxia Cast Timing"))
	}
}

func (ai *OnyxiaAI) ExecuteCustomRotation(sim *core.Simulation) {
	boss := &ai.Target.Unit
	tank := boss.CurrentTarget
	if tank == nil {
		tank = &ai.Target.Env.Raid.Parties[0].Players[0].GetCharacter().Unit
	}

	nextReady := core.NeverExpires
	for _, cast := range ai.Casts {
		if cast.ready.IsReady(sim) && cast.spell.CanCast(sim, tank) {
			cast.spell.Cast(sim, tank)
			return
		}
		nextReady = min(nextReady, cast.ready.ReadyAt())
	}
	boss.ExtendGCDUntil(sim, max(sim.CurrentTime+time.Millisecond, nextReady))
}
