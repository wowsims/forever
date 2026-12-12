package encounters

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

func init() {
	AddDefaultPresetEncounter()
	addMovementAI()
	addDynamicAddsAI()
	addCustomBossAI()
	addOnyxia()
}

func AddDefaultPresetEncounter() {
	core.AddPresetTarget(&core.PresetTarget{
		PathPrefix: "Default",
		Config: &proto.Target{
			Id:        31146,
			Name:      "Raid Target",
			Level:     63,
			MobType:   proto.MobType_MobTypeUnknown,
			TankIndex: 0,

			// A level-63 creature's armor and health from ExpectedStat, the health times 300 for a boss
			// (4763 x 300). The attack power, swing speed, base damage and spread are Ancient of Decay's
			// in Hyjal Summit (EV-0287).
			Stats: stats.Stats{
				stats.Health:      1_428_900,
				stats.Armor:       3731,
				stats.AttackPower: 450,
			}.ToProtoArray(),

			SpellSchool:      proto.SpellSchool_SpellSchoolPhysical,
			SwingSpeed:       3,
			MinBaseDamage:    6780,
			DamageSpread:     0.116,
			SuppressDodge:    false,
			ParryHaste:       true,
			CanCrush:         true,
			DualWield:        false,
			DualWieldPenalty: false,
			TargetInputs:     []*proto.TargetInput{},
		},
		AI: nil,
	})
	// The tank specs' default healing model (ui/specs/warrior/protection/presets.ts).
	core.AddPresetEncounter("Raid Target", []string{
		"Default/Raid Target",
	}).HealingModel = &proto.HealingModel{
		Hps:               750,
		CadenceSeconds:    0.7,
		CadenceVariation:  1.4,
		AbsorbFrac:        0.04,
		BurstWindow:       6,
		InspirationUptime: 0.7,
	}
}
