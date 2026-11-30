package core

import (
	"cmp"
	"testing"
	"time"
)

// Each hit pushes a cast back a step less than the last, never past the cast time done, and takes its step.
func TestPushBackStepsDownAndNeverLeavesMoreThanTheCastTime(t *testing.T) {
	hc := Hardcast{Expires: 3 * time.Second, CastTime: 3 * time.Second}

	steps := []struct {
		at, moved, expires time.Duration
	}{
		{at: 300 * time.Millisecond, moved: 300 * time.Millisecond, expires: 3300 * time.Millisecond},
		{at: 2000 * time.Millisecond, moved: SpellPushbackFirst - SpellPushbackStep, expires: 4100 * time.Millisecond},
		{at: 2100 * time.Millisecond, moved: SpellPushbackFirst - 2*SpellPushbackStep, expires: 4700 * time.Millisecond},
		{at: 2100 * time.Millisecond, moved: 400 * time.Millisecond, expires: 5100 * time.Millisecond},
		{at: 2100 * time.Millisecond, moved: 0, expires: 5100 * time.Millisecond},
		{at: 3500 * time.Millisecond, moved: SpellPushbackStep, expires: 5300 * time.Millisecond},
		{at: 4000 * time.Millisecond, moved: SpellPushbackStep, expires: 5500 * time.Millisecond},
	}
	for _, step := range steps {
		if moved := hc.pushBack(step.at); moved != step.moved || hc.Expires != step.expires {
			t.Fatalf("hit at %v: moved %v to %v, want %v to %v", step.at, moved, hc.Expires, step.moved, step.expires)
		}
	}
}

// An enemy spell that hits whoever it is cast at for 100 Fire damage.
func registerEnemyHit(sim *Simulation) *Spell {
	hit := sim.Encounter.AllTargetUnits[0].RegisterSpell(SpellConfig{
		ActionID:         ActionID{SpellID: 910501},
		SpellSchool:      SpellSchoolFire,
		DefenseType:      DefenseTypeMagic,
		ProcMask:         ProcMaskSpellDamage,
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			spell.CalcAndDealDamage(sim, target, 100, spell.OutcomeAlwaysHit)
		},
	})
	hit.finalize()
	return hit
}

// A caster who tanks nothing, one second into the fight, with a hardcast that can be pushed back and an
// enemy spell that hits the caster. The count is how often the hardcast has landed.
func setupPushbackSim(t *testing.T) (*Simulation, *FakeSwingCaster, *Spell, *Spell, *int) {
	t.Helper()
	sim, fc := setupSwingResetSim(t)
	landed := 0
	cast := fc.RegisterSpell(SpellConfig{
		ActionID:       ActionID{SpellID: 910500},
		SpellSchool:    SpellSchoolHoly,
		ProcMask:       ProcMaskEmpty,
		Flags:          SpellFlagPushback | SpellFlagNoMetrics,
		ClassSpellMask: 1,
		Cast:           CastConfig{DefaultCast: Cast{CastTime: swingResetCastTime}},
		ApplyEffects:   func(*Simulation, *Unit, *Spell) { landed++ },
	})
	cast.finalize()
	return sim, fc, cast, registerEnemyHit(sim), &landed
}

// A first hit pushes a caster's hardcast back a full step, unless a mod protects the spell in full.
func TestHitsPushBackACastersHardcast(t *testing.T) {
	for _, tc := range []struct {
		name       string
		protection float64
		pushedBack time.Duration
	}{
		{name: "without protection the cast end moves", protection: 0, pushedBack: SpellPushbackFirst},
		{name: "full protection keeps the cast end", protection: 1, pushedBack: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sim, fc, cast, hit, _ := setupPushbackSim(t)
			if tc.protection > 0 {
				fc.AddStaticMod(SpellModConfig{Kind: SpellMod_PushbackProtection_Pct, ClassMask: 1, FloatValue: tc.protection})
			}
			if cast.PushbackProtection != tc.protection {
				t.Fatalf("test setup: protection %v, want %v", cast.PushbackProtection, tc.protection)
			}

			cast.Cast(sim, fc.CurrentTarget)
			castEnd := fc.Hardcast.Expires
			stepSwingSim(t, sim, sim.CurrentTime+swingResetCastTime*3/4)
			hit.Cast(sim, &fc.Unit)
			stepSwingSim(t, sim, sim.CurrentTime+2*SpellBatchWindow)

			if got, want := fc.Hardcast.Expires, castEnd+tc.pushedBack; got != want {
				t.Errorf("cast end %v, want %v", got, want)
			}
		})
	}
}

// A hit inside the last spell batch window of a hardcast is handled once the cast is done, so the cast
// lands once.
func TestAHitAtTheCastEndLeavesTheCastToLandOnce(t *testing.T) {
	sim, fc, cast, hit, landed := setupPushbackSim(t)
	cast.Cast(sim, fc.CurrentTarget)
	castEnd := fc.Hardcast.Expires
	stepSwingSim(t, sim, castEnd-SpellBatchWindow/2)
	hit.Cast(sim, &fc.Unit)
	stepSwingSim(t, sim, castEnd+time.Second)

	if *landed != 1 {
		t.Errorf("the cast landed %d times, want once", *landed)
	}
}

// A hit in the last spell batch window of a hardcast is handled after the next hardcast has begun, and
// leaves that cast's end where it is.
func TestAHitAtTheCastEndLeavesTheNextCastAlone(t *testing.T) {
	sim, fc, cast, hit, _ := setupPushbackSim(t)
	cast.Cast(sim, fc.CurrentTarget)
	castEnd := fc.Hardcast.Expires
	stepSwingSim(t, sim, castEnd-SpellBatchWindow/2)
	hit.Cast(sim, &fc.Unit)
	stepSwingSim(t, sim, castEnd+SpellBatchWindow/4)
	if !cast.Cast(sim, fc.CurrentTarget) {
		t.Fatalf("test setup: the next cast did not begin at %v", sim.CurrentTime)
	}
	nextEnd := fc.Hardcast.Expires
	stepSwingSim(t, sim, castEnd+2*SpellBatchWindow)

	if got := fc.Hardcast.Expires; got != nextEnd {
		t.Errorf("next cast end %v, want %v", got, nextEnd)
	}
}

// A channel of 1 s ticks (ten unless ticks says), cast at 0 by a caster whose rotation does nothing else,
// and an enemy spell that hits the caster.
func setupChannelPushbackTest(flags SpellFlag, ticks int32, gcd time.Duration) (*channelTest, *Spell) {
	ct := newChannelTest(func(_ *channelTest, char *Character) *Spell {
		config := manaChannelConfig(cmp.Or(ticks, 10), false)
		config.Flags |= flags
		config.Cast.DefaultCast.GCD = gcd
		config.ClassSpellMask = 1
		return char.RegisterSpell(config)
	})
	ct.start()
	return ct, registerEnemyHit(ct.sim)
}

// Each hit that pushes a channel back cuts a quarter of its full duration off its end, and the ticks past
// the new end with it; a hit past the last quarter ends it at once.
func TestHitsCutAChannelShort(t *testing.T) {
	for _, tc := range []struct {
		name       string
		flags      SpellFlag
		protection float64
		hits       []time.Duration
		end        time.Duration
		ticks      int32
		channel    int32
		gcd        time.Duration
	}{
		{name: "one hit cuts a quarter", flags: SpellFlagChannelPushback, hits: seconds(3.36), end: seconds(7.5)[0], ticks: 7},
		{name: "two hits cut half", flags: SpellFlagChannelPushback, hits: seconds(1.5, 3), end: 5 * time.Second, ticks: 5},
		{name: "a hit in the last quarter ends it", flags: SpellFlagChannelPushback, hits: seconds(8.2), end: seconds(8.2)[0] + SpellBatchWindow, ticks: 8},
		{name: "full protection keeps the channel", flags: SpellFlagChannelPushback, protection: 1, hits: seconds(3.36), end: 10 * time.Second, ticks: 10},
		{name: "a channel the game files leave uncut", hits: seconds(3.36), end: 10 * time.Second, ticks: 10},
		{name: "a cut before the next tick ends it", flags: SpellFlagChannelPushback, hits: seconds(7.2), end: seconds(7.2)[0] + SpellBatchWindow, ticks: 7},
		{name: "a cut end before the GCD ends the channel there", flags: SpellFlagChannelPushback, hits: seconds(0.2, 0.4), end: seconds(1.5)[0], ticks: 1, channel: 3, gcd: 1500 * time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ct, hit := setupChannelPushbackTest(tc.flags, tc.channel, tc.gcd)
			if tc.protection > 0 {
				ct.fw.AddStaticMod(SpellModConfig{Kind: SpellMod_PushbackProtection_Pct, ClassMask: 1, FloatValue: tc.protection})
			}
			if ct.spell.PushbackProtection != tc.protection {
				t.Fatalf("test setup: protection %v, want %v", ct.spell.PushbackProtection, tc.protection)
			}
			start := ct.sim.CurrentTime
			if !ct.spell.Cast(ct.sim, ct.fw.CurrentTarget) {
				t.Fatalf("test setup: the channel was not cast")
			}
			dot := ct.fw.ChanneledDot

			for _, at := range tc.hits {
				ct.runUntil(start + at)
				hit.Cast(ct.sim, &ct.fw.Unit)
			}
			ct.runUntil(ct.sim.CurrentTime + 2*SpellBatchWindow)
			if got := dot.ExpiresAt() - start; dot.IsActive() && got != tc.end {
				t.Errorf("channel end %v, want %v", got, tc.end)
			}

			ct.runUntil(start + tc.end)
			ct.runUntil(start + 11*time.Second)
			if len(ct.channelEnd) != 1 || ct.channelEnd[0]-start > tc.end {
				t.Errorf("the channel ended at %v after %v, want once, by %v", ct.channelEnd, start, tc.end)
			}
			if got := dot.TickCount(); got != tc.ticks {
				t.Errorf("the channel ticked %d times, want %d", got, tc.ticks)
			}
		})
	}
}
