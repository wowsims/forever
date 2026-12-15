package restoration

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/common"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func init() {
	RegisterRestorationShaman()
	common.RegisterAllEffects()
}

func healingFixture(t *testing.T, talents string) (*core.Simulation, *RestorationShaman, []*core.TargetDummy) {
	t.Helper()
	player := core.WithSpec(&proto.Player{
		Class: proto.Class_ClassShaman, Race: proto.Race_RaceDwarf,
		Equipment: &proto.EquipmentSpec{}, TalentsString: talents,
	}, &proto.Player_RestorationShaman{RestorationShaman: &proto.RestorationShaman{
		Options: &proto.RestorationShaman_Options{ClassOptions: &proto.ShamanOptions{}},
	}})
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.TargetDummies = 4
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 51},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*RestorationShaman), sim.Raid.GetTargetDummies()
}

func TestRestorationShaman(t *testing.T) {
	sim, sh, targets := healingFixture(t, "")
	for _, id := range []int32{10395, 10468, 1064, 10622, 10623} {
		s := sh.GetSpell(core.ActionID{SpellID: id})
		if s == nil || !s.Flags.Matches(core.SpellFlagHelpful) || !s.Flags.Matches(core.SpellFlagAPL) || s.CanCast(sim, sim.Encounter.ActiveTargetUnits[0]) {
			t.Fatalf("spell %d is not available for friendly casts only", id)
		}
		if s.DefaultCast.Cost <= 0 || s.DefaultCast.CastTime <= 0 {
			t.Fatalf("spell %d has no cost or cast time", id)
		}
		before := s.SpellMetrics[targets[0].UnitIndex].TotalHealing
		s.SkipCastAndApplyEffects(sim, &targets[0].Unit)
		if s.SpellMetrics[targets[0].UnitIndex].TotalHealing <= before {
			t.Fatalf("spell %d did not heal its primary target", id)
		}
	}
	if sh.GetSpell(core.ActionID{SpellID: 1239243}) != nil {
		t.Fatal("a build without Riptide registered the spell")
	}
}

func TestRiptideEmpowersSuccessiveChainHeals(t *testing.T) {
	sim, sh, targets := healingFixture(t, "--5533523315513151")
	riptideID := core.ActionID{SpellID: 1239243}
	riptide := sh.GetSpell(riptideID)
	chain := sh.GetSpell(core.ActionID{SpellID: 10623})
	if riptide == nil || chain == nil {
		t.Fatal("Riptide or Chain Heal was not registered")
	}
	const seed = 79
	primary := &targets[0].Unit
	bounce := &targets[1].Unit
	row := spelldata.MustFind(chain.SpellID).HealEffect()
	retained := float64(row.ChainAmp)
	boost := 1 + spelldata.MustFind(riptide.SpellID).EffectN(3).Percent()
	if boost <= 1 || retained <= 0 || retained >= 1 {
		t.Fatal("the game files do not state a boost or bounce attenuation")
	}
	cast := func() []float64 {
		t.Helper()
		before := make([]float64, len(targets))
		for i, target := range targets {
			before[i] = chain.SpellMetrics[target.UnitIndex].TotalHealing
		}
		sim.Reseed(seed)
		chain.SkipCastAndApplyEffects(sim, primary)
		for i, target := range targets {
			before[i] = chain.SpellMetrics[target.UnitIndex].TotalHealing - before[i]
		}
		return before
	}
	check := func(got, base []float64, want float64) {
		t.Helper()
		for i := range base {
			if math.Abs(got[i]-base[i]*want) > 0.01 {
				t.Errorf("target %d healed for %g; expected %g", i, got[i], base[i]*want)
			}
		}
	}
	base := cast()
	for i, amount := range base {
		if (i < int(row.ChainTargets)) != (amount > 0) {
			t.Fatalf("unexpected recipient at roster index %d", i)
		}
	}
	riptide.SkipCastAndApplyEffects(sim, bounce)
	check(cast(), base, 1)
	riptide.SkipCastAndApplyEffects(sim, primary)
	check(cast(), base, boost)
	if !riptide.Hot(primary).IsActive() {
		t.Fatal("the first Chain Heal removed Riptide")
	}
	check(cast(), base, boost)
	lowRank := sh.GetSpell(core.ActionID{SpellID: 408521})
	if lowRank == nil {
		t.Fatal("rank 1 Riptide was not registered")
	}
	lowRank.SkipCastAndApplyEffects(sim, primary)
	if !riptide.Hot(primary).IsActive() || !lowRank.Hot(primary).IsActive() {
		t.Fatal("Riptide ranks did not coexist on the primary target")
	}
	check(cast(), base, boost)

	expiry := riptide.Hot(primary).ExpiresAt()
	for sim.CurrentTime <= expiry && !sim.Step() {
	}
	if riptide.Hot(primary).IsActive() {
		t.Fatal("Riptide did not expire")
	}
	check(cast(), base, 1)
	if riptide.DefaultCast.CastTime != 0 {
		t.Fatal("Riptide was not instant")
	}
}

func TestRiptideRanksShareCooldown(t *testing.T) {
	sim, sh, targets := healingFixture(t, "--5533523315513151")
	high := sh.GetSpell(core.ActionID{SpellID: 1239243})
	low := sh.GetSpell(core.ActionID{SpellID: 408521})
	if high == nil || low == nil {
		t.Fatal("Riptide ranks were not registered")
	}
	target := &targets[0].Unit
	start := sim.CurrentTime
	if !high.Cast(sim, target) {
		t.Fatal("rank 3 Riptide did not cast")
	}
	ready := high.ReadyAt()
	if ready <= start || low.ReadyAt() != ready {
		t.Fatalf("rank 1 ready at %s, rank 3 at %s, cast at %s", low.ReadyAt(), ready, start)
	}
	sim.CurrentTime = ready - time.Millisecond
	if low.CanCast(sim, target) {
		t.Fatal("rank 1 Riptide can cast before the shared cooldown ends")
	}
	sim.CurrentTime = ready
	if !low.Cast(sim, target) {
		t.Fatal("rank 1 Riptide did not cast after the shared cooldown")
	}
	if !high.Hot(target).IsActive() || !low.Hot(target).IsActive() {
		t.Fatal("both Riptide ranks did not remain active")
	}
	if high.ReadyAt() != low.ReadyAt() || high.IsReady(sim) {
		t.Fatal("rank 1 Riptide did not start the shared cooldown")
	}
}
