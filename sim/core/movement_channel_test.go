package core

import (
	"slices"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

const (
	walkedSpellID = 910401
	fillerSpellID = 910402
)

// One run of a rotation that casts a 3 s spell whenever it can and an instant once when it cannot, as the
// plan or the rotation walks the player.
type walkRun struct {
	sim               *Simulation
	fw                *FakeFearWarrior
	castAt, tickAt    []time.Duration
	fillerAt          []time.Duration
	walkFrom, walkEnd time.Duration
}

func runWalk(moves []*proto.PlanMove, extraRow *proto.APLListItem, below bool, castTime time.Duration, flags SpellFlag, until time.Duration) *walkRun {
	run := &walkRun{}
	request := planMoveRequest(moves...)
	request.Raid.Parties[0].Players[0].DistanceFromTarget = 5

	var spells []*Spell
	run.sim, run.fw = setupPlanSim(request, func(char *Character) {
		config := fakeWarlockDot(walkedSpellID, "Walked Spell", ClassFlags{}, SpellFlagAPL|flags)
		config.Cast = CastConfig{DefaultCast: Cast{GCD: GCDDefault, CastTime: castTime}}
		config.Dot.NumberOfTicks = 3
		config.Dot.OnTick = func(sim *Simulation, _ *Unit, _ *Dot) { run.tickAt = append(run.tickAt, sim.CurrentTime) }
		if castTime > 0 {
			config.Dot = DotConfig{}
		}
		config.ApplyEffects = func(sim *Simulation, target *Unit, spell *Spell) {
			run.castAt = append(run.castAt, sim.CurrentTime-castTime)
			if castTime == 0 {
				spell.Dot(target).Apply(sim)
			}
		}
		filler := recordedSpellConfig(fillerSpellID, &run.fillerAt)
		filler.Cast = CastConfig{DefaultCast: Cast{GCD: GCDDefault}, CD: Cooldown{Timer: char.NewTimer(), Duration: time.Minute}}
		spells = append(spells, char.RegisterSpell(config), char.RegisterSpell(filler))
		char.RegisterMovementCallback(func(sim *Simulation, _ float64, kind MovementUpdateType) {
			switch kind {
			case MovementStart:
				run.walkFrom = sim.CurrentTime
			case MovementEnd:
				run.walkEnd = sim.CurrentTime
			}
		})
	})
	for _, spell := range spells {
		spell.finalize()
	}

	walked := &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: ActionID{SpellID: walkedSpellID}.ToProto()}}}
	if castTime == 0 {
		walked = &proto.APLAction{Action: &proto.APLAction_ChannelSpell{ChannelSpell: &proto.APLActionChannelSpell{
			SpellId: ActionID{SpellID: walkedSpellID}.ToProto(), InterruptIf: constValue("false"),
		}}}
	}
	rows := []*proto.APLListItem{
		{Action: walked},
		{Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: ActionID{SpellID: fillerSpellID}.ToProto()}}}},
	}
	if below {
		rows = append(rows, extraRow)
	} else if extraRow != nil {
		rows = append([]*proto.APLListItem{extraRow}, rows...)
	}
	run.fw.Rotation = run.fw.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: rows})
	run.sim.Cleanup()
	run.castAt, run.tickAt, run.fillerAt = nil, nil, nil
	run.sim.Reset()
	run.sim.PrePull()
	runLifecycleUntil(run.sim, until)
	return run
}

// While the player walks, a channel waits as a hardcast does: the rotation goes on to its other lines and starts it
// within a reaction time of the walk's end. A walk that begins during a channel ends it with no further tick.
func TestWalkingHoldsChannels(t *testing.T) {
	planMove := func(at float64) []*proto.PlanMove {
		return []*proto.PlanMove{{At: &proto.PlanTime{At: at}, Seconds: 4}}
	}
	moveAway := &proto.APLListItem{Action: &proto.APLAction{
		Action: &proto.APLAction_Move{Move: &proto.APLActionMove{RangeFromTarget: constValue("30")}},
	}}

	for _, tc := range []struct {
		name        string
		moves       []*proto.PlanMove
		firstRow    *proto.APLListItem
		castTime    time.Duration
		castsBefore []time.Duration
		ticksBefore []time.Duration
		fillerAt    time.Duration
	}{
		{"a plan's move inside the channel's GCD", planMove(0.04), nil, 0, seconds(0, 3), seconds(1, 2, 3), 4500 * time.Millisecond},
		{"a plan's move after the channel's GCD", planMove(0.055), nil, 0, seconds(0, 3), seconds(1, 2, 3, 4, 5), 5500 * time.Millisecond},
		{"a plan's move during a hardcast", planMove(0.04), nil, 3 * time.Second, seconds(0, 3), nil, 6 * time.Second},
		{"the rotation's Move to another range before a channel", nil, moveAway, 0, nil, nil, 0},
		{"the rotation's Move to another range before a hardcast", nil, moveAway, 3 * time.Second, nil, nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := runWalk(tc.moves, tc.firstRow, false, tc.castTime, Ternary(tc.castTime == 0, SpellFlagChanneled, SpellFlagNone), 14*time.Second)
			if run.walkEnd <= run.walkFrom {
				t.Fatalf("test setup: walk from %v to %v", run.walkFrom, run.walkEnd)
			}
			before := len(tc.castsBefore)
			if len(run.castAt) <= before || !slices.Equal(run.castAt[:before], tc.castsBefore) {
				t.Fatalf("cast at %v, want %v before the walk and one after it", run.castAt, tc.castsBefore)
			}
			if again := run.castAt[before]; again < run.walkEnd || again > run.walkEnd+run.fw.ReactionTime {
				t.Errorf("cast again at %v, want within %v of the walk's end at %v", again, run.fw.ReactionTime, run.walkEnd)
			}
			if ticks := slices.DeleteFunc(slices.Clone(run.tickAt), func(at time.Duration) bool { return at > run.walkEnd }); !slices.Equal(ticks, tc.ticksBefore) {
				t.Errorf("ticks up to the walk's end at %v, want %v", ticks, tc.ticksBefore)
			}
			if !slices.Equal(run.fillerAt, []time.Duration{tc.fillerAt}) {
				t.Errorf("the instant cast at %v during the walk, want %v", run.fillerAt, tc.fillerAt)
			}
		})
	}

	t.Run("a channel that allows movement starts and goes on during the walk", func(t *testing.T) {
		run := runWalk(planMove(0.04), nil, false, 0, SpellFlagChanneled|SpellFlagCanCastWhileMoving, 10*time.Second)
		if want := seconds(0, 3, 6, 9); !slices.Equal(run.castAt, want) {
			t.Errorf("cast at %v, want %v", run.castAt, want)
		}
	})

	t.Run("the rotation's Move below a channel leaves the channel running", func(t *testing.T) {
		run := runWalk(nil, moveAway, true, 0, SpellFlagChanneled, 6500*time.Millisecond)
		if want := seconds(1, 2, 3, 4, 5, 6); !slices.Equal(run.tickAt, want) {
			t.Errorf("ticks at %v, want %v", run.tickAt, want)
		}
	})
}

// A walking player holds only its own channels.
func TestWalkingLeavesAnotherUnitsChannelAlone(t *testing.T) {
	var channel *Spell
	sim, fw := setupPlanSim(planMoveRequest(&proto.PlanMove{At: &proto.PlanTime{At: 0.1}, Seconds: 5}), func(char *Character) {
		config := fakeWarlockDot(walkedSpellID, "Boss Channel", ClassFlags{}, SpellFlagChanneled)
		config.Cast = CastConfig{DefaultCast: Cast{NonEmpty: true}}
		config.Dot.OnTick = func(_ *Simulation, _ *Unit, _ *Dot) {}
		channel = char.Env.Encounter.AllTargets[0].RegisterSpell(config)
	})
	channel.finalize()
	boss := channel.Unit
	boss.Rotation = &APLRotation{unit: boss}

	for _, castAt := range []time.Duration{planAt(0.1) - time.Second, planAt(0.1) + 4500*time.Millisecond} {
		runLifecycleUntil(sim, castAt)
		if !channel.Cast(sim, &fw.Unit) {
			t.Fatalf("the boss could not channel at %v", castAt)
		}
		runLifecycleUntil(sim, castAt+3*time.Second)
		if !boss.IsChanneling() {
			t.Errorf("3 s into the boss's 5 s channel from %v: expected it running", castAt)
		}
		runLifecycleUntil(sim, castAt+5200*time.Millisecond)
	}
}
