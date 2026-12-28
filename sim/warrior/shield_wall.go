package warrior

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var shieldWallRank = spellData.ShieldWall.Highest()

func (warrior *Warrior) registerShieldWall() {
	aura := spelldata.RegisterBuff(&warrior.Character, shieldWallRank)

	config := spelldata.SpellConfig(&warrior.Unit, shieldWallRank, spelldata.SelfBuff(aura))

	spell := warrior.RegisterSpell(config)

	warrior.deactivateWithoutShield(aura)

	warrior.AddMajorCooldown(core.MajorCooldown{
		Spell: spell,
		Type:  core.CooldownTypeSurvival,
		ShouldActivate: func(s *core.Simulation, c *core.Character) bool {
			return warrior.CurrentHealthPercent() < 0.4
		},
	})
}
