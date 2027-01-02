package core

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

// An event during a walk reads where the unit is at that moment, with the rotation parked so nothing
// else asks for the position.
func TestWalkPositionIsCurrentAtEveryEvent(t *testing.T) {
	sim, fc := setupSwingResetSim(t) // at 0 yd, one second in
	fc.MoveTo(fc.CurrentTarget, 12, sim)
	fc.WaitUntil(sim, NeverExpires)

	seen := -1.0
	sim.AddPendingAction(NewDelayedAction(DelayedActionOptions{
		DoAt:     time.Millisecond * 1500,
		OnAction: func(*Simulation) { seen = fc.DistanceTo(fc.CurrentTarget) },
	}))
	stepSwingSim(t, sim, time.Millisecond*1500)

	if expected := 3.5; math.Abs(seen-expected) > 1e-9 {
		t.Fatalf("expected the event to read %.2f yd, got %.4f", expected, seen)
	}
}

// A timed walk covers its distance in its own time, not at the run speed, and a speed change on the
// way leaves its arrival alone.
func TestTimedWalk(t *testing.T) {
	sim, fc := setupSwingResetSim(t) // at 0 yd, one second in
	start := sim.CurrentTime
	fc.MoveToOver(fc.CurrentTarget, 12, time.Second, sim)
	fc.WaitUntil(sim, NeverExpires)

	seen := map[time.Duration]float64{}
	look := func(at time.Duration, then func(*Simulation)) {
		sim.AddPendingAction(NewDelayedAction(DelayedActionOptions{
			DoAt: start + at,
			OnAction: func(sim *Simulation) {
				seen[at] = fc.DistanceTo(fc.CurrentTarget)
				then(sim)
			},
		}))
	}
	look(time.Millisecond*500, func(sim *Simulation) { fc.MultiplyMovementSpeed(sim, 3) })
	look(time.Millisecond*900, func(*Simulation) {})
	stepSwingSim(t, sim, start+time.Second+time.Millisecond)

	for at, expected := range map[time.Duration]float64{time.Millisecond * 500: 6, time.Millisecond * 900: 10.8} {
		if math.Abs(seen[at]-expected) > 1e-9 {
			t.Fatalf("expected %.1f yd after %v, got %.4f", expected, at, seen[at])
		}
	}
	if fc.DistanceTo(fc.CurrentTarget) != 12 || fc.Moving {
		t.Fatalf("expected the walk done at 12 yd after 1s, got %.2f yd and moving %v", fc.DistanceTo(fc.CurrentTarget), fc.Moving)
	}
}

// A walk across melee range stops or starts the melee swings on the line. The rotation is parked, as
// under a GCD, so nothing else asks for the position on the way.
func TestWalkAcrossMeleeRange(t *testing.T) {
	speed := 7.0 // a player's run speed, yards per second
	toLine := func(yards float64) time.Duration { return DurationFromSeconds(yards / speed) }

	t.Run("no swing lands after the walk out crosses the line", func(t *testing.T) {
		sim, fc := setupSwingResetSim(t) // at 0 yd, MH due at 2.6s, OH at 2.7s
		aa := &fc.AutoAttacks
		mhPrevious, ohPrevious := aa.MainhandPreviousSwing(), aa.OffhandPreviousSwing()

		fc.MoveTo(fc.CurrentTarget, 12, sim) // crosses 5 yd at 1.714s, arrives at 2.714s
		fc.WaitUntil(sim, NeverExpires)
		stepSwingSim(t, sim, sim.CurrentTime+toLine(12))

		if aa.MainhandPreviousSwing() != mhPrevious || aa.OffhandPreviousSwing() != ohPrevious {
			t.Fatalf("expected no swing from out of range, got MH at %v and OH at %v", aa.MainhandPreviousSwing(), aa.OffhandPreviousSwing())
		}
	})

	t.Run("a swing that is due lands where the walk in crosses the line", func(t *testing.T) {
		sim, fc := setupSwingResetSim(t)
		aa := &fc.AutoAttacks
		fc.MoveTo(fc.CurrentTarget, 12, sim)
		stepSwingSim(t, sim, time.Second*3) // out of range since 1.714s, the MH swing is due

		start := sim.CurrentTime
		fc.MoveTo(fc.CurrentTarget, 0, sim) // crosses 5 yd after 1s, arrives after 1.714s
		fc.WaitUntil(sim, NeverExpires)
		stepSwingSim(t, sim, start+toLine(12))

		onLine := start + toLine(7)
		if swing := aa.MainhandPreviousSwing(); swing < onLine || swing > onLine+time.Millisecond {
			t.Fatalf("expected the MH swing on the line at %v, got %v", onLine, swing)
		}
	})

	t.Run("a speed change on the way in moves the swing to the new crossing", func(t *testing.T) {
		sim, fc := setupSwingResetSim(t)
		aa := &fc.AutoAttacks
		fc.MoveTo(fc.CurrentTarget, 12, sim)
		stepSwingSim(t, sim, time.Second*3)

		start, half := sim.CurrentTime, time.Millisecond*500
		fc.MoveTo(fc.CurrentTarget, 0, sim)
		fc.WaitUntil(sim, NeverExpires)
		stepSwingSim(t, sim, start+half) // at 8.5 yd
		fc.MultiplyMovementSpeed(sim, 0.5)
		stepSwingSim(t, sim, start+half+2*toLine(8.5))

		onLine := start + half + 2*toLine(3.5)
		if swing := aa.MainhandPreviousSwing(); swing < onLine || swing > onLine+time.Millisecond {
			t.Fatalf("expected the MH swing on the line at %v, got %v", onLine, swing)
		}
	})
}

// A speed aura that ends at the instant a walk does leaves the next walk alone.
func TestSpeedChangeAtTheEndOfAWalk(t *testing.T) {
	sim, fc := setupSwingResetSim(t) // at 0 yd, one second in
	sim.Environment.State = Constructed
	speed := fc.RegisterAura(Aura{
		Label:    "Speed",
		Duration: time.Second,
		OnGain:   func(_ *Aura, sim *Simulation) { fc.MultiplyMovementSpeed(sim, 2) },
		OnExpire: func(_ *Aura, sim *Simulation) { fc.MultiplyMovementSpeed(sim, 0.5) },
	})
	sim.Environment.State = Finalized

	start := sim.CurrentTime
	fc.WaitUntil(sim, NeverExpires)
	speed.Activate(sim)
	fc.MoveTo(fc.CurrentTarget, 14, sim)
	sim.AddPendingAction(NewDelayedAction(DelayedActionOptions{
		DoAt:     start + time.Second,
		OnAction: func(sim *Simulation) { fc.MoveTo(fc.CurrentTarget, 0, sim) },
	}))
	stepSwingSim(t, sim, start+2*time.Second)

	if d := fc.DistanceTo(fc.CurrentTarget); !fc.Moving || math.Abs(d-7) > 1e-6 {
		t.Fatalf("one second into the walk back at %.2f yd and moving %v, want 7 yd and still walking", d, fc.Moving)
	}
}

// A Move that starts off the X axis reads its range at the end to the last bit, so it is not ready to walk again.
func TestMoveEndsAtItsRangeOffTheLine(t *testing.T) {
	sim, fc := setupSwingResetSim(t)
	sim.Encounter.spread = true // Nobody leaves the axis in any other fight.
	rot := fc.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL})
	fc.WaitUntil(sim, NeverExpires)

	for _, tc := range []struct {
		from  Spot
		to    string
		reads float64
	}{
		{Spot{X: 13.19, Y: 30}, "13.19", 13.19},
		{Spot{X: 13.19, Y: 30}, "4.99", 4.99},
		{Spot{X: 28, Y: -10}, "4.5", 4.5},
		{Spot{X: -3, Y: 1}, "13.19", 13.19},
		{Spot{X: 5, Y: 30}, "7.123456789", 7.123457},
		{Spot{X: 5, Y: 30}, "0", 0},
	} {
		fc.at = tc.from
		move := rot.newActionMove(&proto.APLActionMove{RangeFromTarget: constValue(tc.to)})
		if !move.IsReady(sim) {
			t.Fatalf("a move from %v to %s yd is not ready", tc.from, tc.to)
		}
		move.Execute(sim)
		stepSwingSim(t, sim, sim.CurrentTime+DurationFromSeconds(40/fc.GetMovementSpeed()))

		if got := fc.DistanceTo(fc.CurrentTarget); got != tc.reads || fc.Moving {
			t.Errorf("a move from %v to %s yd ends at %v yd, moving %t, want %v", tc.from, tc.to, got, fc.Moving, tc.reads)
		}
		if move.IsReady(sim) {
			t.Errorf("a move from %v to %s yd is ready again at its end, at %v yd", tc.from, tc.to, fc.DistanceTo(fc.CurrentTarget))
		}
	}
}
