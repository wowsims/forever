package encounters

import (
	"fmt"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

const onyxiaID int32 = 10184

// Her swing and spells move with this ExpectedStatMod row's creature mods in logs, though her map's difficulty names no
// content tuning (EV-0294).
const onyxiaExpectedStatMod int32 = 537

// When each cast first comes ready and how long after one begins the next does, drawn evenly between
// the two (EV-0294). A cast that comes ready while another runs waits for it.
var (
	onyxiaFlameBreathFirst = [2]float64{11, 20.3}
	onyxiaFlameBreathGap   = [2]float64{13.35, 23}
	onyxiaWingBuffetFirst  = [2]float64{11.7, 20.7}
	onyxiaWingBuffetGap    = [2]float64{17, 31.6}
	onyxiaCleaveFirst      = [2]float64{2.5, 6.5} // Then the spell's cooldown, and the swing after it.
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

			// Her first ground phase on one tank (EV-0294). Her swing before armor and before the creature melee
			// mod in EV-0287.
			Stats: stats.Stats{
				stats.Health:      6_044_247,
				stats.Armor:       3731,
				stats.AttackPower: 321.4,
			}.ToProtoArray(),

			SpellSchool:   proto.SpellSchool_SpellSchoolPhysical,
			SwingSpeed:    2.5,
			MinBaseDamage: 4421,
			DamageSpread:  0.115,
			ParryHaste:    true,
			CanCrush:      true,
		},
		ExpectedStatMod: onyxiaExpectedStatMod,
		AI:              func() core.TargetAI { return &OnyxiaAI{} },
	})
	// Her first ground phase ends at 65% health, so no execute phase is reached (EV-0294).
	onyxia := core.AddPresetEncounter("Onyxia", []string{"Onyxia's Lair/Onyxia"}, &proto.EncounterPlan{
		BossHealth: []*proto.HealthKeyframe{{At: 1, HealthPercent: 65}},
	})
	// The healing her first ground phase's tank receives, overhealing included, the median over every tank class
	// (EV-0294).
	onyxia.HealingModel = &proto.HealingModel{
		Hps:               1689,
		CadenceSeconds:    0.24,
		CadenceVariation:  0.5,
		AbsorbFrac:        0.031,
		BurstWindow:       6,
		InspirationUptime: 0.3,
	}
	// Her first ground phase lasts from the pull to 65% health (EV-0294).
	onyxia.Duration, onyxia.DurationVariation = 145, 23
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
			baseDamage := boss.AutoAttacks.MH().EnemyWeaponDamage(sim, spell.MeleeAttackPower(tank), boss.PseudoStats.DamageSpread, boss.PseudoStats.CreatureMeleeDamageMod) + cleaveBonus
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

// One of her hardcasts on her tank: blocked only by a tank that blocks spells, never dodged, parried
// or crit, and a magic one resisted in full or not at all (EV-0294).
func (ai *OnyxiaAI) registerCast(row *spelldata.Spell, first, gap [2]float64) onyxiaCast {
	boss := &ai.Target.Unit
	ready := boss.NewTimer()
	damage := row.DamageEffect()
	creature, ok := core.CreatureStatsByLevel[ai.Target.Level]
	if !ok {
		panic(fmt.Sprintf("Onyxia: no creature stats at level %d", ai.Target.Level))
	}
	tuning, ok := core.ExpectedStatMods[onyxiaExpectedStatMod]
	if !ok {
		panic(fmt.Sprintf("Onyxia: no ExpectedStatMod row %d", onyxiaExpectedStatMod))
	}
	average := damage.Percent() * creature.SpellDamage * tuning.CreatureSpellDamageMod
	spread := average * damage.Variance / 2
	binary := !row.SpellSchool().Matches(core.SpellSchoolPhysical)
	flags := core.SpellFlag(0)
	if binary {
		flags = core.SpellFlagBinary
	}

	spell := boss.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: row.ID},
		SpellSchool: row.SpellSchool(),
		DefenseType: core.DefenseTypeMagic,
		ProcMask:    core.ProcMaskSpellDamage,
		Flags:       flags,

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
			outcome := spell.OutcomeEnemySpellHit
			if binary {
				outcome = spell.OutcomeEnemyBinarySpellHit
			}
			spell.CalcAndDealDamage(sim, tank, baseDamage, outcome)
		},
	})
	return onyxiaCast{spell: spell, ready: ready, first: first}
}

func rollSeconds(sim *core.Simulation, between [2]float64, label string) time.Duration {
	return core.DurationFromSeconds(sim.RollWithLabel(between[0], between[1], label))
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
		// Her breath and wings reach only the cone in front of her, where her tank stands.
		boss.ExtendGCDUntil(sim, sim.CurrentTime+core.BossGCD)
		return
	}

	nextReady := core.NeverExpires
	for _, cast := range ai.Casts {
		if cast.ready.IsReady(sim) && cast.spell.CanCast(sim, tank) {
			cast.spell.Cast(sim, tank)
			return
		}
		nextReady = min(nextReady, cast.ready.ReadyAt())
	}
	if nextReady <= sim.CurrentTime {
		nextReady = sim.CurrentTime + core.BossGCD
	}
	boss.ExtendGCDUntil(sim, nextReady)
}
