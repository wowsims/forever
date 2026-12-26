package core

import (
	"math"
	"testing"
	"time"
)

// An event during a walk reads where the unit is at that moment, with the rotation parked so nothing
// else asks for the position.
func TestWalkPositionIsCurrentAtEveryEvent(t *testing.T) {
	sim, fc := setupSwingResetSim(t) // at 0 yd, one second in
	fc.MoveTo(12, sim)
	fc.WaitUntil(sim, NeverExpires)

	seen := -1.0
	sim.AddPendingAction(NewDelayedAction(DelayedActionOptions{
		DoAt:     time.Millisecond * 1500,
		OnAction: func(*Simulation) { seen = fc.DistanceFromTarget },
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
	fc.MoveToOver(12, time.Second, sim)
	fc.WaitUntil(sim, NeverExpires)

	seen := map[time.Duration]float64{}
	look := func(at time.Duration, then func(*Simulation)) {
		sim.AddPendingAction(NewDelayedAction(DelayedActionOptions{
			DoAt: start + at,
			OnAction: func(sim *Simulation) {
				seen[at] = fc.DistanceFromTarget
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
	if fc.DistanceFromTarget != 12 || fc.Moving {
		t.Fatalf("expected the walk done at 12 yd after 1s, got %.2f yd and moving %v", fc.DistanceFromTarget, fc.Moving)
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

		fc.MoveTo(12, sim) // crosses 5 yd at 1.714s, arrives at 2.714s
		fc.WaitUntil(sim, NeverExpires)
		stepSwingSim(t, sim, sim.CurrentTime+toLine(12))

		if aa.MainhandPreviousSwing() != mhPrevious || aa.OffhandPreviousSwing() != ohPrevious {
			t.Fatalf("expected no swing from out of range, got MH at %v and OH at %v", aa.MainhandPreviousSwing(), aa.OffhandPreviousSwing())
		}
	})

	t.Run("a swing that is due lands where the walk in crosses the line", func(t *testing.T) {
		sim, fc := setupSwingResetSim(t)
		aa := &fc.AutoAttacks
		fc.MoveTo(12, sim)
		stepSwingSim(t, sim, time.Second*3) // out of range since 1.714s, the MH swing is due

		start := sim.CurrentTime
		fc.MoveTo(0, sim) // crosses 5 yd after 1s, arrives after 1.714s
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
		fc.MoveTo(12, sim)
		stepSwingSim(t, sim, time.Second*3)

		start, half := sim.CurrentTime, time.Millisecond*500
		fc.MoveTo(0, sim)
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
	fc.MoveTo(14, sim)
	sim.AddPendingAction(NewDelayedAction(DelayedActionOptions{
		DoAt:     start + time.Second,
		OnAction: func(sim *Simulation) { fc.MoveTo(0, sim) },
	}))
	stepSwingSim(t, sim, start+2*time.Second)

	if d := fc.DistanceFromTarget; !fc.Moving || math.Abs(d-7) > 1e-6 {
		t.Fatalf("one second into the walk back at %.2f yd and moving %v, want 7 yd and still walking", d, fc.Moving)
	}
}
