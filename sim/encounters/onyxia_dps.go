package encounters

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

// The median kill the Onyxia plans' seconds are fractions of, how far a kill strays from it, and her lift-off and
// landing in it (EV-0312).
const (
	onyxiaKillSeconds   = 713.0
	onyxiaKillVariation = 215.0
	onyxiaLiftOff       = 0.203
	onyxiaLanding       = 0.649
)

func onyxiaFraction(seconds float64) float64 {
	return seconds / onyxiaKillSeconds
}

func addOnyxiaDPSEncounters() {
	// Her kill as melee DPS see it: she is out of reach from 20 s after lift-off until she lands, and they leave the whelps for
	// the Lair Guards (EV-0312).
	melee := onyxiaDPSPlan()
	melee.AddWaves[1].AttackFirst = true // The Lair Guards.
	melee.Downtimes = []*proto.PlanDowntime{{
		Name:  "Air phase",
		Start: &proto.PlanTime{At: onyxiaLiftOff + onyxiaFraction(20)},
		End:   &proto.PlanTime{At: onyxiaLanding},
	}}
	meleePreset := core.AddPresetEncounter("Onyxia - Melee", []string{"Onyxia's Lair/Onyxia"}, melee)
	meleePreset.Duration, meleePreset.DurationVariation = onyxiaKillSeconds, onyxiaKillVariation

	// Her kill as ranged DPS see it: about a quarter of her air phase goes to the adds (EV-0312).
	ranged := onyxiaDPSPlan()
	ranged.Downtimes = []*proto.PlanDowntime{
		{Name: "Whelps", Start: &proto.PlanTime{At: 0.237}, End: &proto.PlanTime{At: 0.300}},
		{Name: "Lair Guards", Start: &proto.PlanTime{At: 0.350}, End: &proto.PlanTime{At: 0.400}},
	}
	rangedPreset := core.AddPresetEncounter("Onyxia - Ranged", []string{"Onyxia's Lair/Onyxia"}, ranged)
	rangedPreset.Duration, rangedPreset.DurationVariation = onyxiaKillSeconds, onyxiaKillVariation
}

func onyxiaWhelp() *proto.Target {
	return &proto.Target{
		Id:        11262,
		Name:      "Onyxian Whelp",
		Level:     57,
		MobType:   proto.MobType_MobTypeDragonkin,
		TankIndex: 1,
		Stats: stats.Stats{
			stats.Health: 34_399,
			stats.Armor:  3402,
		}.ToProtoArray(),
	}
}

func onyxiaWhelps(count int) []*proto.Target {
	whelps := make([]*proto.Target, count)
	for i := range whelps {
		whelps[i] = onyxiaWhelp()
	}
	return whelps
}

func onyxiaLairGuard() *proto.Target {
	return &proto.Target{
		Id:        267197,
		Name:      "Onyxian Lair Guard",
		Level:     61,
		MobType:   proto.MobType_MobTypeUnknown,
		TankIndex: 1,
		Stats: stats.Stats{
			stats.Health: 472_079,
			stats.Armor:  3622,
		}.ToProtoArray(),
	}
}

// The adds of a wave die apart: their mean lifetime ± what brings the shortest tenth to where the logs have it (EV-0312).
func onyxiaAddWave(name string, adds []*proto.Target, spawn *proto.PlanTime, lifetimeSeconds, lifetimeJitter float64, repeat *proto.PlanRepeat) *proto.AddWave {
	return &proto.AddWave{
		Name:                 name,
		Adds:                 adds,
		Spawn:                spawn,
		Lifetime:             onyxiaFraction(lifetimeSeconds),
		LifetimeJitter:       onyxiaFraction(lifetimeJitter),
		Repeat:               repeat,
		ExecuteProportion_20: 0.2,
		ExecuteProportion_35: 0.35,
		KillShare:            0.2,
	}
}

// Whelps go without the raid's debuffs: Sunder Armor, Faerie Fire and the curses land on few of them. Ranged players hit one
// about as it spawns, so it spawns 10 yd out, within a caster's 30 yd. It walks slowly and is beside Onyxia when the logs'
// melee players first swing at it (EV-0312).
func onyxiaWhelpWave(name string, count int, spawn *proto.PlanTime, lifetimeSeconds, lifetimeJitter float64, repeat *proto.PlanRepeat, walkInSeconds float64) *proto.AddWave {
	wave := onyxiaAddWave(name, onyxiaWhelps(count), spawn, lifetimeSeconds, lifetimeJitter, repeat)
	wave.WalkInYards, wave.WalkInSeconds = 10, walkInSeconds
	wave.HoldDebuffs = true
	return wave
}

func onyxiaFireHit(name string, at float64, minDamage, maxDamage float64, repeat *proto.PlanRepeat, hitPercent float64) *proto.PlanBossAbility {
	return &proto.PlanBossAbility{
		Name:        name,
		Kind:        proto.PlanBossAbility_AreaHit,
		Start:       &proto.PlanTime{At: at},
		Repeat:      repeat,
		School:      proto.SpellSchool_SpellSchoolFire,
		MinDamage:   minDamage,
		MaxDamage:   maxDamage,
		Resistible:  true,
		SpareChance: 100 - hitPercent,
	}
}

func onyxiaWhelpSwings(start, end, tickSeconds float64) *proto.PlanBossAbility {
	return &proto.PlanBossAbility{
		Name:         "Whelp swings",
		Kind:         proto.PlanBossAbility_Pulse,
		Start:        &proto.PlanTime{At: start},
		End:          &proto.PlanTime{At: end},
		School:       proto.SpellSchool_SpellSchoolPhysical,
		MinDamage:    428,
		MaxDamage:    645,
		TickInterval: tickSeconds,
		Resistible:   true,
	}
}

// The yards a player runs in all, half of them out and half back (EV-0312).
func onyxiaMove(name string, at, yards, everySeconds float64, count int32) *proto.PlanMove {
	move := &proto.PlanMove{Name: name, At: &proto.PlanTime{At: at}, Yards: yards / 2}
	if everySeconds > 0 {
		move.Repeat = &proto.PlanRepeat{Interval: onyxiaFraction(everySeconds), Count: count}
	}
	return move
}

func onyxiaDPSPlan() *proto.EncounterPlan {
	// The raid's debuffs land on a Lair Guard about when its first Sunder Armor does (EV-0312).
	lairGuards := onyxiaAddWave("Lair Guards", []*proto.Target{onyxiaLairGuard(), onyxiaLairGuard()}, &proto.PlanTime{At: onyxiaLiftOff + onyxiaFraction(35.5)}, 117.8, 69.2, nil)
	lairGuards.WalkInYards = 51 // 6.4 s at run speed.
	lairGuards.DebuffDelay = 7.4
	lairGuards.DebuffJitter = 5.9

	return &proto.EncounterPlan{
		BossHealth: []*proto.HealthKeyframe{
			{At: 0.210, HealthPercent: 65},
			{At: 0.627, HealthPercent: 40},
			{At: 0.700, HealthPercent: 35},
			{At: 0.836, HealthPercent: 20},
		},
		AddWaves: []*proto.AddWave{
			onyxiaWhelpWave("Whelps", 12, &proto.PlanTime{At: onyxiaLiftOff + onyxiaFraction(23.8), Jitter: onyxiaFraction(7.4)}, 63.5, 53.1, nil, 7.3),
			lairGuards,
			onyxiaWhelpWave("Whelp trickle", 1, &proto.PlanTime{At: 0.350}, 55.6, 41.8,
				&proto.PlanRepeat{Interval: onyxiaFraction(11.5), Count: 18}, 11.2),
			onyxiaWhelpWave("Phase 3 whelps", 1, &proto.PlanTime{At: 0.666}, 58.7, 37.3,
				&proto.PlanRepeat{Interval: onyxiaFraction(17.6), Count: 13}, 19.6),
		},
		// Cadences, the shares of DPS players hit or feared and the fear's mean length in EV-0312.
		BossAbilities: []*proto.PlanBossAbility{
			onyxiaFireHit("Fireball", 0.257, 3182, 3517, &proto.PlanRepeat{Interval: onyxiaFraction(4.06), Count: 68}, 7.6),
			onyxiaFireHit("Deep Breath", 0.422, 6698, 6698, nil, 19.1),
			onyxiaFireHit("Lava Eruption", 0.652, 3780, 3780, &proto.PlanRepeat{Interval: onyxiaFraction(22.6)}, 13.3),
			{
				Name:         "Bellowing Roar",
				Kind:         proto.PlanBossAbility_AreaHit,
				Start:        &proto.PlanTime{At: onyxiaLanding},
				Repeat:       &proto.PlanRepeat{Interval: onyxiaFraction(23.2)},
				SpareChance:  100 - 53.6,
				FearDuration: 2.99,
			},
			onyxiaWhelpSwings(onyxiaLiftOff+onyxiaFraction(20), onyxiaLanding, 20.5),
			onyxiaWhelpSwings(onyxiaLanding, 1, 31),
		},
		Moves: []*proto.PlanMove{
			onyxiaMove("Phase 1 steps", 0, 7.4, 24, 5),
			onyxiaMove("Lift-off", onyxiaLiftOff, 38, 0, 0),
			onyxiaMove("Phase 2 steps", 0.210, 7.7, 9.4, 32),
			// Players start running when her 5 s cast begins, so a hardcast in progress ends before the breath lands.
			onyxiaMove("Deep Breath", 0.422-onyxiaFraction(5), 20, 0, 0),
			onyxiaMove("Landing", onyxiaLanding, 40, 0, 0),
			onyxiaMove("Phase 3 steps", 0.660, 7.4, 17.1, 13),
		},
	}
}
