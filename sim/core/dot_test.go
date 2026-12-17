package core

import (
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/stats"
)

func init() {
	RegisterAgentFactory(
		proto.Player_ElementalShaman{},
		proto.Spec_SpecElementalShaman,
		NewFakeElementalShaman,
		func(player *proto.Player, spec any) {
			playerSpec, ok := spec.(*proto.Player_ElementalShaman)
			if !ok {
				panic("Invalid spec value for Elemental Shaman!")
			}
			player.Spec = playerSpec
		},
	)
}

type FakeAgent struct {
	Spell *Spell
	Dot   *Dot
	Character
	Init func()
}

func (fa *FakeAgent) GetCharacter() *Character {
	return &fa.Character
}

func (fa *FakeAgent) Initialize() {
	if fa.Init != nil {
		fa.Init()
	}
}

func (fa *FakeAgent) ApplyTalents()                  {}
func (fa *FakeAgent) Reset(_ *Simulation)            {}
func (fa *FakeAgent) OnGCDReady(_ *Simulation)       {}
func (fa *FakeAgent) OnEncounterStart(_ *Simulation) {}

func NewFakeElementalShaman(char *Character, _ *proto.Player, _ *proto.Raid) Agent {
	fa := &FakeAgent{
		Character: *char,
	}

	fa.Init = func() {
		fa.Spell = fa.RegisterSpell(SpellConfig{
			ActionID:    ActionID{SpellID: 42},
			SpellSchool: SpellSchoolShadow,
			ProcMask:    ProcMaskSpellDamage,
			Flags:       SpellFlagIgnoreResists,
			Cast:        CastConfig{},

			BonusCritPercent: 3,
			DamageMultiplier: 1.5,
			ThreatMultiplier: 1,

			Dot: DotConfig{
				Aura: Aura{
					Label: "fakedot",
				},
				NumberOfTicks:       6,
				TickLength:          time.Second * 3,
				AffectedByCastSpeed: false,
				BonusCoefficient:    1,

				OnSnapshot: func(sim *Simulation, target *Unit, dot *Dot) {
					dot.Snapshot(target, 100)
				},
				OnTick: func(sim *Simulation, target *Unit, dot *Dot) {
					dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				},
			},

			ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
				result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHit)
				if result.Landed() {
					spell.Dot(target).Apply(sim)
				}
				spell.DealOutcome(sim, result)
			},
		})
		fa.Dot = fa.Spell.CurDot()
	}

	return fa
}

func SetupFakeSim() *Simulation {
	sim := NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{
			RandomSeed: 100,
		},
		Raid: &proto.Raid{
			Parties: []*proto.Party{
				{
					Players: []*proto.Player{
						{
							Name:      "Caster",
							Class:     proto.Class_ClassShaman,
							Buffs:     &proto.IndividualBuffs{},
							Spec:      &proto.Player_ElementalShaman{},
							Equipment: &proto.EquipmentSpec{},
						},
					},
					Buffs: &proto.PartyBuffs{},
				},
			},
		},
		Encounter: &proto.Encounter{
			Targets: []*proto.Target{
				{Name: "target", Level: 60, MobType: proto.MobType_MobTypeDemon},
			},
			Duration: 180,
		},
	}, simsignals.CreateSignals())
	sim.Reset()

	return sim
}

func expectDotTickDamage(t *testing.T, sim *Simulation, dot *Dot, expectedDamage float64) {
	damageBefore := dot.Spell.SpellMetrics[0].TotalDamage
	dot.TickOnce(sim)
	damageAfter := dot.Spell.SpellMetrics[0].TotalDamage
	delta := damageAfter - damageBefore

	if !WithinToleranceFloat64(expectedDamage, delta, 0.01) {
		t.Fatalf("Incorrect tick damage applied: Expected: %0.3f, Actual: %0.3f", expectedDamage, delta)
	}
}

func TestBleedDoesNotLandOnAnImmuneTarget(t *testing.T) {
	sim := SetupFakeSim()
	fa := sim.Raid.Parties[0].Players[0].(*FakeAgent)
	fa.Dot.Unit.BleedImmune = true

	fa.Dot.Apply(sim)
	if !fa.Dot.IsActive() {
		t.Fatal("a Dot that is not a bleed did not land on a bleed-immune target")
	}
	fa.Dot.Deactivate(sim)

	fa.Spell.Flags |= SpellFlagBleed
	fa.Dot.Apply(sim)
	if fa.Dot.IsActive() {
		t.Fatal("a bleed landed on a bleed-immune target")
	}

	fa.Dot.Unit.BleedImmune = false
	fa.Dot.Apply(sim)
	if !fa.Dot.IsActive() {
		t.Fatal("a bleed did not land on a target that takes bleeds")
	}
}

func TestBleedHitMissesAnImmuneTarget(t *testing.T) {
	sim := SetupFakeSim()
	fa := sim.Raid.Parties[0].Players[0].(*FakeAgent)
	target := sim.Encounter.AllTargetUnits[0]
	target.BleedImmune = true
	always := func(_ *Simulation, result *SpellResult, _ *AttackTable) { result.Outcome = OutcomeHit }

	if result := fa.Spell.CalcDamage(sim, target, 100, always); !result.Landed() {
		t.Fatal("a spell with no bleed hit missed a bleed-immune target")
	}
	fa.Spell.Flags |= SpellFlagBleed
	if result := fa.Spell.CalcDamage(sim, target, 100, always); result.Landed() || result.Damage != 0 {
		t.Fatalf("a bleed hit landed for %v on a bleed-immune target", result.Damage)
	}
	if result := fa.Spell.CalcOutcome(sim, target, always); result.Landed() {
		t.Fatal("a bleed outcome landed on a bleed-immune target")
	}
	target.BleedImmune = false
	if result := fa.Spell.CalcDamage(sim, target, 100, always); !result.Landed() {
		t.Fatal("a bleed hit missed a target that takes bleeds")
	}
}

func TestChanneledTicksKeepTheTicksTheChannelStartedWith(t *testing.T) {
	var shorterTicks *SpellMod
	ct := newChannelTest(func(_ *channelTest, char *Character) *Spell {
		shorterTicks = char.AddDynamicMod(SpellModConfig{Kind: SpellMod_DotTickLength_Flat, SpellFlag: SpellFlagChanneled, TimeValue: -500 * time.Millisecond})
		return char.RegisterSpell(manaChannelConfig(5, false))
	})
	ticks := ct.rot.newValueSpellChanneledTicks(&proto.APLValueSpellChanneledTicks{SpellId: ct.spell.ActionID.ToProto()}, nil)

	ct.start()
	shorterTicks.Activate()
	ct.spell.Cast(ct.sim, ct.fw.CurrentTarget)
	shorterTicks.Deactivate() // the mod drops once the channel has taken its 0.5 s ticks

	for want := int32(1); want <= 4; want++ {
		ct.runUntil(time.Duration(want) * 500 * time.Millisecond)
		if got := ticks.GetInt(ct.sim); got != want {
			t.Fatalf("Channeled Ticks after tick %d = %d, want %d", want, got, want)
		}
	}
}

// A four-tick, 8 s channel at a cast speed, run past its end: the ticks it dealt and when it ended.
func hastedChannelTicks(castSpeed float64, keepsDuration bool) (int32, time.Duration) {
	ct := newChannelTest(func(_ *channelTest, char *Character) *Spell {
		config := manaChannelConfig(4, false)
		config.Dot.TickLength = 2 * time.Second
		config.Dot.AffectedByCastSpeed = true
		config.Dot.HasteKeepsDuration = keepsDuration
		return char.RegisterSpell(config)
	})
	ct.start()
	ct.fw.MultiplyCastSpeed(ct.sim, castSpeed)
	ct.spell.Cast(ct.sim, ct.fw.CurrentTarget)
	ct.runUntil(10 * time.Second)
	return ct.spell.Dot(ct.fw.CurrentTarget).TickCount(), ct.channelEnd[0]
}

func TestHasteKeepsDurationFitsTheHastedTicksInTheDuration(t *testing.T) {
	for _, c := range []struct {
		castSpeed float64
		ticks     int32
		end       time.Duration
	}{
		{1, 4, 8 * time.Second},
		{1.15, 4, 4 * 1739 * time.Millisecond},
		{1.25, 5, 8 * time.Second},
		{1.63, 6, 6 * 1227 * time.Millisecond},
	} {
		ticks, end := hastedChannelTicks(c.castSpeed, true)
		if ticks != c.ticks || end != c.end {
			t.Errorf("at %.2fx cast speed the channel dealt %d ticks and ended at %v, want %d and %v",
				c.castSpeed, ticks, end, c.ticks, c.end)
		}
	}
	if ticks, _ := hastedChannelTicks(1.15, false); ticks != 5 {
		t.Errorf("without HasteKeepsDuration at 1.15x cast speed the channel dealt %d ticks, want the nearest whole 5", ticks)
	}
}

// A started test whose spell is a five-tick dot, and that dot on the target.
func newFakeDotTest() (*channelTest, *Dot) {
	ct := newChannelTest(func(_ *channelTest, char *Character) *Spell {
		return char.RegisterSpell(fakeWarlockDot(910301, "Dot", ClassFlags{}, 0))
	})
	ct.start()
	return ct, ct.spell.Dot(ct.fw.CurrentTarget)
}

func TestDotTickCountKeepsTheTicksDoneOnExtend(t *testing.T) {
	ct, dot := newFakeDotTest()
	ct.spell.Cast(ct.sim, ct.fw.CurrentTarget)

	ct.runUntil(3 * time.Second)
	dot.DurationExtend(ct.sim, 2*time.Second)
	if got := dot.TickCount(); got != 3 {
		t.Fatalf("tick count after 3 ticks and an extension = %d, want 3", got)
	}
	ct.runUntil(4 * time.Second)
	if got := dot.TickCount(); got != 4 {
		t.Fatalf("tick count after the next tick = %d, want 4", got)
	}
}

// Extensions shorter than a tick leave the tick timer alone, and an end between two ticks deals a whole tick.
func TestDotExtendExpiryKeepsTheTickTimer(t *testing.T) {
	var damage []float64
	ct := newChannelTest(func(_ *channelTest, char *Character) *Spell {
		config := fakeWarlockDot(910301, "Dot", ClassFlags{}, 0)
		tick := config.Dot.OnTick
		config.Dot.OnTick = func(sim *Simulation, target *Unit, dot *Dot) {
			damage = append(damage, dot.SnapshotBaseDamage)
			tick(sim, target, dot)
		}
		return char.RegisterSpell(config)
	})
	ct.start()
	ct.spell.Cast(ct.sim, ct.fw.CurrentTarget)
	dot := ct.spell.Dot(ct.fw.CurrentTarget)
	ticks, period, end := dot.RemainingTicks(), dot.TickPeriod(), dot.ExpiresAt()

	ct.runUntil(period + period/2)
	next := dot.NextTickAt()
	// Three quarters of a tick more leave room for a short tick, three quarters again for a whole and a short one.
	for i, left := range []int32{ticks, ticks + 1} {
		end += period * 3 / 4
		dot.ExtendExpiry(ct.sim, period*3/4, time.Hour)
		if dot.NextTickAt() != next || dot.ExpiresAt() != end || dot.RemainingTicks() != left {
			t.Fatalf("after extension %d: next tick %v, end %v, %d ticks left, want %v, %v, %d",
				i+1, dot.NextTickAt(), dot.ExpiresAt(), dot.RemainingTicks(), next, end, left)
		}
	}

	ct.runUntil(end - time.Millisecond)
	if got := dot.NextTickAt(); got != end {
		t.Errorf("the short tick is due at %v, want the moved end %v", got, end)
	}
	if !dot.IsActive() || dot.TickCount() != ticks+1 || dot.RemainingTicks() != 1 {
		t.Errorf("just before the moved end the dot is up %v after %d ticks with %d left, want up after %d with one",
			dot.IsActive(), dot.TickCount(), dot.RemainingTicks(), ticks+1)
	}
	ct.runUntil(end + SpellBatchWindow)
	if dot.IsActive() || dot.TickCount() != ticks+2 || damage[len(damage)-1] != damage[0] {
		t.Errorf("past the moved end the dot is up %v after %d ticks, the last for %v, want down after %d, each for %v",
			dot.IsActive(), dot.TickCount(), damage[len(damage)-1], ticks+2, damage[0])
	}
	dot.ExtendExpiry(ct.sim, period, time.Hour)
	if dot.IsActive() {
		t.Error("an extension put an ended dot back up")
	}
}

// A dot dropped as the fight starts has dealt nothing.
func TestDotDroppedAtZeroDealsNoTick(t *testing.T) {
	ct, dot := newFakeDotTest()
	dot.Apply(ct.sim)
	dot.Deactivate(ct.sim)
	if ct.sim.CurrentTime != 0 || dot.TickCount() != 0 {
		t.Errorf("a dot dropped at %v dealt %d ticks, want none at 0", ct.sim.CurrentTime, dot.TickCount())
	}
}

// An extension leaves at most the longest duration it is given, which also cuts a dot with more than that left.
func TestDotExtendExpiryLeavesAtMostTheLongest(t *testing.T) {
	ct, dot := newFakeDotTest()
	ct.spell.Cast(ct.sim, ct.fw.CurrentTarget)
	period, full := dot.TickPeriod(), dot.Duration

	at := period / 4
	ct.runUntil(at)
	dot.ExtendExpiry(ct.sim, period, full)
	if got := dot.ExpiresAt(); got != at+full {
		t.Fatalf("an extension past the full duration ends the dot at %v, want %v", got, at+full)
	}
	longest := period + period/2
	dot.ExtendExpiry(ct.sim, period, longest)
	if got := dot.ExpiresAt(); got != at+longest {
		t.Fatalf("an extension with %v as the longest ends the dot at %v, want %v", longest, got, at+longest)
	}
	ct.runUntil(at + longest + SpellBatchWindow)
	if dot.IsActive() || dot.TickCount() != 2 {
		t.Errorf("past the cut end the dot is up %v after %d ticks, want down after 2", dot.IsActive(), dot.TickCount())
	}
}

// A dot refreshed or dropped before its moved end deals no short tick, and the next one ends on a tick.
func TestDotEndedBeforeItsMovedEndDealsNoShortTick(t *testing.T) {
	ct, dot := newFakeDotTest()
	ct.spell.Cast(ct.sim, ct.fw.CurrentTarget)
	ticks, period := dot.RemainingTicks(), dot.TickPeriod()

	ct.runUntil(period + period/2)
	dot.ExtendExpiry(ct.sim, period/4, time.Hour)
	dot.Deactivate(ct.sim)
	if got := dot.TickCount(); got != 1 {
		t.Fatalf("a dot dropped before its moved end dealt %d ticks, want 1", got)
	}
	dot.Apply(ct.sim)
	ct.runUntil(dot.ExpiresAt() + SpellBatchWindow)
	if got := dot.TickCount(); got != ticks {
		t.Errorf("the next application dealt %d ticks, want %d", got, ticks)
	}
}

func TestDotSnapshot(t *testing.T) {
	sim := SetupFakeSim()
	fa := sim.Raid.Parties[0].Players[0].(*FakeAgent)

	fa.Dot.Apply(sim)
	expectDotTickDamage(t, sim, fa.Dot, 150) // (100) * 1.5
}

func TestDotSnapshotSpellDamage(t *testing.T) {
	sim := SetupFakeSim()
	fa := sim.Raid.Parties[0].Players[0].(*FakeAgent)

	fa.Dot.Apply(sim)
	expectDotTickDamage(t, sim, fa.Dot, 150) // (100) * 1.5

	// Spell power shouldn't get applied because dot was already snapshot.
	fa.GetCharacter().AddStatDynamic(sim, stats.SpellDamage, 100)
	expectDotTickDamage(t, sim, fa.Dot, 150) // (100) * 1.5

	fa.Dot.Deactivate(sim)
	fa.Dot.Apply(sim)
	expectDotTickDamage(t, sim, fa.Dot, 300) // (100 + 100) * 1.5
}

// A snapshot dot takes its spell's VersusBonus on the base damage before the spell power joins it, and
// only against the targets the bonus names.
func TestDotSnapshotTakesTheSpellsVersusBonus(t *testing.T) {
	for _, c := range []struct {
		name    string
		mobType proto.MobType
		tick    float64
		base    float64
	}{
		{"named", proto.MobType_MobTypeDemon, 600, 300},  // (100 * 3 + 100) * 1.5
		{"other", proto.MobType_MobTypeUndead, 300, 100}, // (100 + 100) * 1.5
	} {
		t.Run(c.name, func(t *testing.T) {
			sim := SetupFakeSim()
			fa := sim.Raid.Parties[0].Players[0].(*FakeAgent)
			fa.Spell.VersusBonus = &VersusBonus{VersusTargets: VersusTargets{MobTypes: []proto.MobType{c.mobType}}, Multiplier: 3}
			fa.GetCharacter().AddStatDynamic(sim, stats.SpellDamage, 100)

			fa.Dot.Apply(sim)
			expectDotTickDamage(t, sim, fa.Dot, c.tick)

			fa.Dot.SnapshotPhysical(fa.Dot.Unit, 100)
			if fa.Dot.SnapshotBaseDamage != c.base {
				t.Errorf("SnapshotPhysical takes a base of %v, want %v", fa.Dot.SnapshotBaseDamage, c.base)
			}
		})
	}
}

func TestDotSnapshotSpellMultiplier(t *testing.T) {
	sim := SetupFakeSim()
	fa := sim.Raid.Parties[0].Players[0].(*FakeAgent)
	spell := fa.GetCharacter().Spellbook[0]
	spell.DamageMultiplier *= 2

	fa.Dot.Apply(sim)
	expectDotTickDamage(t, sim, fa.Dot, 300) // (100) * 1.5 * 2
}
