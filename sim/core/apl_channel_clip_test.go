package core

import (
	"slices"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

// Not(Aura Is Active) of the aura on the current target.
func notAuraActive(id *proto.ActionID) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_Not{Not: &proto.APLValueNot{Val: &proto.APLValue{Value: &proto.APLValue_AuraIsActive{AuraIsActive: &proto.APLValueAuraIsActive{
		SourceUnit: &proto.UnitReference{Type: proto.UnitReference_CurrentTarget},
		AuraId:     id,
	}}}}}}
}

// A channel whose interrupt condition turns true keeps running when the rotation's next action would
// start the same channel again, unless its channel action allows the recast.
func TestChannelClipHoldsWhenTheNextActionRecastsIt(t *testing.T) {
	const channelID = 910109
	spellID := ActionID{SpellID: channelID}.ToProto()
	afterTwoTicks := &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
		Op:  proto.APLValueCompare_OpGe,
		Lhs: &proto.APLValue{Value: &proto.APLValue_SpellChanneledTicks{SpellChanneledTicks: &proto.APLValueSpellChanneledTicks{SpellId: spellID}}},
		Rhs: constValue("2"),
	}}}
	firstSecond := &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
		Op:  proto.APLValueCompare_OpLt,
		Lhs: &proto.APLValue{Value: &proto.APLValue_CurrentTime{CurrentTime: &proto.APLValueCurrentTime{}}},
		Rhs: constValue("1s"),
	}}}
	channel := func(condition *proto.APLValue, allowRecast bool) *proto.APLListItem {
		return &proto.APLListItem{Action: &proto.APLAction{
			Condition: condition,
			Action:    &proto.APLAction_ChannelSpell{ChannelSpell: &proto.APLActionChannelSpell{SpellId: spellID, InterruptIf: afterTwoTicks, AllowRecast: allowRecast}},
		}}
	}
	multidot := &proto.APLListItem{Action: &proto.APLAction{Action: &proto.APLAction_Multidot{Multidot: &proto.APLActionMultidot{SpellId: spellID, MaxDots: 1}}}}
	sequence := &proto.APLListItem{Action: &proto.APLAction{Action: &proto.APLAction_Sequence{Sequence: &proto.APLActionSequence{
		Name:    "channels",
		Actions: []*proto.APLAction{channel(nil, false).Action, channel(nil, false).Action},
	}}}}
	strictSequence := &proto.APLListItem{Action: &proto.APLAction{Action: &proto.APLAction_StrictSequence{StrictSequence: &proto.APLActionStrictSequence{
		Actions: []*proto.APLAction{channel(nil, false).Action, channel(nil, false).Action},
	}}}}
	groupRef := &proto.APLListItem{Action: &proto.APLAction{Action: &proto.APLAction_GroupReference{GroupReference: &proto.APLActionGroupReference{GroupName: "channel"}}}}
	group := func(item *proto.APLListItem) []*proto.APLGroup {
		return []*proto.APLGroup{{Name: "channel", Actions: []*proto.APLListItem{item}}}
	}

	for _, tc := range []struct {
		name   string
		rows   []*proto.APLListItem
		groups []*proto.APLGroup
		castAt []time.Duration
	}{
		{"in the priority list", []*proto.APLListItem{channel(nil, false)}, nil, seconds(0, 5, 10)},
		{"behind a condition on its aura", []*proto.APLListItem{channel(notAuraActive(spellID), false)}, nil, seconds(0, 5, 10)},
		{"in a group", []*proto.APLListItem{groupRef}, group(channel(nil, false)), seconds(0, 5, 10)},
		{"in a group behind a condition on its aura", []*proto.APLListItem{groupRef}, group(channel(notAuraActive(spellID), false)), seconds(0, 5, 10)},
		{"as the current step of a sequence", []*proto.APLListItem{sequence}, nil, seconds(0, 5)},
		{"as the next step of its strict sequence, and its first once it restarts", []*proto.APLListItem{strictSequence}, nil, seconds(0, 5, 10)},
		{"as a multidot of the spell", []*proto.APLListItem{channel(firstSecond, false), multidot}, nil, seconds(0, 5, 10)},
		{"with the recast allowed", []*proto.APLListItem{channel(notAuraActive(spellID), true)}, nil, seconds(0, 2, 4, 6, 8, 10)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var castAt []time.Duration
			var spell *Spell
			sim, fw, _ := setupFakeRageRotationWith(func(char *Character) {
				spell = char.RegisterSpell(SpellConfig{
					ActionID: ActionID{SpellID: channelID},
					Flags:    SpellFlagAPL | SpellFlagChanneled,
					Cast:     CastConfig{DefaultCast: Cast{GCD: GCDDefault}},
					Dot:      DotConfig{Aura: Aura{Label: "Test Channel"}, NumberOfTicks: 5, TickLength: time.Second},
					ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
						castAt = append(castAt, sim.CurrentTime)
						spell.Dot(target).Apply(sim)
					},
				})
			})
			spell.finalize()
			fw.Rotation = fw.newAPLRotation(&proto.APLRotation{
				Type:         proto.APLRotation_TypeAPL,
				Groups:       tc.groups,
				PriorityList: tc.rows,
			})
			sim.Cleanup()
			sim.Reset()
			sim.PrePull()
			sim.Step()
			fw.AutoAttacks.CancelAutoSwing(sim)

			ct := &channelTest{sim: sim, fw: fw, rot: fw.Rotation}
			ct.runUntil(10500 * time.Millisecond)
			if !slices.Equal(castAt, tc.castAt) {
				t.Errorf("channel cast at %v, want %v", castAt, tc.castAt)
			}
		})
	}
}

// With a range, each channel draws its clip delay once: its ticks and the wait after its end read the draw, and
// channel_clip_delay reads the middle between channels. Without a range every channel keeps the setting.
func TestChannelClipDelayIsDrawnOncePerChannel(t *testing.T) {
	const channelID = 910110
	const low, high = 100 * time.Millisecond, 250 * time.Millisecond
	for _, top := range []time.Duration{0, high} {
		request := fakeRageSimRequest()
		request.Raid.Parties[0].Players[0].ChannelClipDelayMs = int32(low.Milliseconds())
		request.Raid.Parties[0].Players[0].ChannelClipDelayMaxMs = int32(top.Milliseconds())
		var clip APLValue
		var castAt []time.Duration
		var tickReads [][]time.Duration // The value each tick of each channel reads.
		var spell *Spell
		sim, fw, _ := setupFakeRageRotationFrom(request, func(char *Character) {
			spell = char.RegisterSpell(SpellConfig{
				ActionID: ActionID{SpellID: channelID},
				Flags:    SpellFlagAPL | SpellFlagChanneled,
				Cast:     CastConfig{DefaultCast: Cast{GCD: GCDDefault}},
				Dot: DotConfig{
					Aura:          Aura{Label: "Test Channel"},
					NumberOfTicks: 3,
					TickLength:    time.Second,
					OnTick: func(sim *Simulation, _ *Unit, _ *Dot) {
						tickReads[len(tickReads)-1] = append(tickReads[len(tickReads)-1], clip.GetDuration(sim))
					},
				},
				ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
					castAt = append(castAt, sim.CurrentTime)
					tickReads = append(tickReads, nil)
					spell.Dot(target).Apply(sim)
				},
			})
		})
		spell.finalize()
		fw.Rotation = fw.newAPLRotation(&proto.APLRotation{
			Type: proto.APLRotation_TypeAPL,
			PriorityList: []*proto.APLListItem{{Action: &proto.APLAction{
				Action: &proto.APLAction_ChannelSpell{ChannelSpell: &proto.APLActionChannelSpell{SpellId: ActionID{SpellID: channelID}.ToProto()}},
			}}},
		})
		clip = fw.Rotation.newValueChannelClipDelay(&proto.APLValueChannelClipDelay{}, nil)
		between := low
		if top != 0 {
			between = (low + high) / 2
		}
		var endReads []time.Duration
		fw.OnChannelEnd(func(sim *Simulation, _ *Dot) {
			endReads = append(endReads, clip.GetDuration(sim))
		})
		sim.Cleanup()
		sim.Reset()
		sim.PrePull()
		sim.Step()
		fw.AutoAttacks.CancelAutoSwing(sim)

		ct := &channelTest{sim: sim, fw: fw, rot: fw.Rotation}
		ct.runUntil(150 * time.Second)

		seen := map[time.Duration]bool{}
		for i := range len(castAt) - 1 {
			reads := tickReads[i]
			if len(reads) != 3 {
				t.Fatalf("up to %v: channel %d ticks %d times, want 3", top, i, len(reads))
			}
			drawn := reads[0]
			if drawn < low || drawn > max(low, top) {
				t.Fatalf("up to %v: channel %d draws %v, want %v to %v", top, i, drawn, low, max(low, top))
			}
			for _, read := range reads {
				if read != drawn {
					t.Fatalf("up to %v: channel %d reads %v at its ticks, want %v at each", top, i, reads, drawn)
				}
			}
			if wait := castAt[i+1] - castAt[i] - 3*time.Second; wait != drawn {
				t.Errorf("up to %v: the cast after channel %d waits %v, want its draw %v", top, i, wait, drawn)
			}
			seen[drawn] = true
		}
		for i, read := range endReads {
			if read != between {
				t.Fatalf("up to %v: channel_clip_delay reads %v after channel %d ends, want %v", top, read, i, between)
			}
		}
		if top == 0 && len(seen) != 1 {
			t.Errorf("no range: the channels draw %d clip delays, want the setting alone", len(seen))
		}
		if top != 0 && len(seen) < len(castAt)/2 {
			t.Errorf("up to %v: %d channels draw only %d different clip delays", top, len(castAt)-1, len(seen))
		}
	}
}

// A channel cut inside its GCD hands the rotation back at the GCD's end, also after an early look during the GCD.
func TestChannelCutInsideItsGCDLooksAtTheGCDEnd(t *testing.T) {
	const channelID = 910111
	afterOneTick := &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
		Op:  proto.APLValueCompare_OpGe,
		Lhs: &proto.APLValue{Value: &proto.APLValue_SpellChanneledTicks{SpellChanneledTicks: &proto.APLValueSpellChanneledTicks{SpellId: ActionID{SpellID: channelID}.ToProto()}}},
		Rhs: constValue("1"),
	}}}

	for _, tc := range []struct {
		name    string
		tick    time.Duration
		queued  bool // The channel's cooldown ends 255 ms in, so the rotation queues it.
		eventAt time.Duration
		wantEnd time.Duration // After the channel starts.
	}{
		{"1 s ticks, cast", time.Second, false, 0, time.Second},
		{"1 s ticks, queued", time.Second, true, 0, time.Second},
		{"1 s ticks, cast, a reaction during the GCD", time.Second, false, 500 * time.Millisecond, time.Second},
		{"1.2 s ticks, cast", 1200 * time.Millisecond, false, 0, 1500 * time.Millisecond},
		{"1.2 s ticks, queued", 1200 * time.Millisecond, true, 0, 1500 * time.Millisecond},
		{"1.2 s ticks, cast, a reaction during the GCD", 1200 * time.Millisecond, false, 500 * time.Millisecond, 1500 * time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var channelAt, fillerAt []time.Duration
			var filler *Spell
			ct := newChannelTest(func(ct *channelTest, char *Character) *Spell {
				filler = char.RegisterSpell(nukeConfig(&fillerAt))
				return char.RegisterSpell(SpellConfig{
					ActionID: ActionID{SpellID: channelID},
					Flags:    SpellFlagAPL | SpellFlagChanneled,
					Cast: CastConfig{
						DefaultCast: Cast{GCD: GCDDefault},
						CD:          Cooldown{Timer: char.NewTimer(), Duration: time.Minute},
					},
					Dot: DotConfig{Aura: Aura{Label: "Test Channel"}, NumberOfTicks: 5, TickLength: tc.tick},
					ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
						channelAt = append(channelAt, sim.CurrentTime)
						spell.Dot(target).Apply(sim)
					},
				})
			})
			filler.finalize()
			ct.start(
				ct.rot.newActionChannelSpell(&proto.APLActionChannelSpell{SpellId: ct.spell.ActionID.ToProto(), InterruptIf: afterOneTick}),
				ct.castOf(filler),
			)
			if tc.queued {
				ct.spell.CD.Set(255 * time.Millisecond)
			}
			if tc.eventAt > 0 {
				ct.sim.AddPendingAction(NewDelayedAction(DelayedActionOptions{
					DoAt:     tc.eventAt,
					OnAction: func(sim *Simulation) { ct.fw.ReactToEvent(sim, false, true) },
				}))
			}

			ct.runUntil(10 * time.Second)
			if len(channelAt) != 1 || len(ct.channelEnd) != 1 {
				t.Fatalf("channel cast at %v and ended at %v, want one channel", channelAt, ct.channelEnd)
			}
			start := channelAt[0]
			wantStart := time.Duration(0)
			if tc.queued {
				wantStart = 255*time.Millisecond + 1
			}
			if start != wantStart {
				t.Fatalf("channel went off at %v, want %v", start, wantStart)
			}
			if end := ct.channelEnd[0] - start; end != tc.wantEnd {
				t.Errorf("channel ended %v after its start, want %v", end, tc.wantEnd)
			}
			if len(fillerAt) == 0 || fillerAt[0]-start != GCDDefault {
				t.Errorf("filler cast at %v, want the first at the channel's GCD end, %v after its start at %v", fillerAt, GCDDefault, start)
			}
		})
	}
}

// A reaction during a channel's GCD cuts it at once outside the queue window, and inside it leaves the cut to the GCD's end.
func TestChannelCutByAReactionWaitsInsideTheQueueWindow(t *testing.T) {
	for _, tc := range []struct {
		name      string
		eventAt   time.Duration
		wantTicks int
		wantEnd   time.Duration
	}{
		{"outside the queue window", 900 * time.Millisecond, 0, 900 * time.Millisecond},
		{"inside the queue window", 1150 * time.Millisecond, 1, 1500 * time.Millisecond},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ticks, fillerAt []time.Duration
			var filler *Spell
			ct := newChannelTest(func(ct *channelTest, char *Character) *Spell {
				filler = char.RegisterSpell(nukeConfig(&fillerAt))
				return char.RegisterSpell(SpellConfig{
					ActionID: ActionID{SpellID: 910111},
					Flags:    SpellFlagAPL | SpellFlagChanneled,
					Cast: CastConfig{
						DefaultCast: Cast{GCD: GCDDefault},
						CD:          Cooldown{Timer: char.NewTimer(), Duration: time.Minute},
					},
					Dot: DotConfig{
						Aura:          Aura{Label: "Test Channel"},
						NumberOfTicks: 5,
						TickLength:    1200 * time.Millisecond,
						OnTick: func(sim *Simulation, _ *Unit, _ *Dot) {
							ticks = append(ticks, sim.CurrentTime)
						},
					},
					ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
						spell.Dot(target).Apply(sim)
					},
				})
			})
			filler.finalize()
			ct.start(ct.channelOf(ct.spell, "true", false), ct.castOf(filler))
			ct.sim.AddPendingAction(NewDelayedAction(DelayedActionOptions{
				DoAt:     tc.eventAt,
				OnAction: func(sim *Simulation) { ct.fw.ReactToEvent(sim, false, true) },
			}))

			ct.runUntil(3 * time.Second)
			if len(ticks) != tc.wantTicks || len(ct.channelEnd) != 1 || ct.channelEnd[0] != tc.wantEnd {
				t.Errorf("channel ticked at %v and ended at %v, want %d ticks and an end at %v", ticks, ct.channelEnd, tc.wantTicks, tc.wantEnd)
			}
			if len(fillerAt) == 0 || fillerAt[0] != GCDDefault {
				t.Errorf("filler cast at %v, want the first at the GCD's end, %v", fillerAt, GCDDefault)
			}
		})
	}
}
