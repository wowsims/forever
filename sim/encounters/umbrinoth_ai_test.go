package encounters

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/druid/feralbear"
)

func init() {
	feralbear.RegisterFeralBearDruid()
}

func TestUmbrinothLoggedMix(t *testing.T) {
	guardian := &proto.Player{
		Name:      "Guardian",
		Race:      proto.Race_RaceTauren,
		Class:     proto.Class_ClassDruid,
		Equipment: &proto.EquipmentSpec{},
		Spec: &proto.Player_FeralBearDruid{FeralBearDruid: &proto.FeralBearDruid{
			Options: &proto.FeralBearDruid_Options{},
		}},
	}
	warrior := &proto.Player{
		Name:      "Warrior",
		Race:      proto.Race_RaceOrc,
		Class:     proto.Class_ClassWarrior,
		Equipment: &proto.EquipmentSpec{},
		Spec: &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{
			ClassOptions: &proto.WarriorOptions{},
		}}},
	}
	newSim := func(player *proto.Player, boss *proto.Target, seed int64) *core.Simulation {
		raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
		raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
		return core.NewSim(&proto.RaidSimRequest{
			Raid:       raid,
			Encounter:  &proto.Encounter{Duration: 10, ExecuteProportion_20: 0.20, Targets: []*proto.Target{boss}},
			SimOptions: &proto.SimOptions{RandomSeed: seed, UseLabeledRands: true},
		}, simsignals.CreateSignals())
	}

	preset := core.GetPresetTargetWithID(umbrinothID)
	t.Run("default fixes every Slash at six players", func(t *testing.T) {
		sim := newSim(guardian, preset.TunedConfig(), 1)
		sim.Reset()
		ai := sim.Encounter.AllTargets[0].AI.(*umbrinothAI)
		if ai.soakers != 6 {
			t.Fatalf("default fixed soakers = %d, want six", ai.soakers)
		}
		for _, stacks := range []int32{0, 1, 4} {
			if got := ai.slashSoakers(sim, stacks, 8); got != 6 {
				t.Fatalf("default Slash with %d stacks used %d players, want six", stacks, got)
			}
		}
	})
	t.Run("raid soak strategy shares Slash with six to ten players", func(t *testing.T) {
		boss := preset.TunedConfig()
		boss.TargetInputs[0].NumberValue = 0
		boss.TargetInputs[1].EnumValue = umbrinothRaidSoaks
		sim := newSim(guardian, boss, 1)
		sim.Reset()
		ai := sim.Encounter.AllTargets[0].AI.(*umbrinothAI)
		for range 200 {
			for _, stacks := range []int32{0, 1, 4} {
				if got := ai.slashSoakers(sim, stacks, 8); got < 6 || got > 10 {
					t.Fatalf("raid soak with %d stacks used %d players, want six to ten", stacks, got)
				}
			}
		}
	})
	t.Run("same logged pulls for every tank class", func(t *testing.T) {
		seenRaidSoaks, seenSoloSoaks := false, false
		for seed := int64(1); seed <= 24; seed++ {
			loggedMix := preset.TunedConfig()
			loggedMix.TargetInputs[0].NumberValue = 0
			loggedMix.TargetInputs[1].EnumValue = 0
			guardianSim := newSim(guardian, loggedMix, seed)
			warriorSim := newSim(warrior, loggedMix, seed)
			guardianSim.Reset()
			warriorSim.Reset()
			bear := guardianSim.Encounter.AllTargets[0].AI.(*umbrinothAI)
			other := warriorSim.Encounter.AllTargets[0].AI.(*umbrinothAI)
			if bear.soakPattern != other.soakPattern || bear.portalPressure != other.portalPressure ||
				bear.felhunterMode != other.felhunterMode || bear.healingWindows != other.healingWindows {
				t.Fatalf("seed %d selected different pull settings for a Guardian and Warrior", seed)
			}
			switch other.soakPattern {
			case umbrinothRaidSoaks:
				seenRaidSoaks = true
			case umbrinothOccasionalSoloSoaks:
				seenSoloSoaks = true
				if other.portalPressure.firstFelBlast > 0 || other.portalPressure.finalFelBlast > 0 || other.felhunterMode != umbrinothFelhunterOffTank {
					t.Fatal("logged occasional solos drew direct imp or Felhunter exposure")
				}
			default:
				t.Fatalf("Logged mix used soak pattern %d", other.soakPattern)
			}
		}
		if !seenRaidSoaks || !seenSoloSoaks {
			t.Fatal("Logged mix did not draw both raid soaks and occasional solos")
		}
	})

	t.Run("exposure sets modeled healing on every pull", func(t *testing.T) {
		warrior.HealingModel = &proto.HealingModel{Hps: umbrinothReferenceHPS / 2, CadenceSeconds: 1}
		low := preset.TunedConfig()
		low.TargetInputs[2].EnumValue = umbrinothLowExposure
		high := preset.TunedConfig()
		high.TargetInputs[0].NumberValue = 0
		high.TargetInputs[1].EnumValue = umbrinothFrequentSoloSoaks
		high.TargetInputs[2].EnumValue = umbrinothHighExposure
		high.TargetInputs[3].EnumValue = umbrinothFelhunterClear
		lowSim := newSim(warrior, low, 1)
		highSim := newSim(warrior, high, 1)
		measureHealing := func(sim *core.Simulation, seed int64) (total float64, pulses []float64) {
			t.Helper()
			sim.Reseed(seed)
			sim.Reset()
			sim.PrePull()
			boss := sim.Encounter.AllTargets[0]
			boss.AutoAttacks.AutoSwingMelee = false
			boss.AutoAttacks.CancelAutoSwing(sim)
			boss.ExtendGCDUntil(sim, sim.Duration+time.Second)
			sim.Raid.AllPlayerUnits[0].SetCurrentHealthPercent(0.35)
			var healTimes []time.Duration
			model := core.ActionID{OtherID: proto.OtherAction_OtherActionHealingModel}
			sim.Log = func(format string, args ...any) {
				if strings.Contains(format, "Gained %0.3f health from") && args[1] == model {
					amount := args[0].(float64)
					total += amount
					pulses = append(pulses, amount)
					healTimes = append(healTimes, sim.CurrentTime)
				}
			}
			for !sim.Step() {
			}
			sim.Cleanup()
			ai := sim.Encounter.AllTargets[0].AI.(*umbrinothAI)
			profile := slices.IndexFunc(umbrinothLoggedPulls[:], func(pull umbrinothPullProfile) bool {
				return pull.portalPressure == ai.portalPressure
			})
			if profile < 0 {
				t.Fatal("missing logged healing profile for the selected portal exposure")
			}
			if want := umbrinothLoggedPulls[profile].healingHPS * sim.Duration.Seconds() / 2; math.Abs(total-want) > 0.001 {
				t.Fatalf("modeled healing totaled %.3f, want %.3f at half of the preset HPS", total, want)
			}
			if len(healTimes) != int(sim.Duration.Seconds()) {
				t.Fatalf("heals landed at %v, want one per scheduled slot", healTimes)
			}
			for i, at := range healTimes {
				if want := time.Duration(i+1) * time.Second; at != want {
					t.Fatalf("heal %d landed at %v, want %v", i+1, at, want)
				}
			}
			return total, pulses
		}
		sawHeavyFirstWave := false
		for seed := int64(1); seed <= 8; seed++ {
			lowHeal, _ := measureHealing(lowSim, seed)
			highHeal, highPulses := measureHealing(highSim, seed)
			if highHeal <= lowHeal {
				t.Fatalf("high exposure healed for %.3f against %.3f in low exposure", highHeal, lowHeal)
			}
			ai := highSim.Encounter.AllTargets[0].AI.(*umbrinothAI)
			if ai.soakPattern != umbrinothFrequentSoloSoaks || ai.felhunterMode != umbrinothFelhunterClear {
				t.Fatal("the exposure setting replaced explicit soak or Felhunter settings")
			}
			if ai.portalPressure.firstFelBlast > 0.5 {
				sawHeavyFirstWave = true
				if highPulses[2] <= highPulses[0] {
					t.Fatal("the heavy first imp wave received no more healing per second than the opening")
				}
			}
		}
		if !sawHeavyFirstWave {
			t.Fatal("the high exposure setting never selected the heavy first imp wave")
		}
	})
}

func TestUmbrinothSwingWithAttackPowerReductions(t *testing.T) {
	tests := []struct {
		name    string
		debuffs *proto.Debuffs
		want    float64
	}{
		{"No reduction", &proto.Debuffs{}, 5954},
		{"Demoralizing Shout", &proto.Debuffs{DemoralizingShout: true}, 4874},
		{"Demoralizing Roar", &proto.Debuffs{DemoralizingRoar: true}, 4875},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			boss := core.GetPresetTargetWithID(umbrinothID).TunedConfig()
			sim := newWarriorSim(test.debuffs, &proto.Encounter{Duration: 60, Targets: []*proto.Target{boss}})
			sim.Reset()
			sim.PrePull()
			target := sim.Encounter.AllTargets[0]
			for range 10 {
				got := target.AutoAttacks.MH().EnemyWeaponDamage(sim, target.GetStat(stats.AttackPower), target.PseudoStats.DamageSpread, target.PseudoStats.CreatureMeleeDamageMod)
				if math.Abs(got-test.want) > 9 {
					t.Fatalf("unmitigated swing = %.2f, want about %.0f", got, test.want)
				}
			}
		})
	}
}

func TestUmbrinothInfernalSlashStacksByPreviousSoakSize(t *testing.T) {
	makeWarrior := func(name string) *proto.Player {
		return &proto.Player{
			Name: name, Class: proto.Class_ClassWarrior, Race: proto.Race_RaceOrc,
			Equipment: &proto.EquipmentSpec{},
			Spec: &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{
				ClassOptions: &proto.WarriorOptions{},
			}}},
			Rotation: &proto.APLRotation{},
		}
	}
	raid := core.SinglePlayerRaidProto(makeWarrior("Tank"), &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	soakerProto := makeWarrior("Soaker")
	soakerProto.BonusStats = &proto.UnitStats{Stats: stats.Stats{stats.FireResistance: 315}.ToProtoArray()}
	raid.Parties[0].Players = append(raid.Parties[0].Players, soakerProto)
	boss := core.GetPresetTargetWithID(umbrinothID).TunedConfig()
	sim := core.NewTestSim(raid, &proto.Encounter{Duration: 45, Targets: []*proto.Target{boss}})
	sim.PrePull()

	ai := sim.Encounter.AllTargets[0].AI.(*umbrinothAI)
	ai.boss.ExtendGCDUntil(sim, sim.Duration)
	tank, soaker := sim.Raid.AllPlayerUnits[0], sim.Raid.AllPlayerUnits[1]

	hits := make(map[string]float64)
	sim.Log = func(format string, args ...any) {
		if strings.HasPrefix(format, "[Target 1] %s %s [DEBUG]") && args[1].(core.ActionID).SpellID == 1295687 {
			hits[args[0].(string)] = args[10].(float64)
		}
	}
	var soloDamage float64
	for _, test := range []struct {
		at                 time.Duration
		soakers            int
		tankHit, soakerHit float64
	}{
		{1 * time.Second, 1, 1, 0},
		{6 * time.Second, 5, 1.5, 1},
		{11 * time.Second, 10, 1.2, 1.1},
		{16 * time.Second, 2, 1.15, 1.1},
		{37 * time.Second, 2, 1, 1},
	} {
		sim.AddPendingAction(core.NewDelayedAction(core.DelayedActionOptions{
			DoAt: test.at,
			OnAction: func(sim *core.Simulation) {
				clear(hits)
				ai.soakers = test.soakers
				ai.slash.SkipCastAndApplyEffects(sim, tank)
				if test.soakers == 1 {
					soloDamage = hits[tank.LogLabel()]
					if soloDamage <= 0 {
						t.Fatal("the first Slash did not damage the tank")
					}
				}
				tankHit := hits[tank.LogLabel()] * float64(test.soakers) / soloDamage
				soakerHit := hits[soaker.LogLabel()] * float64(test.soakers) / soloDamage
				if math.Abs(tankHit-test.tankHit) > 0.0001 || math.Abs(soakerHit-test.soakerHit) > 0.0001 {
					t.Errorf("Slash at %s used multipliers %.3f on tank and %.3f on soaker, want %.3f and %.3f",
						test.at, tankHit, soakerHit, test.tankHit, test.soakerHit)
				}
			},
		}))
	}
	for !sim.Step() {
	}
}

// The target picker lets a player copy the boss, and each copy debuffs the same players.
func TestUmbrinothTwoOfThem(t *testing.T) {
	warrior := &proto.Player{
		Name: "Warrior", Class: proto.Class_ClassWarrior, Race: proto.Race_RaceOrc,
		Equipment: &proto.EquipmentSpec{},
		Spec: &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{
			ClassOptions: &proto.WarriorOptions{},
		}}},
	}
	raid := core.SinglePlayerRaidProto(warrior, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	preset := core.GetPresetTargetWithID(umbrinothID)
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  &proto.Encounter{Duration: 180, ExecuteProportion_20: 0.20, Targets: []*proto.Target{preset.TunedConfig(), preset.TunedConfig()}},
		SimOptions: &proto.SimOptions{RandomSeed: 1, Iterations: 5},
	})
	if result.Error != nil {
		t.Fatalf("a fight against two copies of the boss fails: %s", result.Error.Message)
	}
}

func TestUmbrinothCastOrderAndTimers(t *testing.T) {
	boss := core.GetPresetTargetWithID(umbrinothID).TunedConfig()
	sim := newWarriorSim(&proto.Debuffs{}, &proto.Encounter{
		Duration:             535,
		ExecuteProportion_20: 0.2,
		Targets:              []*proto.Target{boss},
	})
	sim.Reset()
	ai := sim.Encounter.AllTargets[0].AI.(*umbrinothAI)
	ai.boss.CurrentTarget = sim.Raid.AllPlayerUnits[0]
	sim.PrePull()

	casts := make(map[core.ActionID][]time.Duration)
	attacks := make(map[core.ActionID][]time.Duration)
	rainID := core.ActionID{SpellID: 1295722}
	var rainStarts, rainEnds []time.Duration
	sim.Log = func(format string, args ...any) {
		if len(args) == 1 && args[0] == rainID {
			switch format {
			case "[Target 1] Aura gained: %s":
				rainStarts = append(rainStarts, sim.CurrentTime)
			case "[Target 1] Aura faded: %s":
				rainEnds = append(rainEnds, sim.CurrentTime)
			}
		}
		if hasCastCompletion(format, args) {
			id := args[len(args)-1].(core.ActionID)
			casts[id] = append(casts[id], sim.CurrentTime)
		}
		if strings.HasPrefix(format, "[Target 1] %s %s [DEBUG]") {
			id := args[1].(core.ActionID)
			attacks[id] = append(attacks[id], sim.CurrentTime)
		}
	}
	for !sim.Step() {
	}

	check := func(spell *core.Spell, low, high int, first, last time.Duration) {
		t.Helper()
		times := casts[spell.ActionID]
		if len(times) < low || len(times) > high {
			t.Fatalf("%s completed %d times, want %d to %d", spell.ActionID, len(times), low, high)
		}
		if times[0] < first || times[0] > last {
			t.Errorf("%s first cast ended at %s, want %s to %s", spell.ActionID, times[0], first, last)
		}
	}

	check(ai.slash, 21, 28, 11*time.Second, 13*time.Second)
	check(ai.rain, 16, 17, 30*time.Second, 32*time.Second)
	swings := attacks[ai.boss.AutoAttacks.MHAuto().ActionID]
	if len(swings) == 0 {
		t.Fatal("expected boss swings against the tank")
	}
	windups := casts[ai.rain.ActionID]
	if len(rainStarts) != len(windups) || len(rainEnds) != len(windups) {
		t.Fatalf("Rain of Chaos has %d windups, %d channel starts and %d channel ends", len(windups), len(rainStarts), len(rainEnds))
	}
	rainTicks := attacks[rainID]
	for i, start := range rainStarts {
		end := rainEnds[i]
		if start != windups[i] || end-start != 6*time.Second {
			t.Errorf("Rain of Chaos channel %s–%s after windup ending at %s", start, end, windups[i])
		}
		for tick := range 12 {
			want := start + time.Duration(tick)*500*time.Millisecond
			if len(rainTicks) == 0 || rainTicks[0] != want {
				t.Fatalf("missing Rain of Chaos tick at %s, remaining ticks %v", want, rainTicks)
			}
			rainTicks = rainTicks[1:]
		}
		for _, swingAt := range swings {
			if swingAt >= start && swingAt < end {
				t.Errorf("swing at %s during Rain of Chaos at %s", swingAt, start)
			}
		}
	}
	if len(rainTicks) > 0 {
		t.Errorf("extra Rain of Chaos ticks at %v", rainTicks)
	}
	for _, spell := range []*core.Spell{ai.chaosFlames, ai.doomSplash} {
		if len(attacks[spell.ActionID]) == 0 {
			t.Errorf("%s never hit the tank", spell.ActionID)
		}
	}

	check(ai.marks, 12, 14, 15*time.Second, 17*time.Second)
	for i, spell := range ai.tears {
		phaseTime := ai.phaseAt[min(i, 3)]
		// A portal waits for an active Rain channel, then needs three seconds to cast.
		check(spell, 1, 1, phaseTime, phaseTime+umbrinothRainChannel+3*time.Second)
	}
	check(ai.might, 1, 1, 428*time.Second, 433*time.Second)
	check(ai.caveIn, 1, 1, 449*time.Second, 480*time.Second)
	check(ai.berserk, 1, 1, umbrinothBerserk, umbrinothBerserk+5*time.Second)
	check(ai.remains, 1, 1, sim.Duration-time.Nanosecond, sim.Duration)

	if got := ai.boss.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical]; got != 6 {
		t.Errorf("Berserk Physical damage multiplier = %.2f, want 6", got)
	}
	if got := ai.boss.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexFire]; got != 1 {
		t.Errorf("Berserk Fire damage multiplier = %.2f, want 1", got)
	}
}

// A sim of the encounter with an ungeared warrior and the raid's debuffs.
func newWarriorSim(debuffs *proto.Debuffs, encounter *proto.Encounter) *core.Simulation {
	player := &proto.Player{
		Name:          "Warrior",
		Race:          proto.Race_RaceOrc,
		Class:         proto.Class_ClassWarrior,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: "30303103-050530355022100031",
		Spec: &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{
			ClassOptions: &proto.WarriorOptions{DefaultStance: proto.WarriorStance_WarriorStanceBerserker},
		}}},
		Rotation: &proto.APLRotation{},
	}
	return core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, debuffs),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
}

func hasCastCompletion(format string, args []any) bool {
	if len(args) == 0 || !strings.Contains(format, "Completed cast %s") {
		return false
	}
	_, ok := args[len(args)-1].(core.ActionID)
	return ok
}

func TestUmbrinothPortalAdds(t *testing.T) {
	t.Run("separate portal waves", func(t *testing.T) {
		checkUmbrinothPortalAdds(t, 495, 0.2, umbrinothFelhunterClear, false, false)
	})
	t.Run("final portals open before the first adds despawn", func(t *testing.T) {
		checkUmbrinothPortalAdds(t, 180, 0.7, umbrinothFelhunterClear, true, true)
	})
	t.Run("Felhunter waves overlap", func(t *testing.T) {
		checkUmbrinothPortalAdds(t, 495, 0.2, umbrinothFelhunterCarry, false, true)
	})
	t.Run("off-tanked Felhunters skip boss tank", func(t *testing.T) {
		checkUmbrinothPortalAdds(t, 495, 0.2, umbrinothFelhunterOffTank, false, false)
	})
}

func checkUmbrinothPortalAdds(t *testing.T, duration, executeProportion float64, hunterPlan int32, wantDeferredSpawn, wantHunterOverlap bool) {
	t.Helper()
	var targets []*proto.Target
	for _, preset := range core.PresetEncounters {
		if preset.Path == "Barrow Deeps/Umbrinoth" {
			for _, target := range preset.Targets {
				targets = append(targets, core.GetPresetTargetWithPath(target.Path).TunedConfig())
			}
			break
		}
	}
	if len(targets) != 22 {
		t.Fatalf("preset has %d targets, want Umbrinoth and 21 add slots", len(targets))
	}
	targets[0].TargetInputs[2].EnumValue = 2
	targets[0].TargetInputs[3].EnumValue = hunterPlan
	player := &proto.Player{
		Name: "Warrior", Class: proto.Class_ClassWarrior, Race: proto.Race_RaceOrc,
		Equipment: &proto.EquipmentSpec{},
		Rotation:  &proto.APLRotation{},
		Spec: &proto.Player_DpsWarrior{DpsWarrior: &proto.DpsWarrior{Options: &proto.DpsWarrior_Options{
			ClassOptions: &proto.WarriorOptions{},
		}}},
	}
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  &proto.Encounter{Duration: duration, ExecuteProportion_20: executeProportion, Targets: targets},
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	boss := sim.Encounter.AllTargets[0]
	ai := boss.AI.(*umbrinothAI)
	initialPortals := map[int32]*core.Spell{
		umbrinothFelImpID: ai.tears[0], umbrinothFelguardID: ai.tears[1], umbrinothFelhunterID: ai.tears[2],
	}
	tank := sim.Raid.AllPlayerUnits[0]
	byLabel := make(map[string]*umbrinothAddAI)
	for _, enemy := range sim.Encounter.AllTargets[1:] {
		add := enemy.AI.(*umbrinothAddAI)
		byLabel["["+enemy.Label+"]"] = add
	}

	phaseExplosions := 0
	for range 2 {
		sim.Reset()
		sim.PrePull()

		if len(sim.Encounter.ActiveTargets) != 1 {
			t.Fatal("only Umbrinoth should be active at the pull")
		}

		wasUp := make(map[*umbrinothAddAI]bool)
		spawns := make(map[*umbrinothAddAI][]time.Duration)
		despawns := make(map[*umbrinothAddAI][]time.Duration)
		castAt := make(map[core.ActionID]time.Duration)
		melee := make(map[int32]int)
		impSpells := make(map[int32]int)
		sim.Log = func(format string, args ...any) {
			if hasCastCompletion(format, args) {
				action := args[len(args)-1].(core.ActionID)
				castAt[action] = sim.CurrentTime
			}
			if !strings.Contains(format, "%s %s [DEBUG]") {
				return
			}
			caster, _, _ := strings.Cut(format, "]")
			add := byLabel[caster+"]"]
			action := args[1].(core.ActionID)
			switch action.SpellID {
			case 1296422, 1296425:
				if add == nil || add.id != umbrinothFelImpID {
					t.Errorf("spell %s came from %s instead of a Fel Imp", action, caster+"]")
				}
				impSpells[action.SpellID]++
			}
			if action.OtherID == proto.OtherAction_OtherActionAttack && action.Tag == dynamicAddID {
				if add == nil || !add.target.IsEnabled() {
					t.Errorf("add melee came from inactive or non-add unit %s", caster+"]")
				} else {
					melee[add.id]++
				}
			}
		}
		maxActiveHunters := 0
		for !sim.Step() {
			if tank.CurrentTarget != &boss.Unit {
				t.Fatal("the portal wave changed the player's target")
			}
			activeHunters := 0
			for _, add := range byLabel {
				up := add.target.IsEnabled()
				if up && add.id == umbrinothFelhunterID {
					activeHunters++
				}
				if up == wasUp[add] {
					continue
				}
				wasUp[add] = up
				if up {
					spawns[add] = append(spawns[add], sim.CurrentTime)
				} else {
					despawns[add] = append(despawns[add], sim.CurrentTime)
				}
			}
			maxActiveHunters = max(maxActiveHunters, activeHunters)
		}

		finalAt := castAt[ai.might.ActionID]
		for _, tear := range ai.tears[3:] {
			if finalAt == 0 || castAt[tear.ActionID] != finalAt {
				t.Errorf("final portal %s did not open with Might of the Legion", tear.ActionID)
			}
		}

		deferred := false
		initialHunters, finalHunters := 0, 0
		for _, add := range byLabel {
			starts, ends := spawns[add], despawns[add]
			if add.id == umbrinothFelhunterID {
				for _, start := range starts {
					if start < finalAt+12*time.Second {
						initialHunters++
					} else {
						finalHunters++
					}
				}
				if !wantHunterOverlap && len(starts) == 1 {
					t.Errorf("%s used a new slot for a non-overlapping wave", add.target.Label)
				}
				continue
			}
			if len(starts) != 2 || len(ends) == 0 {
				t.Errorf("%s spawned %d times and despawned %d times, want two lives", add.target.Label, len(starts), len(ends))
				continue
			}
			firstAt := castAt[initialPortals[add.id].ActionID]
			if firstAt == 0 || starts[0] <= firstAt || starts[0] > firstAt+20*time.Second {
				t.Errorf("%s spawned at %s, outside its initial portal window at %s", add.target.Label, starts[0], firstAt)
			}
			if starts[1] <= finalAt || starts[1] <= ends[0] {
				t.Errorf("%s respawned at %s, want after final portals at %s and first despawn at %s", add.target.Label, starts[1], finalAt, ends[0])
			}
			deferred = deferred || starts[1] == ends[0]+time.Nanosecond
		}
		if deferred != wantDeferredSpawn {
			t.Errorf("at least one final spawn waited for a slot = %t, want %t", deferred, wantDeferredSpawn)
		}
		if initialHunters != umbrinothFelhunterPerWave || finalHunters != umbrinothFelhunterPerWave {
			t.Errorf("Felhunter spawns = %d initial and %d final, want four in each wave", initialHunters, finalHunters)
		}
		if overlap := maxActiveHunters > umbrinothFelhunterPerWave; overlap != wantHunterOverlap {
			t.Errorf("Felhunter waves overlap = %t with %d simultaneously active, want overlap %t", overlap, maxActiveHunters, wantHunterOverlap)
		}
		if melee[umbrinothFelImpID] == 0 {
			t.Error("expected swings from imps")
		}
		if got := melee[umbrinothFelhunterID] > 0; got != (hunterPlan != umbrinothFelhunterOffTank) {
			t.Errorf("Felhunter melee events = %d with handling option %d", melee[umbrinothFelhunterID], hunterPlan)
		}
		if impSpells[1296422] == 0 {
			t.Error("expected the imps to cast Fel Blast")
		}
		phaseExplosions += impSpells[1296425]
		sim.Cleanup()
	}
	if !wantDeferredSpawn && phaseExplosions == 0 {
		t.Error("expected the imps to cast Phase Explosion")
	}
}
