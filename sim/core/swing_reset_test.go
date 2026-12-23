package core

import (
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
)

func init() {
	RegisterAgentFactory(
		proto.Player_RetributionPaladin{},
		proto.Spec_SpecRetributionPaladin,
		NewFakeSwingCaster,
		func(player *proto.Player, spec any) {
			playerSpec, ok := spec.(*proto.Player_RetributionPaladin)
			if !ok {
				panic("Invalid spec value for Retribution Paladin!")
			}
			player.Spec = playerSpec
		},
	)
}

const swingResetCastTime = time.Second * 2

type FakeSwingCaster struct {
	Character

	Resetting *Spell // A hardcast that restarts the melee swing.
	Keeping   *Spell // The same hardcast, flagged to leave the swing timer running.

	InstantResetting *Spell // An instant on the GCD that restarts the melee swing.
	OffGCDResetting  *Spell // The same off the GCD, which core casts through a path of its own.
}

const lapsingCastUntil = -4 * time.Second

func (fc *FakeSwingCaster) GetCharacter() *Character { return &fc.Character }

func (fc *FakeSwingCaster) ApplyTalents()                  {}
func (fc *FakeSwingCaster) Reset(_ *Simulation)            {}
func (fc *FakeSwingCaster) OnGCDReady(_ *Simulation)       {}
func (fc *FakeSwingCaster) OnEncounterStart(_ *Simulation) {}

func (fc *FakeSwingCaster) Initialize() {
	register := func(id int32, flags SpellFlag, cast Cast) *Spell {
		return fc.RegisterSpell(SpellConfig{
			ActionID:     ActionID{SpellID: id},
			SpellSchool:  SpellSchoolHoly,
			ProcMask:     ProcMaskEmpty,
			Flags:        flags | SpellFlagNoMetrics,
			Cast:         CastConfig{DefaultCast: cast},
			ApplyEffects: func(_ *Simulation, _ *Unit, _ *Spell) {},
		})
	}
	hardcast := Cast{CastTime: swingResetCastTime}
	fc.Resetting = register(1, 0, hardcast)
	fc.Keeping = register(2, SpellFlagKeepsSwingTimer, hardcast)
	// The prepull tests cast these by id: a hardcast castable only before lapsingCastUntil, an instant on the GCD and one that panics.
	register(3, 0, hardcast).ExtraCastCondition = func(sim *Simulation, _ *Unit) bool { return sim.CurrentTime < lapsingCastUntil }
	register(4, 0, Cast{GCD: GCDDefault})
	register(5, 0, Cast{}).ApplyEffects = func(*Simulation, *Unit, *Spell) { panic("the fake spell panics") }
	fc.InstantResetting = register(6, SpellFlagInstantResetsSwing, Cast{GCD: GCDDefault})
	fc.OffGCDResetting = register(7, SpellFlagInstantResetsSwing, Cast{})
}

func NewFakeSwingCaster(char *Character, _ *proto.Player, _ *proto.Raid) Agent {
	fc := &FakeSwingCaster{
		Character: *char,
	}

	fc.EnableAutoAttacks(fc, AutoAttackOptions{
		MainHand:       Weapon{SwingSpeed: fakeMHSwingSpeed, MaxRange: MaxMeleeRange},
		OffHand:        Weapon{SwingSpeed: fakeOHSwingSpeed, MaxRange: MaxMeleeRange},
		AutoSwingMelee: true,
	})

	return fc
}

func fakeSwingCasterRequest() *proto.RaidSimRequest {
	return &proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{
			RandomSeed: 100,
		},
		Raid: &proto.Raid{
			Parties: []*proto.Party{
				{
					Players: []*proto.Player{
						{
							Name:      "Paladin",
							Class:     proto.Class_ClassPaladin,
							Buffs:     &proto.IndividualBuffs{},
							Spec:      &proto.Player_RetributionPaladin{},
							Equipment: &proto.EquipmentSpec{},
							Rotation:  &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
						},
					},
					Buffs: &proto.PartyBuffs{},
				},
			},
		},
		Encounter: &proto.Encounter{
			Targets: []*proto.Target{
				{Name: "target", Level: 63, MobType: proto.MobType_MobTypeHumanoid},
			},
			Duration: 180,
		},
	}
}

// A dual-wielding caster one second into the fight: the MH swung at 0 and is next due at 2.6s, the
// OH swung at 0.9s and is next due at 2.7s.
func setupSwingResetSim(t *testing.T) (*Simulation, *FakeSwingCaster) {
	t.Helper()
	sim := NewSim(fakeSwingCasterRequest(), simsignals.CreateSignals())
	sim.Reset()
	sim.PrePull()

	fc := sim.Raid.Parties[0].Players[0].(*FakeSwingCaster)
	stepSwingSim(t, sim, time.Second)
	return sim, fc
}

func stepSwingSim(t *testing.T, sim *Simulation, until time.Duration) {
	t.Helper()
	sim.AddPendingAction(NewDelayedAction(DelayedActionOptions{DoAt: until, OnAction: func(*Simulation) {}}))
	for steps := 0; sim.CurrentTime < until; steps++ {
		if steps > 10000 {
			t.Fatalf("the sim did not reach %v", until)
		}
		sim.Step()
	}
}

// Completing a cast starts a full main-hand swing and half an off-hand one, at the attack speed the cast completes with.
// No swing lands while the cast is underway.
func TestCompletedCastResetsSwingTimer(t *testing.T) {
	t.Run("the main hand waits a full swing after the cast and the off hand half of one", func(t *testing.T) {
		sim, fc := setupSwingResetSim(t)
		aa := &fc.AutoAttacks
		mhPrevious, ohPrevious := aa.MainhandPreviousSwing(), aa.OffhandPreviousSwing()

		fc.Resetting.Cast(sim, fc.CurrentTarget)
		castEnd := sim.CurrentTime + swingResetCastTime
		stepSwingSim(t, sim, castEnd)

		if aa.MainhandPreviousSwing() != mhPrevious || aa.OffhandPreviousSwing() != ohPrevious {
			t.Fatalf("expected no swing during the cast, got MH at %v and OH at %v", aa.MainhandPreviousSwing(), aa.OffhandPreviousSwing())
		}
		if expected := castEnd + aa.MainhandSwingSpeed(); aa.MainhandSwingAt() != expected {
			t.Fatalf("MH swing: expected %v, got %v", expected, aa.MainhandSwingAt())
		}
		if expected := castEnd + aa.OffhandSwingSpeed()/2; aa.OffhandSwingAt() != expected {
			t.Fatalf("OH swing: expected %v, got %v", expected, aa.OffhandSwingAt())
		}
	})

	t.Run("haste gained during the cast sets the swing that follows it", func(t *testing.T) {
		sim, fc := setupSwingResetSim(t)
		aa := &fc.AutoAttacks

		fc.Resetting.Cast(sim, fc.CurrentTarget)
		castEnd := sim.CurrentTime + swingResetCastTime
		stepSwingSim(t, sim, sim.CurrentTime+swingResetCastTime/2)
		fc.MultiplyMeleeSpeed(sim, 1.3)
		stepSwingSim(t, sim, castEnd)

		if expected := castEnd + DurationFromSeconds(fakeMHSwingSpeed/1.3); aa.MainhandSwingAt() != expected {
			t.Fatalf("MH swing: expected one hasted swing after the cast (%v), got %v", expected, aa.MainhandSwingAt())
		}
	})

	t.Run("a pushed back cast holds the swing to its new end", func(t *testing.T) {
		sim, fc := setupSwingResetSim(t)
		aa := &fc.AutoAttacks
		mhPrevious := aa.MainhandPreviousSwing()

		fc.Resetting.Cast(sim, fc.CurrentTarget)
		stepSwingSim(t, sim, sim.CurrentTime+swingResetCastTime/2)
		pushback := fc.Hardcast.pushBack(sim.CurrentTime)
		fc.newHardcastAction(sim)
		castEnd := time.Second + swingResetCastTime + pushback
		stepSwingSim(t, sim, castEnd)

		if aa.MainhandPreviousSwing() != mhPrevious {
			t.Fatalf("expected no swing during the pushed back cast, got one at %v", aa.MainhandPreviousSwing())
		}
		if expected := castEnd + aa.MainhandSwingSpeed(); aa.MainhandSwingAt() != expected {
			t.Fatalf("MH swing: expected %v, got %v", expected, aa.MainhandSwingAt())
		}
	})

	t.Run("a cast that keeps the swing timer leaves the swings alone", func(t *testing.T) {
		sim, fc := setupSwingResetSim(t)
		aa := &fc.AutoAttacks

		fc.Keeping.Cast(sim, fc.CurrentTarget)
		stepSwingSim(t, sim, sim.CurrentTime+swingResetCastTime)

		mhSwingSpeed := DurationFromSeconds(fakeMHSwingSpeed)
		if aa.MainhandPreviousSwing() != mhSwingSpeed {
			t.Fatalf("MH swing: expected it to land during the cast at %v, got %v", mhSwingSpeed, aa.MainhandPreviousSwing())
		}
		if aa.MainhandSwingAt() != 2*mhSwingSpeed {
			t.Fatalf("MH swing: expected the next one at %v, got %v", 2*mhSwingSpeed, aa.MainhandSwingAt())
		}
	})

	t.Run("an interrupted cast lets the swings it held land at once", func(t *testing.T) {
		sim, fc := setupSwingResetSim(t)
		aa := &fc.AutoAttacks

		fc.Resetting.Cast(sim, fc.CurrentTarget)
		interruptAt := time.Millisecond * 2800
		stepSwingSim(t, sim, interruptAt)
		fc.Interrupt(sim)
		stepSwingSim(t, sim, interruptAt+time.Millisecond)

		if aa.MainhandPreviousSwing() != interruptAt || aa.OffhandPreviousSwing() != interruptAt {
			t.Fatalf("expected both swings at the interrupt (%v), got MH at %v and OH at %v", interruptAt, aa.MainhandPreviousSwing(), aa.OffhandPreviousSwing())
		}
	})

	t.Run("a cast that fails to complete lets the swings it held land at its end", func(t *testing.T) {
		sim, fc := setupSwingResetSim(t)
		aa := &fc.AutoAttacks

		fc.Resetting.Cast(sim, fc.CurrentTarget)
		castEnd := sim.CurrentTime + swingResetCastTime
		stepSwingSim(t, sim, castEnd-time.Millisecond)
		fc.PseudoStats.Incapacitated = true
		stepSwingSim(t, sim, castEnd)
		fc.PseudoStats.Incapacitated = false
		stepSwingSim(t, sim, castEnd+time.Millisecond)

		if aa.MainhandPreviousSwing() != castEnd || aa.OffhandPreviousSwing() != castEnd {
			t.Fatalf("expected both swings at the cast's end (%v), got MH at %v and OH at %v", castEnd, aa.MainhandPreviousSwing(), aa.OffhandPreviousSwing())
		}
	})

	t.Run("a weaver out of melee range wakes when the reset swing comes ready", func(t *testing.T) {
		sim, fc := setupSwingResetSim(t)
		aa := &fc.AutoAttacks
		aa.AutoSwingRanged = true
		aa.CancelMeleeSwing(sim)
		aa.scheduleMeleeWeaveWakeup(sim)

		fc.Resetting.Cast(sim, fc.CurrentTarget)
		stepSwingSim(t, sim, sim.CurrentTime+swingResetCastTime)

		if wakeup := aa.meleeWeaveWakeup; wakeup == nil || wakeup.consumed || wakeup.NextActionAt != aa.MainhandSwingAt() {
			t.Fatalf("expected a pending weave wakeup at the reset MH swing (%v), got %+v", aa.MainhandSwingAt(), wakeup)
		}
	})
}

// An instant cast restarts the swing timer only with the flag, on the GCD and off it. Before the pull it
// moves the main hand's opening swing and leaves the off hand's.
func TestInstantCastRestartsTheFlaggedSwing(t *testing.T) {
	for _, c := range []struct {
		name   string
		spell  func(fc *FakeSwingCaster) *Spell
		resets bool
	}{
		{"on the GCD", func(fc *FakeSwingCaster) *Spell { return fc.InstantResetting }, true},
		{"off the GCD", func(fc *FakeSwingCaster) *Spell { return fc.OffGCDResetting }, true},
		{"without the flag", func(fc *FakeSwingCaster) *Spell { return fc.GetSpell(ActionID{SpellID: 4}) }, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			sim, fc := setupSwingResetSim(t)
			aa := &fc.AutoAttacks
			mh, oh := aa.MainhandSwingAt(), aa.OffhandSwingAt()
			if c.resets {
				mh, oh = sim.CurrentTime+aa.MainhandSwingSpeed(), sim.CurrentTime+aa.OffhandSwingSpeed()/2
			}
			if !c.spell(fc).Cast(sim, fc.CurrentTarget) {
				t.Fatal("the instant could not be cast")
			}
			if aa.MainhandSwingAt() != mh || aa.OffhandSwingAt() != oh {
				t.Errorf("swings due at MH %v and OH %v, want %v and %v", aa.MainhandSwingAt(), aa.OffhandSwingAt(), mh, oh)
			}
		})
	}

	for _, before := range []time.Duration{time.Second, time.Minute} {
		t.Run("before the pull by "+before.String(), func(t *testing.T) {
			sim := NewSim(fakeSwingCasterRequest(), simsignals.CreateSignals())
			sim.Reset()
			fc := sim.Raid.Parties[0].Players[0].(*FakeSwingCaster)
			aa := &fc.AutoAttacks
			sim.CurrentTime = -before
			oh := aa.OffhandSwingAt()
			fc.OffGCDResetting.Cast(sim, fc.CurrentTarget)
			if mh := max(0, aa.MainhandSwingSpeed()-before); aa.MainhandSwingAt() != mh || aa.OffhandSwingAt() != oh {
				t.Errorf("opening swings due at MH %v and OH %v, want %v and %v", aa.MainhandSwingAt(), aa.OffhandSwingAt(), mh, oh)
			}
		})
	}
}

// A swing with a queued attack to choose lets the rotation act first. An instant that restarts the swing
// there delays it, so a rotation that casts one whenever the main hand is due never lands a main-hand swing.
func TestInstantCastAsTheSwingComesDueDelaysIt(t *testing.T) {
	mainHandDue := &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
		Op: proto.APLValueCompare_OpLe,
		Lhs: &proto.APLValue{Value: &proto.APLValue_AutoTimeToNext{AutoTimeToNext: &proto.APLValueAutoTimeToNext{
			AutoType: proto.APLValueAutoAttackType_MainHandAuto,
		}}},
		Rhs: constValue("0s"),
	}}}
	restart := aplCast(7)
	restart.Condition = mainHandDue
	request := fakeSwingCasterRequest()
	request.Raid.Parties[0].Players[0].Rotation.PriorityList = aplItems(restart)

	sim := NewSim(request, simsignals.CreateSignals())
	sim.Reset()
	fc := sim.Raid.Parties[0].Players[0].(*FakeSwingCaster)
	landed := 0
	fc.AutoAttacks.SetReplaceMHSwing(func(_ *Simulation, swing *Spell) *Spell {
		landed++
		return swing
	})
	sim.PrePull()
	stepSwingSim(t, sim, 10*time.Second)

	if landed != 0 {
		t.Errorf("the main hand landed %d swings, want none", landed)
	}
	if fc.AutoAttacks.OffhandPreviousSwing() <= 0 {
		t.Error("the off hand landed no swing")
	}
}

// An event at a cast's last instant that wakes the rotation, such as a rage tick, runs before the
// cast's own completion. The rotation finds the cast complete.
func TestRotationWokenAtCastEndFindsTheCastComplete(t *testing.T) {
	sim, fc := setupSwingResetSim(t)
	aa := &fc.AutoAttacks

	fc.Resetting.Cast(sim, fc.CurrentTarget)
	castEnd := sim.CurrentTime + swingResetCastTime
	var casting bool
	var mhSwingAt time.Duration
	sim.AddPendingAction(&PendingAction{
		NextActionAt: castEnd,
		Priority:     ActionPriorityDOT,
		OnAction: func(sim *Simulation) {
			fc.ReactToEvent(sim, false, false)
			casting = fc.Hardcast.Expires != startingCDTime
			mhSwingAt = aa.MainhandSwingAt()
		},
	})
	stepSwingSim(t, sim, castEnd+time.Millisecond)

	if casting {
		t.Fatalf("expected the cast complete when the rotation woke at its end (%v)", castEnd)
	}
	if expected := castEnd + aa.MainhandSwingSpeed(); mhSwingAt != expected {
		t.Fatalf("MH swing: expected the completed cast to have reset it to %v, got %v", expected, mhSwingAt)
	}
}

// A haste loss mid-swing pushes the swing back, but the swing still lands when the new attack
// speed has it ready, so it carries no delay.
func TestHasteLossMidSwingIsNoSwingDelay(t *testing.T) {
	sim, fc := setupSwingResetSim(t)
	aa := &fc.AutoAttacks

	fc.MultiplyMeleeSpeed(sim, 1/1.3)
	mhSwingAt, ohSwingAt := aa.MainhandSwingAt(), aa.OffhandSwingAt()
	stepSwingSim(t, sim, max(mhSwingAt, ohSwingAt))

	if aa.MainhandPreviousSwing() != mhSwingAt || aa.OffhandPreviousSwing() != ohSwingAt {
		t.Fatalf("expected the MH swing at %v and the OH at %v, got %v and %v", mhSwingAt, ohSwingAt, aa.MainhandPreviousSwing(), aa.OffhandPreviousSwing())
	}
	if aa.mh.pendingSwingDelay != 0 || aa.oh.pendingSwingDelay != 0 {
		t.Fatalf("expected no swing delay after a haste loss, got MH %v and OH %v", aa.mh.pendingSwingDelay, aa.oh.pendingSwingDelay)
	}
}

// A haste gain mid-swing brings the swing in, and a delay on top of it still counts in full.
func TestDelayAfterHasteGainIsTheWholeDelay(t *testing.T) {
	sim, fc := setupSwingResetSim(t)
	aa := &fc.AutoAttacks
	const delay = 200 * time.Millisecond

	fc.MultiplyMeleeSpeed(sim, 1.3)
	aa.DelayMeleeBy(sim, delay)
	stepSwingSim(t, sim, max(aa.MainhandSwingAt(), aa.OffhandSwingAt()))

	if aa.mh.pendingSwingDelay != delay || aa.oh.pendingSwingDelay != delay {
		t.Fatalf("expected a %v swing delay on each hand, got MH %v and OH %v", delay, aa.mh.pendingSwingDelay, aa.oh.pendingSwingDelay)
	}
}
