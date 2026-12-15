//go:build restoration_tuning_preview

package restoration

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

func TestRestorationTuningPreview(t *testing.T) {
	sim, sh, targets := healingFixture(t, "--5533523315513151")
	_, untalented, _ := healingFixture(t, "")
	target := &targets[0].Unit
	for _, id := range []int32{408521, 1239242, 1239243} {
		spell := sh.GetSpell(core.ActionID{SpellID: id})
		row := spelldata.MustFind(id)
		if spell.FullCooldown() != 8*time.Second || math.Abs(row.PeriodicEffect().Coeff()-0.20) > 1e-6 || row.EffectN(3).Percent() != 0.5 {
			t.Fatalf("Riptide %d does not have the announced cooldown, coefficient and bonus", id)
		}
		before := spell.SpellMetrics[target.UnitIndex].TotalHealing
		spell.SkipCastAndApplyEffects(sim, target)
		if spell.SpellMetrics[target.UnitIndex].TotalHealing <= before {
			t.Fatalf("Riptide %d did not tick on application", id)
		}
	}
	for _, check := range []struct {
		id        int32
		reduction time.Duration
	}{{10623, 500 * time.Millisecond}, {10395, time.Second}, {10468, 0}} {
		talented := sh.GetSpell(core.ActionID{SpellID: check.id})
		base := untalented.GetSpell(core.ActionID{SpellID: check.id})
		if got := base.CastTime() - talented.CastTime(); got != check.reduction {
			t.Errorf("spell %d cast time reduction = %s, want %s", check.id, got, check.reduction)
		}
		if got, want := talented.Cost.GetCurrentCost(), base.Cost.GetCurrentCost()*0.9; math.Abs(got-want) > 0.01 {
			t.Errorf("spell %d mana cost = %g, want %g", check.id, got, want)
		}
	}
	for id, want := range map[int32]float64{16191: 110, 17355: 166, 17360: 246, 1325257: 363} {
		if got := spelldata.MustFind(id).EffectN(1).BasePoints; got != want {
			t.Errorf("Mana Tide %d tick = %g, want %g", id, got, want)
		}
	}
}
