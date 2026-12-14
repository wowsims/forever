package forever

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Juju Flurry
// https://www.wowhead.com/forever/item=12450/juju-flurry
//
// Use: Increases the target's attack speed by 3% for 20 sec. (1 Min Cooldown)
//
// The aura is Seal of the Crusader's (A_MOD_ATTACKSPEED), so each swing and strike deals less by the
// same factor, which the tooltip leaves out (EV-0062, EV-0273).
// TODO: measured on the seal alone. Check Juju Flurry's white hits, specials and ranged attacks in game.
func init() {
	const itemID int32 = 12450
	core.NewConsumableEffect(itemID, func(agent core.Agent) {
		character := agent.GetCharacter()
		onUse := core.GetConsumableByID(itemID).OnUse()
		row := spelldata.MustFind(onUse.BuffId)
		actionID := core.ActionID{ItemID: itemID}

		auraConfig := spelldata.AuraConfig(row)
		auraConfig.ActionID = actionID
		aura := character.RegisterAura(auraConfig).
			AttachMultiplyWeaponSpeed(1 + row.Effect(dbcenums.A_MOD_ATTACKSPEED, 0).Percent())

		config := spelldata.SpellConfig(&character.Unit, row)
		config.ActionID = actionID
		config.Flags |= core.SpellFlagNoOnCastComplete
		// The spell states only the cooldown of its category. The item has the longer one of its own.
		config.Cast.SharedCD = config.Cast.CD
		config.Cast.CD = core.Cooldown{
			Timer:    character.NewTimer(),
			Duration: core.DurationFromMillis(onUse.GetOnUse().CooldownMs),
		}
		config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			aura.Activate(sim)
		}
		config.RelatedSelfBuff = aura

		character.AddMajorCooldown(core.MajorCooldown{
			Spell: character.RegisterSpell(config),
			Type:  core.CooldownTypeDPS,
		})
	})
}
