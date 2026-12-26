package encounters

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

// The fight length the plans' second-based numbers are fractions of, which is the UI's default duration.
const planBaseSeconds = 180.0

// The UI's default duration variation, which the default presets set with their duration.
const defaultDurationVariation = 5.0

const dynamicAddID int32 = 99998

// Raid Target, Movement and Dynamic Adds fight the Raid Target. What sets them apart is their plan.
func init() {
	AddDefaultPresetEncounter()
	addMovementEncounter()
	addDynamicAddsEncounter()
	addOnyxia()
	addOnyxiaDPSEncounters()
	addUmbrinoth()
}

func fractionOfFight(seconds float64) float64 {
	return seconds / planBaseSeconds
}

func addMovementEncounter() {
	preset := core.AddPresetEncounter("Movement", []string{
		"Default/Raid Target",
	}, &proto.EncounterPlan{
		Moves: []*proto.PlanMove{{
			At:     &proto.PlanTime{},
			Yards:  5,
			Repeat: &proto.PlanRepeat{Interval: fractionOfFight(10)},
		}},
	})
	preset.Duration, preset.DurationVariation = planBaseSeconds, defaultDurationVariation
}

func dynamicAddTarget() *proto.Target {
	const level = 62
	return &proto.Target{
		Id:        dynamicAddID,
		Name:      "Dynamic Add",
		Level:     level,
		MobType:   proto.MobType_MobTypeUnknown,
		TankIndex: 1,

		Stats: stats.Stats{
			stats.Armor:       core.CreatureStatsByLevel[level].Armor,
			stats.AttackPower: 320,
		}.ToProtoArray(),

		SpellSchool:   proto.SpellSchool_SpellSchoolPhysical,
		SwingSpeed:    1.5,
		MinBaseDamage: 5240,
		DamageSpread:  0.4,
	}
}

func addDynamicAddsEncounter() {
	preset := core.AddPresetEncounter("Dynamic Adds", []string{
		"Default/Raid Target",
	}, &proto.EncounterPlan{
		AddWaves: []*proto.AddWave{{
			Name:                 "Add",
			Adds:                 []*proto.Target{dynamicAddTarget()},
			Spawn:                &proto.PlanTime{At: fractionOfFight(10)},
			Lifetime:             fractionOfFight(20),
			Repeat:               &proto.PlanRepeat{Interval: fractionOfFight(30)},
			ExecuteProportion_20: 0.2,
			ExecuteProportion_35: 0.35,
			KillShare:            0.2,
		}},
	})
	preset.Duration, preset.DurationVariation = planBaseSeconds, defaultDurationVariation
}

const hyjalSummitRaid int32 = 6007 // Hyjal Summit's 20-player MapDifficulty.

func AddDefaultPresetEncounter() {
	core.AddPresetTarget(&core.PresetTarget{
		PathPrefix: "Default",
		Config: &proto.Target{
			Id:      31146,
			Name:    "Raid Target",
			Level:   63,
			MobType: proto.MobType_MobTypeUnknown,

			// A level-63 creature's armor and health from ExpectedStat, the health times 300 for a boss
			// (4763 x 300). The attack power, swing speed, base damage and spread are Ancient of Decay's
			// in Hyjal Summit, the attack power and base damage before its creature melee mod (EV-0287).
			Stats: stats.Stats{
				stats.Health:      1_428_900,
				stats.Armor:       3731,
				stats.AttackPower: 321.4,
			}.ToProtoArray(),

			SpellSchool:   proto.SpellSchool_SpellSchoolPhysical,
			SwingSpeed:    3,
			MinBaseDamage: 4843,
			DamageSpread:  0.116,
			ParryHaste:    true,
			CanCrush:      true,
		},
		MapDifficulty: hyjalSummitRaid,
	})
	// The tank specs' default healing model.
	preset := core.AddPresetEncounter("Raid Target", []string{
		"Default/Raid Target",
	}, nil)
	preset.Duration, preset.DurationVariation = planBaseSeconds, defaultDurationVariation
	preset.HealingModel = &proto.HealingModel{
		Hps:               550,
		CadenceSeconds:    0.63,
		CadenceVariation:  1.45,
		AbsorbFrac:        0.033,
		BurstWindow:       6,
		InspirationUptime: 0.53,
	}
}
