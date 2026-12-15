package buffs

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

// The armor share is on the talent's curve, one value per rank. The buff spell states only the
// duration and the rank 1 share.
var inspirationTalent = spelldata.Talent(14892, 3)
var inspirationBuff = spelldata.MustFind(14893)

func inspirationAura(unit *core.Unit, points int32) *core.Aura {
	multiplier := inspirationTalent.MultiplierAt(points)

	armorDep := unit.NewDynamicMultiplyStat(stats.Armor, multiplier)

	// A label of its own, so a priest's Inspiration talent, whose proc aura takes the spell's name, keeps its own aura.
	return unit.GetOrRegisterAura(spelldata.AuraConfig(inspirationBuff, spelldata.Label("Healing Model Inspiration"))).AttachStatDependency(armorDep)
}

// Inspiration from a healing model, at the uptime it states, on whoever the model heals.
func applyInspiration(character *core.Character, uptime float64) {
	uptime = min(1, uptime)

	aura := inspirationAura(&character.Unit, inspirationTalent.Len())

	applyFixedUptimeAura(aura, uptime, time.Millisecond*2500, 1)
}
