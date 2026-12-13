package core

import (
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
)

func TestRandomFriendlyReferencesShareOneTargetPerActionPick(t *testing.T) {
	request := fakeRageSimRequest()
	request.Raid.TargetDummies = 4
	sim := setupFakeRageSimFrom(request)
	unit := &sim.Raid.Parties[0].Players[0].GetCharacter().Unit
	rotation := unit.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL})
	ref := &proto.UnitReference{Type: proto.UnitReference_RandomFriendlyTarget}
	condition := rotation.GetSourceUnit(ref)
	cast := rotation.GetTargetUnit(ref)
	seen := make(map[*Unit]bool)
	for range 40 {
		rotation.getNextAction(sim)
		target := cast.Get()
		if target == nil || target == unit || target.IsOpponent(unit) {
			t.Fatal("random friendly target is not an initialized target dummy")
		}
		if condition.Get() != target || cast.Get() != target {
			t.Fatal("condition and cast read different targets during one action pick")
		}
		seen[target] = true
	}
	if len(seen) != 4 {
		t.Errorf("random target visited %d dummies, want all four", len(seen))
	}

	plain := unit.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL})
	plain.getNextAction(sim)
	if plain.randomFriendlyTarget != nil {
		t.Fatal("a rotation without random references created a random target")
	}
}

// A dot reference on the random friendly target reads the HoT on the dummy the action pick rolled, and one on an
// unknown spell warns once.
func TestRandomFriendlyDotReferenceReadsTheRolledDummysHot(t *testing.T) {
	const hotID = 910107
	request := fakeRageSimRequest()
	request.Raid.TargetDummies = 4
	sim := NewSim(request, simsignals.CreateSignals())
	char := sim.Raid.Parties[0].Players[0].GetCharacter()
	sim.Environment.State = Constructed
	spell := char.RegisterSpell(SpellConfig{
		ActionID:     ActionID{SpellID: hotID},
		Flags:        SpellFlagAPL,
		Hot:          DotConfig{Aura: Aura{Label: "Random Friendly HoT Test"}, NumberOfTicks: 5, TickLength: time.Second},
		ApplyEffects: func(*Simulation, *Unit, *Spell) {},
	})
	sim.Environment.State = Finalized
	spell.finalize()
	sim.Reset()
	rotation := char.newAPLRotation(&proto.APLRotation{Type: proto.APLRotation_TypeAPL})
	ref := rotation.GetTargetUnit(&proto.UnitReference{Type: proto.UnitReference_RandomFriendlyTarget})
	dot := rotation.NewDotReference(ref, ActionID{SpellID: hotID}.ToProto())
	for range 20 {
		rotation.getNextAction(sim)
		if got, want := dot.Get(), spell.Dot(ref.Get()); got == nil || got != want {
			t.Fatalf("dot reference read %v, want the dot on %s", got, unitLabel(ref.Get()))
		}
	}

	before := len(rotation.curValidations)
	rotation.NewDotReference(rotation.GetTargetUnit(nil), ActionID{SpellID: hotID + 1}.ToProto())
	if got := len(rotation.curValidations) - before; got != 1 {
		t.Errorf("a dot reference on an unknown spell warned %d times, want once", got)
	}
}
