package forever

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// Registers an item's proc listener under the name and the item's action, live while the item is worn. Two listeners
// on one item need a name each, since core folds a second one under the same label into the first.
func registerItemProc(character *core.Character, itemID int32, name string, trigger core.ProcTrigger) {
	trigger.Name = name
	trigger.ActionID = core.ActionID{ItemID: itemID}
	character.ItemSwap.RegisterProc(itemID, character.MakeProcTriggerAura(trigger))
}

// A "Chance on hit" listener on the item's own weapon, at the procs per minute given.
func chanceOnHit(itemID int32, ppm float64) spelldata.ProcOpt {
	return func(character *core.Character, trigger *core.ProcTrigger) {
		spelldata.WeaponProc()(character, trigger)
		trigger.ProcChance = 0
		trigger.DPM = character.NewDynamicLegacyProcForWeapon(itemID, ppm, 0)
	}
}
