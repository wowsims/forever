package encounters

import (
	"cmp"
	"slices"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

const (
	umbrinothFelImpID            int32 = 265793
	umbrinothFelguardID          int32 = 266100
	umbrinothFelhunterID         int32 = 266079
	umbrinothFelhunterPerWave          = 4
	umbrinothFelhunterFinalDelay       = 14 * time.Second
)

const (
	umbrinothFelhunterOffTank int32 = iota + 1
	umbrinothFelhunterClear
	umbrinothFelhunterCarry
)

const (
	umbrinothLowExposure int32 = iota + 1
	umbrinothTypicalExposure
	umbrinothHighExposure
)

type umbrinothPortalPressure struct {
	firstFelBlast, finalFelBlast float64
	impMelee, felguardMelee      float64
	impMeleeWindow               time.Duration
}

type umbrinothPullProfile struct {
	portalExposure int32
	soakPattern    int32
	felhunterMode  int32
	healingHPS     float64
	healingByPhase [len(umbrinothHealingWindowEnds)]float64
	portalPressure umbrinothPortalPressure
}

var umbrinothHighPortalPressure = umbrinothPortalPressure{
	firstFelBlast: 0.37, finalFelBlast: 0.51, impMelee: 1, felguardMelee: 0.28, impMeleeWindow: 5800 * time.Millisecond,
}

// Keep each logged pull's Slash strategy, add exposure, and raw external tank HPS together (EV-0317).
var umbrinothLoggedPulls = [...]umbrinothPullProfile{
	{
		portalExposure: umbrinothTypicalExposure,
		soakPattern:    umbrinothRaidSoaks,
		felhunterMode:  umbrinothFelhunterCarry,
		healingHPS:     818.4,
		healingByPhase: [4]float64{802.3, 897.8, 775.7, 903.4},
		portalPressure: umbrinothPortalPressure{firstFelBlast: 0.31, finalFelBlast: 0.27, impMelee: 0.9, felguardMelee: 0.04, impMeleeWindow: 3800 * time.Millisecond},
	},
	{
		portalExposure: umbrinothLowExposure,
		soakPattern:    umbrinothOccasionalSoloSoaks,
		felhunterMode:  umbrinothFelhunterOffTank,
		healingHPS:     760.1,
		healingByPhase: [4]float64{843.7, 655.3, 781.3, 684.0},
	},
	{
		portalExposure: umbrinothHighExposure,
		soakPattern:    umbrinothRaidSoaks,
		felhunterMode:  umbrinothFelhunterCarry,
		healingHPS:     971.2,
		healingByPhase: [4]float64{770.9, 1486.2, 836.0, 1196.7},
		portalPressure: umbrinothPortalPressure{firstFelBlast: 0.78, finalFelBlast: 0.51, impMelee: 1, felguardMelee: 0.28, impMeleeWindow: 5800 * time.Millisecond},
	},
	{
		portalExposure: umbrinothLowExposure,
		soakPattern:    umbrinothRaidSoaks,
		felhunterMode:  umbrinothFelhunterCarry,
		healingHPS:     676.4,
		healingByPhase: [4]float64{697.3, 600.5, 687.6, 658.3},
		portalPressure: umbrinothPortalPressure{firstFelBlast: 0.155, finalFelBlast: 0.024, impMelee: 0.55, impMeleeWindow: 3800 * time.Millisecond},
	},
	{
		portalExposure: umbrinothHighExposure,
		soakPattern:    umbrinothRaidSoaks,
		felhunterMode:  umbrinothFelhunterCarry,
		healingHPS:     850.4,
		healingByPhase: [4]float64{941.7, 884.9, 771.5, 953.8},
		portalPressure: umbrinothHighPortalPressure,
	},
}

func (ai *umbrinothAI) resetTankProfile(sim *core.Simulation) {
	pulls := umbrinothLoggedPulls[:]
	if ai.portalExposure >= umbrinothLowExposure && ai.portalExposure <= umbrinothHighExposure {
		var matching [len(umbrinothLoggedPulls)]umbrinothPullProfile
		pulls = matching[:0]
		for _, pull := range umbrinothLoggedPulls {
			if pull.portalExposure == ai.portalExposure {
				pulls = append(pulls, pull)
			}
		}
	}

	roll := sim.RandomFloat("Infernal Slash strategy")
	pull := pulls[int(roll*float64(len(pulls)))]
	ai.soakPattern = pull.soakPattern
	ai.portalPressure = pull.portalPressure
	ai.felhunterMode = pull.felhunterMode
	ai.setTankHealingWindows(sim, pull)

	if ai.strategy >= umbrinothRaidSoaks && ai.strategy <= umbrinothOccasionalSoloSoaks {
		ai.soakPattern = ai.strategy
	}
	if ai.felhunterPlan >= umbrinothFelhunterOffTank && ai.felhunterPlan <= umbrinothFelhunterCarry {
		ai.felhunterMode = ai.felhunterPlan
	}
}

var umbrinothAddPresets = [...]struct {
	id        int32
	name      string
	slots     int
	minDamage float64
	maxDamage float64
}{
	{umbrinothFelImpID, "Fel Imp", 12, 213, 333},
	{umbrinothFelguardID, "Enraged Felguard", 1, 9670, 11860},
	{umbrinothFelhunterID, "Felhunter", 2 * umbrinothFelhunterPerWave, 110, 177},
}

func registerUmbrinothAdds(raid string) []string {
	var paths []string
	for _, add := range umbrinothAddPresets {
		preset := &core.PresetTarget{
			PathPrefix: raid,
			Config: &proto.Target{
				Id:              add.id,
				Name:            add.name,
				Level:           60,
				MobType:         proto.MobType_MobTypeDemon,
				TankIndex:       0,
				DisabledAtStart: true,
				Stats:           stats.Stats{stats.Armor: core.CreatureArmor(60, proto.Class_ClassWarrior)}.ToProtoArray(),
				SpellSchool:     proto.SpellSchool_SpellSchoolPhysical,
				SwingSpeed:      2,
				ParryHaste:      true,
				MinBaseDamage:   add.minDamage,
				DamageSpread:    add.maxDamage/add.minDamage - 1,
			},
			AI: func() core.TargetAI { return &umbrinothAddAI{id: add.id} },
		}
		core.AddPresetTarget(preset)
		for range add.slots {
			paths = append(paths, preset.Path())
		}
	}
	return paths
}

type umbrinothAddLife struct {
	spawnAt, despawnAt time.Duration
}

type umbrinothAddAI struct {
	id                       int32
	target                   *core.Target
	felBlast, phaseExplosion *core.Spell
	queuedLives              []umbrinothAddLife
	despawnAt, explosionAt   time.Duration
	felBlastChance           float64
}

func (add *umbrinothAddAI) Initialize(target *core.Target, _ *proto.Target) {
	add.target = target
	target.Schedule = add
	target.AutoAttacks.MHConfig().ActionID.Tag = dynamicAddID
	if add.id != umbrinothFelImpID {
		return
	}
	add.felBlast = target.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: 1296422},
		SpellSchool:      core.SpellSchoolFire,
		DefenseType:      core.DefenseTypeMagic,
		ProcMask:         core.ProcMaskSpellDamage,
		Flags:            core.SpellFlagKeepsSwingTimer,
		DamageMultiplier: 1,
		Cast: core.CastConfig{
			DefaultCast: core.Cast{GCD: core.GCDDefault, CastTime: 2 * time.Second},
			IgnoreHaste: true,
		},
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, sim.RollWithLabel(270, 273, "Fel Blast damage"), spell.OutcomeEnemySpellHit)
		},
	})
	add.phaseExplosion = target.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: 1296425},
		SpellSchool:      core.SpellSchoolFire,
		DefenseType:      core.DefenseTypeMagic,
		ProcMask:         core.ProcMaskSpellDamage,
		DamageMultiplier: 1,
		Cast: core.CastConfig{
			DefaultCast: core.Cast{GCD: core.GCDDefault, CastTime: 1500 * time.Millisecond},
			IgnoreHaste: true,
		},
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, sim.RollWithLabel(2940, 3225, "Phase Explosion damage"), spell.OutcomeEnemySpellHit)
		},
	})
}

func (add *umbrinothAddAI) Reset(sim *core.Simulation) {
	add.target.Disable(sim, true)
	add.target.DisableRaidDebuffs(sim)
	add.queuedLives = add.queuedLives[:0]
	add.despawnAt, add.explosionAt = core.NeverExpires, core.NeverExpires
}

func (add *umbrinothAddAI) NextActiveAt(_ *core.Simulation) time.Duration {
	if len(add.queuedLives) > 0 {
		return add.queuedLives[0].spawnAt
	}
	return core.NeverExpires
}

func (add *umbrinothAddAI) DiesAt(_ *core.Simulation) time.Duration {
	if add.target.IsEnabled() {
		return add.despawnAt
	}
	if len(add.queuedLives) > 0 {
		return add.queuedLives[0].despawnAt
	}
	return core.NeverExpires
}

func (add *umbrinothAddAI) ExecuteCustomRotation(sim *core.Simulation) {
	if add.felBlast == nil {
		return
	}

	tank := add.target.CurrentTarget
	if tank != nil && tank.IsEnabled() {
		if sim.CurrentTime >= add.explosionAt {
			add.explosionAt = core.NeverExpires
			if add.phaseExplosion.Cast(sim, tank) {
				return
			}
		}
		if sim.Proc(add.felBlastChance, "Fel Blast on tank") {
			add.felBlast.Cast(sim, tank)
		}
	}
	add.target.ExtendGCDUntil(sim, sim.CurrentTime+2700*time.Millisecond)
}

func (ai *umbrinothAI) schedulePortalWave(sim *core.Simulation, tank *core.Unit, id int32, final bool) {
	adds := ai.adds[id]
	if id == umbrinothFelhunterID && len(adds) > umbrinothFelhunterPerWave {
		if final {
			// Reuse the first four slots when available. The reserve covers overlapping waves.
			adds = slices.Clone(adds)
			firstSpawnAt := sim.CurrentTime + umbrinothFelhunterFinalDelay
			slices.SortStableFunc(adds, func(a, b *umbrinothAddAI) int {
				return cmp.Compare(max(firstSpawnAt, a.availableAt(sim)), max(firstSpawnAt, b.availableAt(sim)))
			})
		}
		adds = adds[:umbrinothFelhunterPerWave]
	}
	for i, add := range adds {
		var delay, lifetime time.Duration
		switch id {
		case umbrinothFelImpID:
			// The two imp groups arrive about six seconds apart (EV-0317).
			delay = 10*time.Second + time.Duration(i/6)*6*time.Second
			lifetime = rollSeconds(sim, [2]float64{48, 76}, "First imp lifetime")
			if final {
				delay += 6 * time.Second
				lifetime = sim.Duration
			}
		case umbrinothFelguardID:
			delay, lifetime = 4*time.Second, 25*time.Second
			if final {
				delay += 4 * time.Second
			}
		case umbrinothFelhunterID:
			stagger := time.Duration(i) * 1500 * time.Millisecond
			delay = 6*time.Second + stagger
			lifetime = rollSeconds(sim, [2]float64{40, 64}, "First felhunter lifetime")
			if final {
				delay = umbrinothFelhunterFinalDelay + stagger
				lifetime = rollSeconds(sim, [2]float64{54, 80}, "Final felhunter lifetime")
			} else if ai.felhunterMode == umbrinothFelhunterCarry {
				lifetime = sim.Duration
			}
		}
		add.scheduleSpawn(sim, ai, tank, sim.CurrentTime+delay, lifetime, final)
	}
}

func (add *umbrinothAddAI) availableAt(sim *core.Simulation) time.Duration {
	if count := len(add.queuedLives); count > 0 {
		return add.queuedLives[count-1].despawnAt + time.Nanosecond
	}
	if add.target.IsEnabled() {
		return add.despawnAt + time.Nanosecond
	}
	return sim.CurrentTime
}

func (add *umbrinothAddAI) scheduleSpawn(sim *core.Simulation, ai *umbrinothAI, tank *core.Unit, spawnAt, lifetime time.Duration, final bool) {
	spawnAt = max(spawnAt, add.availableAt(sim))
	if spawnAt >= sim.Duration {
		return
	}

	life := umbrinothAddLife{spawnAt: spawnAt, despawnAt: min(spawnAt+lifetime, sim.Duration)}
	add.queuedLives = append(add.queuedLives, life)
	queueUmbrinothAddAction(sim, spawnAt, func(sim *core.Simulation) {
		add.queuedLives = slices.Delete(add.queuedLives, 0, 1)
		if ai.boss.IsEnabled() {
			add.spawn(sim, ai, tank, life.despawnAt, final)
		}
	})
}

func (add *umbrinothAddAI) spawn(sim *core.Simulation, ai *umbrinothAI, tank *core.Unit, despawnAt time.Duration, final bool) {
	add.despawnAt, add.explosionAt = despawnAt, core.NeverExpires

	// A tank shared with the boss keeps their current target when the add arrives.
	previousTarget := tank.CurrentTarget
	add.target.CurrentTarget = tank
	add.target.Enable(sim)
	if add.target.CurrentTarget == tank {
		tank.SetCurrentTarget(sim, previousTarget)
	}
	if sim.Log != nil {
		add.target.Log(sim, "Spawned %s", core.GetPresetTargetWithID(add.id).Config.Name)
	}

	if add.despawnAt < sim.Duration {
		queueUmbrinothAddAction(sim, add.despawnAt, func(sim *core.Simulation) {
			add.target.Die(sim, 0)
			add.target.DisableRaidDebuffs(sim)
			add.despawnAt, add.explosionAt = core.NeverExpires, core.NeverExpires
		})
	}

	pressure := ai.portalPressure
	separateTank := add.target.CurrentTarget != tank
	if separateTank {
		pressure = umbrinothHighPortalPressure
	}
	switch add.id {
	case umbrinothFelImpID:
		add.felBlastChance = pressure.firstFelBlast
		if final {
			add.felBlastChance = pressure.finalFelBlast
		}
		add.target.AutoAttacks.CancelMeleeSwing(sim)
		meleeAt := sim.CurrentTime + rollSeconds(sim, [2]float64{0, 24}, "Fel Imp melee window")
		if meleeAt < add.despawnAt && sim.Proc(pressure.impMelee, "Fel Imp melee on tank") {
			queueUmbrinothAddAction(sim, meleeAt, func(sim *core.Simulation) {
				if add.target.IsEnabled() {
					add.target.AutoAttacks.EnableMeleeSwing(sim)
				}
			})
			add.stopMeleeAt(sim, meleeAt+pressure.impMeleeWindow)
		}
		if !final && sim.Proc(0.22, "Phase Explosion on tank") {
			add.explosionAt = sim.CurrentTime + rollSeconds(sim, [2]float64{23, 48}, "Phase Explosion timing")
		}
	case umbrinothFelguardID:
		// The main tank only picks up a felguard intermittently (EV-0317).
		if sim.Proc(pressure.felguardMelee, "Felguard on tank") {
			add.stopMeleeAt(sim, sim.CurrentTime+8*time.Second)
		} else {
			add.target.AutoAttacks.CancelMeleeSwing(sim)
		}
	case umbrinothFelhunterID:
		contact := [...]float64{0, 0.55, 0.75}[ai.felhunterMode-1]
		if !separateTank && !sim.Proc(contact, "Felhunter melee on tank") {
			add.target.AutoAttacks.CancelMeleeSwing(sim)
		}
	}
}

func (add *umbrinothAddAI) stopMeleeAt(sim *core.Simulation, at time.Duration) {
	if at < add.despawnAt {
		queueUmbrinothAddAction(sim, at, add.target.AutoAttacks.CancelMeleeSwing)
	}
}

func queueUmbrinothAddAction(sim *core.Simulation, at time.Duration, action func(*core.Simulation)) {
	pa := sim.GetConsumedPendingActionFromPool()
	pa.NextActionAt = at
	pa.Priority = core.ActionPriorityDOT
	pa.OnAction = action
	sim.AddPendingAction(pa)
}
