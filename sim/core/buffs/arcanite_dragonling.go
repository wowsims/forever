package buffs

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// When an Arcanite Dragonling begins Flame Buffet: first after its summon, then after each cast end (EV-0270).
const (
	FlameBuffetFirstMin = 6 * time.Second
	FlameBuffetFirstMax = 24 * time.Second
	FlameBuffetWaitMin  = 7 * time.Second
	FlameBuffetWaitMax  = 20 * time.Second
)

var arcaniteDragonlingSummon = spelldata.MustFind(19804)

// The debuff every owner's dragonling stacks on a target (EV-0270). A stack's amount reaches each spell of its school at
// the spell's coefficient.
func NewFlameBuffetAura(target *core.Unit) *core.Aura {
	registered := target.GetAura(arcaniteDragonlingsMeta.label(true)) != nil
	aura := NewSpellDataArcaniteDragonlingsAura(target, true, 0)
	if registered {
		return aura
	}
	taken := arcaniteDragonlingsSpell.FirstAura(dbcenums.A_MOD_DAMAGE_TAKEN)
	perStack := taken.AverageAt(core.CharacterLevel)
	school := core.SpellSchool(taken.Misc).SchoolIndex()
	return aura.ApplyOnStacksChange(func(_ *core.Aura, _ *core.Simulation, oldStacks, newStacks int32) {
		target.PseudoStats.SchoolBonusSpellDamage[school] += perStack * float64(newStacks-oldStacks)
	})
}

// Other raiders' dragonlings, all summoned on the target the raid starts on as its debuffs land. Their damage is their
// owners', so only the debuff counts.
func driveArcaniteDragonlings(target *core.Unit, debuffs *proto.Debuffs, _ *proto.Raid) {
	if target != target.Env.Raid.AllUnits[0].CurrentTarget {
		return
	}
	aura := NewFlameBuffetAura(target)

	// A dragonling takes no spell hit or Spell Piercing from its owner.
	dragonling := &core.Unit{Type: core.PetUnit, Level: core.CharacterLevel}
	attackTable := core.NewAttackTable(dragonling, target)
	school := arcaniteDragonlingsSpell.SpellSchool()
	flameBuffet := &core.Spell{Unit: dragonling, SpellSchool: school, SchoolIndex: school.SchoolIndex(),
		Flags: core.Ternary(arcaniteDragonlingsSpell.IsBinary(), core.SpellFlagBinary, core.SpellFlagNone)}

	var leavesAt time.Duration
	castAfter := func(sim *core.Simulation, cast *core.PendingAction, waitMin, waitMax time.Duration) {
		wait := time.Duration(sim.RollWithLabel(float64(waitMin), float64(waitMax), aura.Label))
		cast.NextActionAt = sim.CurrentTime + wait + arcaniteDragonlingsSpell.CastTime()
		if cast.NextActionAt < leavesAt {
			sim.AddPendingAction(cast)
		}
	}

	casts := make([]*core.PendingAction, debuffs.ArcaniteDragonlings)
	for i := range casts {
		cast := &core.PendingAction{Priority: core.ActionPriorityDOT}
		cast.OnAction = func(sim *core.Simulation) {
			if !target.RaidDebuffsDisabled() && flameBuffet.MagicHitCheck(sim, attackTable) {
				aura.Activate(sim)
				aura.AddStack(sim)
			}
			castAfter(sim, cast, FlameBuffetWaitMin, FlameBuffetWaitMax)
		}
		casts[i] = cast
	}
	aura.ApplyOnReset(func(_ *core.Aura, sim *core.Simulation) {
		leavesAt = sim.CurrentTime + arcaniteDragonlingSummon.Duration()
		for _, cast := range casts {
			cast.Cancel(sim)
			castAfter(sim, cast, FlameBuffetFirstMin, FlameBuffetFirstMax)
		}
	})
}
