package hunter

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var rapidFireRank = spellData.RapidFire.Highest()

func (hunter *Hunter) registerRapidFire() {
	aura := spelldata.RegisterBuff(&hunter.Character, rapidFireRank)
	hunter.speedPetFocusWith(aura, rangedHasteOf(rapidFireRank))

	config := spelldata.SpellConfig(&hunter.Unit, rapidFireRank, spelldata.Flags(core.SpellFlagAPL), spelldata.SelfBuff(aura))

	hunter.RapidFire = hunter.RegisterSpell(config)

	hunter.AddMajorCooldown(core.MajorCooldown{
		Spell: hunter.RapidFire,
		Type:  core.CooldownTypeDPS,
	})
}
