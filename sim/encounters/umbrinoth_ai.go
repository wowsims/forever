package encounters

import (
	"math"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

const (
	umbrinothID           int32 = 259913
	umbrinothTuning       int32 = 538
	umbrinothAITick             = 1210 * time.Millisecond
	umbrinothRainChannel        = 6 * time.Second
	umbrinothRainTick           = 500 * time.Millisecond
	umbrinothBerserk            = 8*time.Minute + 30*time.Second
	umbrinothReferenceHPS       = 828.0
)

func addUmbrinoth() {
	const raid = "Barrow Deeps"
	const name = "Umbrinoth"

	core.AddPresetTarget(&core.PresetTarget{
		PathPrefix: raid,
		Config: &proto.Target{
			Id:             umbrinothID,
			Name:           name,
			Level:          63,
			MobType:        proto.MobType_MobTypeDemon,
			CreatureFamily: proto.CreatureFamily_CreatureFamilyWinged, // Winged all fight (EV-0323).
			TankIndex:      0,
			Stats: stats.Stats{
				stats.Health:      2_260_000,
				stats.Armor:       core.CreatureArmor(63, proto.Class_ClassWarrior),
				stats.AttackPower: 321.4,
			}.ToProtoArray(),

			// Melee damage before the content mod and the attack power bonus (EV-0317).
			SpellSchool:   proto.SpellSchool_SpellSchoolPhysical,
			SwingSpeed:    2,
			MinBaseDamage: 3708.5,
			DamageSpread:  0,
			ParryHaste:    true,
			CanCrush:      true,
			TargetInputs: []*proto.TargetInput{
				{
					Label:       "Infernal Slash soakers",
					Tooltip:     "Fixed number of players sharing each Slash, including the tank. The default is the tank and five ranged players. Use 0 to follow the soak strategy.",
					InputType:   proto.InputType_Number,
					NumberValue: 6,
				},
				{
					Label:       "Infernal Slash strategy",
					Tooltip:     "Raid soaks shares each Slash among six to ten players, including the tank. Logged mix uses the soak strategy from the same kill as the add exposure.",
					InputType:   proto.InputType_Enum,
					EnumValue:   umbrinothRaidSoaks,
					EnumOptions: []string{"Logged mix", "Raid soaks", "Frequent solo soaks", "Two-player soaks", "Occasional solo soaks"},
				},
				{
					Label:       "Imp and Felguard exposure",
					Tooltip:     "Chooses the logged imp and Felguard exposures. At 828 Incoming HPS, the healing budget follows the sampled kill's portal phases. Changing Incoming HPS scales the budget.",
					InputType:   proto.InputType_Enum,
					EnumOptions: []string{"Logged mix", "Low", "Typical", "High"},
				},
				{
					Label:       "Felhunter handling",
					Tooltip:     "Whether the boss tank handles Felhunters and whether the first four live into the final wave.",
					InputType:   proto.InputType_Enum,
					EnumOptions: []string{"Logged mix", "Off-tanked", "Cleared before final wave", "First wave overlaps final wave"},
				},
			},
		},
		ExpectedStatMod: umbrinothTuning,
		AI:              func() core.TargetAI { return &umbrinothAI{} },
	})
	// At the preset's reference HPS, each pull uses its logged external healing rate (EV-0317).
	core.AddPresetEncounter(name, append([]string{raid + "/" + name}, registerUmbrinothAdds(raid)...), nil).HealingModel = &proto.HealingModel{
		Hps:               umbrinothReferenceHPS,
		CadenceSeconds:    0.81,
		CadenceVariation:  2.44,
		AbsorbFrac:        0.0255,
		BurstWindow:       6,
		InspirationUptime: 0.244,
	}
}

type umbrinothAI struct {
	boss           *core.Target
	soakers        int
	strategy       int32
	portalExposure int32
	felhunterPlan  int32
	soakPattern    int32
	portalPressure umbrinothPortalPressure
	felhunterMode  int32
	healingWindows [len(umbrinothHealingWindowEnds)]umbrinothHealingWindow

	slash, rain, marks, might, caveIn, berserk, remains *core.Spell
	tears                                               [6]*core.Spell
	berserkAura                                         *core.Aura
	chaosFlames, doomSplash                             *core.Spell
	adds                                                map[int32][]*umbrinothAddAI

	phase        int
	phaseAt      [4]time.Duration
	slashRollAt  time.Duration
	caveInRollAt time.Duration
	firstSlash   bool
	secondSoak   bool
}

func (ai *umbrinothAI) Initialize(target *core.Target, config *proto.Target) {
	ai.boss = target
	inputs := config.GetTargetInputs()
	if len(inputs) > 0 && inputs[0].GetNumberValue() >= 1 {
		ai.soakers = int(min(math.Round(inputs[0].GetNumberValue()), 11))
	}
	if len(inputs) > 1 {
		ai.strategy = inputs[1].GetEnumValue()
	}
	if len(inputs) > 2 {
		ai.portalExposure = inputs[2].GetEnumValue()
	}
	if len(inputs) > 3 {
		ai.felhunterPlan = inputs[3].GetEnumValue()
	}

	ai.registerSlash()
	ai.registerRain()
	ai.registerMarks()
	ai.registerPhases()
	ai.registerBerserk()
	if tank := target.CurrentTarget; tank != nil {
		tank.SetHealingModelBudget(ai.tankHealingBudgetSeconds)
	}

	ai.adds = make(map[int32][]*umbrinothAddAI)
	for _, preset := range umbrinothAddPresets {
		for _, enemy := range target.Env.Encounter.AllTargets {
			add, ok := enemy.AI.(*umbrinothAddAI)
			if !ok || add.id != preset.id {
				continue
			}
			ai.adds[add.id] = append(ai.adds[add.id], add)
			if len(ai.adds[add.id]) == preset.slots {
				break
			}
		}
	}
}

func (ai *umbrinothAI) registerCast(id int32, castTime, cooldown time.Duration, effect core.ApplySpellResults) *core.Spell {
	config := core.SpellConfig{
		ActionID: core.ActionID{SpellID: id},
		Flags:    core.SpellFlagAPL,
		Cast: core.CastConfig{
			DefaultCast: core.Cast{GCD: core.GCDDefault, CastTime: castTime},
			IgnoreHaste: true,
		},
		ApplyEffects: effect,
	}
	if cooldown > 0 {
		config.Cast.CD = core.Cooldown{Timer: ai.boss.NewTimer(), Duration: cooldown}
	}
	return ai.boss.RegisterSpell(config)
}

func (ai *umbrinothAI) registerTrigger(id int32, effect core.ApplySpellResults) *core.Spell {
	return ai.boss.RegisterSpell(core.SpellConfig{
		ActionID:     core.ActionID{SpellID: id},
		ApplyEffects: effect,
	})
}

const (
	umbrinothRaidSoaks int32 = iota + 1
	umbrinothFrequentSoloSoaks
	umbrinothPairedSoaks
	umbrinothOccasionalSoloSoaks
)

// Cumulative soak counts within each raid strategy (EV-0317).
var (
	umbrinothRaidSoakCounts = [3][11]int{
		{6, 11, 12, 14, 24, 35, 49, 72, 96, 144, 144},
		{0, 0, 0, 0, 0, 0, 0, 0, 1, 3, 3},
		{2, 2, 2, 4, 8, 14, 22, 31, 48, 83, 85},
	}
	umbrinothFrequentSoloSoakCounts = [3][11]int{
		{30, 30, 30, 30, 30, 31, 32, 34, 34, 38, 38},
		{2, 3, 3, 3, 3, 3, 5, 6, 10, 17, 17},
		{2, 2, 2, 3, 4, 4, 4, 7, 7, 14, 15},
	}
	umbrinothOccasionalSoloSoakCounts = [3][11]int{
		{6, 7, 7, 7, 7, 7, 9, 10, 13, 16, 16},
		{},
		{0, 0, 1, 1, 1, 2, 3, 5, 5, 6, 7},
	}
)

func (ai *umbrinothAI) slashSoakers(sim *core.Simulation, stacks int32, previousSoakers int) int {
	if ai.soakers > 0 {
		return ai.soakers
	}
	if ai.soakPattern == umbrinothPairedSoaks {
		return 2
	}
	counts := &umbrinothRaidSoakCounts
	switch ai.soakPattern {
	case umbrinothFrequentSoloSoaks:
		counts = &umbrinothFrequentSoloSoakCounts
	case umbrinothOccasionalSoloSoaks:
		counts = &umbrinothOccasionalSoloSoakCounts
	}
	row := &counts[0]
	if stacks > 0 {
		row = &counts[2]
		if previousSoakers == 1 && counts[1][len(row)-1] > 0 {
			row = &counts[1]
		}
	}
	minSoakers, maxSoakers := 1, len(row)
	floor := 0
	if ai.strategy == umbrinothRaidSoaks {
		minSoakers, maxSoakers = 6, 10
		floor = row[minSoakers-2] // Keep the shared-hit frequencies within the raid's soak range (EV-0317).
	} else if stacks > 1 && previousSoakers == 1 {
		// The logged solo repeats after a solo only occurred with one active stack.
		floor = row[0]
	}
	roll := float64(floor) + sim.RandomFloat("Infernal Slash soakers")*float64(row[maxSoakers-1]-floor)
	for soakers := minSoakers; soakers < maxSoakers; soakers++ {
		if roll < float64(row[soakers-1]) {
			return soakers
		}
	}
	return maxSoakers
}

func (ai *umbrinothAI) rollSlash(sim *core.Simulation) bool {
	if ai.firstSlash {
		return true
	}
	// Few Slashes land on the first ready tick. Fit the later rolls to the observed gaps (EV-0317).
	chances := [...]float64{0.10, 0.24, 0.30, 0.50, 0.78}
	tick := int((sim.CurrentTime - ai.slash.CD.ReadyAt()) / umbrinothAITick)
	return sim.Proc(chances[min(tick, len(chances)-1)], "Infernal Slash timing")
}

func (ai *umbrinothAI) registerSlash() {
	id := core.ActionID{SpellID: 1295687}
	vulnerability := ai.boss.NewAllyAuraArray(func(unit *core.Unit) *core.Aura {
		return unit.RegisterAura(core.Aura{
			Label:     "Infernal Slash" + ai.boss.Label,
			ActionID:  id,
			Duration:  20 * time.Second,
			MaxStacks: 10,
		})
	})
	previousSoakers := make([]int, len(vulnerability))

	hit := ai.boss.RegisterSpell(core.SpellConfig{
		ActionID:         id,
		SpellSchool:      core.SpellSchoolFire,
		DefenseType:      core.DefenseTypeMagic,
		ProcMask:         core.ProcMaskSpellDamage,
		Flags:            core.SpellFlagIgnoreResists, // Infernal Slash bypasses resistance (EV-0317).
		DamageMultiplier: 1,
	})
	ai.slash = ai.registerCast(1295903, 1500*time.Millisecond, 15500*time.Millisecond, func(sim *core.Simulation, tank *core.Unit, _ *core.Spell) {
		soakers := ai.slashSoakers(sim, vulnerability.Get(tank).GetStacks(), previousSoakers[tank.UnitIndex])
		damage := 10048.0 / float64(soakers)
		deal := func(player *core.Unit) {
			aura := vulnerability.Get(player)
			// Each active stack uses the split from the last Slash that hit this player (EV-0317).
			multiplier := 1.0
			if previous := previousSoakers[player.UnitIndex]; previous > 0 {
				multiplier += 0.5 * float64(aura.GetStacks()) / float64(previous)
			}
			hit.CalcAndDealDamage(sim, player, damage*multiplier, hit.OutcomeAlwaysHit)
			previousSoakers[player.UnitIndex] = soakers
			aura.Activate(sim)
			aura.AddStack(sim)
		}
		deal(tank)

		start := 0
		if ai.secondSoak && 2*(soakers-1) < len(sim.Raid.AllPlayerUnits) {
			start = soakers - 1
		}
		ai.secondSoak = !ai.secondSoak
		count := 0
		for _, player := range sim.Raid.AllPlayerUnits {
			if player == tank || !player.IsEnabled() {
				continue
			}
			if count >= start && count < start+soakers-1 {
				deal(player)
			}
			count++
		}
	})
}

func (ai *umbrinothAI) registerRain() {
	channel := ai.boss.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: 1295722},
		Flags:            core.SpellFlagChanneled | core.SpellFlagFullResistanceTicks | core.SpellFlagNoOnCastComplete,
		SpellSchool:      core.SpellSchoolFire,
		ProcMask:         core.ProcMaskSpellDamage,
		DamageMultiplier: 1,
		Dot: core.DotConfig{
			Aura: core.Aura{
				Label: "Rain of Chaos",
				OnGain: func(_ *core.Aura, sim *core.Simulation) {
					ai.boss.AutoAttacks.CancelMeleeSwing(sim)
				},
				OnExpire: func(_ *core.Aura, sim *core.Simulation) {
					if sim.CurrentTime >= sim.Duration {
						return
					}
					// A hardcast ready at channel end can hold the next swing.
					sim.RunAt(sim.CurrentTime, core.ActionPriorityLow, func(sim *core.Simulation) {
						if ai.boss.IsEnabled() && !ai.boss.IsChanneling() {
							ai.boss.AutoAttacks.EnableMeleeSwing(sim)
						}
					})
				},
			},
			IsAOE:         true,
			TickLength:    umbrinothRainTick,
			NumberOfTicks: int32(umbrinothRainChannel / umbrinothRainTick),
			OnTick: func(sim *core.Simulation, _ *core.Unit, dot *core.Dot) {
				// Damage lands at the start of each half-second interval (EV-0317).
				if dot.RemainingTicks() == 0 {
					return
				}
				for _, player := range sim.Raid.AllPlayerUnits {
					if player.IsEnabled() {
						dot.Spell.CalcAndDealPeriodicDamage(sim, player, 464, dot.OutcomeTick)
					}
				}
			},
		},
		ApplyEffects: func(sim *core.Simulation, tank *core.Unit, spell *core.Spell) {
			dot := spell.AOEDot()
			dot.Apply(sim)
			spell.CalcAndDealOutcome(sim, tank, spell.OutcomeAlwaysHitNoHitCounter)
			dot.TickOnce(sim)
		},
	})
	ai.rain = ai.registerCast(1295719, 500*time.Millisecond, 31050*time.Millisecond, func(sim *core.Simulation, tank *core.Unit, _ *core.Spell) {
		channel.Cast(sim, tank)
	})
}

func (ai *umbrinothAI) registerMarks() {
	ai.registerMarkDamage()
	doomID := core.ActionID{SpellID: 1295704}
	chaosID := core.ActionID{SpellID: 1295767}
	doomAura := ai.boss.NewAllyAuraArray(func(unit *core.Unit) *core.Aura {
		return unit.RegisterAura(core.Aura{Label: "Mark of Doom" + ai.boss.Label, ActionID: doomID, Duration: 10 * time.Second})
	})
	chaosAura := ai.boss.NewAllyAuraArray(func(unit *core.Unit) *core.Aura {
		return unit.RegisterAura(core.Aura{Label: "Mark of Chaos" + ai.boss.Label, ActionID: chaosID, Duration: 10 * time.Second})
	})
	doom := ai.registerTrigger(doomID.SpellID, func(sim *core.Simulation, player *core.Unit, _ *core.Spell) {
		aura := doomAura.Get(player)
		aura.Activate(sim)
		sim.RunAt(sim.CurrentTime+umbrinothDoomDispelDelay, core.ActionPriorityGCD, aura.Deactivate)
	})
	chaos := ai.registerTrigger(chaosID.SpellID, func(sim *core.Simulation, player *core.Unit, _ *core.Spell) {
		chaosAura.Get(player).Activate(sim)
	})
	ai.marks = ai.registerCast(1296016, 0, 40*time.Second, func(sim *core.Simulation, tank *core.Unit, _ *core.Spell) {
		ai.castMarkDamage(sim, tank)
		var eligible []*core.Unit
		for _, player := range sim.Raid.AllPlayerUnits {
			if player != tank && player.IsEnabled() {
				eligible = append(eligible, player)
			}
		}
		if len(eligible) == 0 {
			return
		}
		index := int(sim.RandomFloat("Mark of Doom target") * float64(len(eligible)))
		doom.Cast(sim, eligible[index])
		if len(eligible) > 1 {
			second := int(sim.RandomFloat("Mark of Chaos target") * float64(len(eligible)-1))
			if second >= index {
				second++
			}
			chaos.Cast(sim, eligible[second])
		}
	})
}

func (ai *umbrinothAI) registerPhases() {
	ai.tears[0] = ai.registerCast(1295984, 3*time.Second, 0, func(sim *core.Simulation, tank *core.Unit, _ *core.Spell) {
		ai.schedulePortalWave(sim, tank, umbrinothFelImpID, false)
	})
	ai.tears[1] = ai.registerCast(1296468, 3*time.Second, 0, func(sim *core.Simulation, tank *core.Unit, _ *core.Spell) {
		ai.schedulePortalWave(sim, tank, umbrinothFelguardID, false)
	})
	ai.tears[2] = ai.registerCast(1296469, 3*time.Second, 0, func(sim *core.Simulation, tank *core.Unit, _ *core.Spell) {
		ai.schedulePortalWave(sim, tank, umbrinothFelhunterID, false)
	})
	for i, id := range [...]int32{1301741, 1304892, 1304890} {
		ai.tears[i+3] = ai.registerTrigger(id, nil)
	}

	mightID := core.ActionID{SpellID: 1295981}
	mightAura := ai.boss.RegisterAura(core.Aura{
		Label:    "Might of the Legion",
		ActionID: mightID,
		Duration: core.NeverExpires,
	}).AttachMultiplyMeleeSpeed(1.15)
	ai.might = ai.registerTrigger(mightID.SpellID, mightAura.ActivateOnCast)

	caveID := core.ActionID{SpellID: 1295983}
	stuns := ai.boss.NewAllyAuraArray(func(unit *core.Unit) *core.Aura {
		return unit.RegisterStunAura("Cave In"+ai.boss.Label, caveID, 2*time.Second)
	})
	ai.caveIn = ai.registerCast(caveID.SpellID, 4*time.Second, 0, func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		for _, player := range sim.Raid.AllPlayerUnits {
			if player.IsEnabled() {
				core.ApplyStun(sim, stuns.Get(player))
			}
		}
	})
	ai.remains = ai.registerTrigger(1308537, nil)
}

func (ai *umbrinothAI) registerBerserk() {
	id := core.ActionID{SpellID: 1289125}
	physicalDamage := &ai.boss.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical]
	ai.berserkAura = ai.boss.RegisterAura(core.Aura{
		Label:    "Berserk",
		ActionID: id,
		Duration: core.NeverExpires,
	}).AttachMultiplyMeleeSpeed(2.5).
		AttachMultiplicativePseudoStatBuff(physicalDamage, 6) // Berserk damage multiplier in EV-0317.
	ai.berserk = ai.registerTrigger(id.SpellID, ai.berserkAura.ActivateOnCast)
}

func (ai *umbrinothAI) Reset(sim *core.Simulation) {
	ai.boss.AutoAttacks.RandomizeMeleeTiming(sim)
	ai.phase = 0
	ai.firstSlash = true
	ai.secondSoak = false
	ai.resetTankProfile(sim)

	// The encounter models health thresholds as shares of the selected duration (EV-0317).
	finalPhase := 1 - sim.Encounter.ExecuteProportion_20
	for i, proportion := range [...]float64{0.18, 0.40, 0.61, finalPhase} {
		ai.phaseAt[i] = time.Duration(min(proportion, finalPhase) * float64(sim.Duration))
	}

	ai.slashRollAt = rollSeconds(sim, [2]float64{10.05, 11.12}, "First Infernal Slash")
	ai.rain.CD.Set(30 * time.Second)
	ai.marks.CD.Set(15500 * time.Millisecond)
	ai.caveInRollAt = core.NeverExpires

	sim.RunAt(sim.Duration-time.Nanosecond, core.ActionPriorityLow, func(sim *core.Simulation) {
		if ai.boss.IsEnabled() {
			ai.remains.Cast(sim, &ai.boss.Unit)
		}
	})
}

func (ai *umbrinothAI) ExecuteCustomRotation(sim *core.Simulation) {
	tank := ai.boss.CurrentTarget
	if tank == nil {
		if len(sim.Raid.AllPlayerUnits) == 0 {
			return
		}
		tank = sim.Raid.AllPlayerUnits[0]
	}

	now := sim.CurrentTime
	if now >= umbrinothBerserk && !ai.berserkAura.IsActive() {
		ai.berserk.Cast(sim, &ai.boss.Unit)
	}

	if ai.phase < len(ai.phaseAt) && now >= ai.phaseAt[ai.phase] {
		if ai.phase < 3 {
			if ai.tears[ai.phase].Cast(sim, tank) {
				ai.phase++
				return
			}
		} else {
			for _, tear := range ai.tears[3:] {
				tear.Cast(sim, &ai.boss.Unit)
			}
			ai.might.Cast(sim, &ai.boss.Unit)
			ai.schedulePortalWave(sim, tank, umbrinothFelImpID, true)
			ai.schedulePortalWave(sim, tank, umbrinothFelguardID, true)
			ai.schedulePortalWave(sim, tank, umbrinothFelhunterID, true)
			ai.caveInRollAt = now + 17*time.Second
			ai.phase++
		}
	}

	if ai.rain.IsReady(sim) && ai.rain.Cast(sim, tank) {
		return
	}
	if ai.marks.IsReady(sim) && ai.marks.Cast(sim, tank) {
		return
	}
	if now >= ai.caveInRollAt {
		ai.caveInRollAt = now + umbrinothAITick
		if sim.Proc(0.17, "Cave In timing") && ai.caveIn.Cast(sim, tank) {
			ai.caveInRollAt = core.NeverExpires
			return
		}
	}
	if now >= ai.slashRollAt && ai.slash.IsReady(sim) {
		ai.slashRollAt = now + umbrinothAITick
		if ai.rollSlash(sim) && ai.slash.Cast(sim, tank) {
			ai.firstSlash = false
			return
		}
	}

	next := min(ai.rain.CD.ReadyAt(), ai.marks.CD.ReadyAt(), max(ai.slashRollAt, ai.slash.CD.ReadyAt()), ai.caveInRollAt)
	if ai.phase < len(ai.phaseAt) {
		next = min(next, ai.phaseAt[ai.phase])
	}
	if !ai.berserkAura.IsActive() {
		next = min(next, umbrinothBerserk)
	}
	if next <= now {
		next = now + umbrinothAITick
	}
	ai.boss.ExtendGCDUntil(sim, next)
}
