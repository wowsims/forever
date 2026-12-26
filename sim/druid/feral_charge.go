package druid

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

// The Bear Form and Cat Form charges: two spells, not ranks of one.
var feralCharges = spelldata.Ranked(16979, 414924)

func (druid *Druid) registerFeralChargeSpell() {
	root := spellData.FeralChargeTriggered.Highest()
	roots := druid.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.RegisterAura(spelldata.AuraConfig(root, spelldata.Label(root.Name+" - "+druid.Label)))
	})
	feralCharges.Each(func(_ int32, rank *spelldata.Spell) {
		config := spelldata.SpellConfig(&druid.Unit, rank)
		config.Flags |= core.SpellFlagAPL | core.SpellFlagMovesToTarget
		config.Cast.IgnoreHaste = true
		config.ExtraCastCondition = func(_ *core.Simulation, _ *core.Unit) bool {
			return druid.Talents.FeralCharge
		}
		var chargeMovement *core.Aura
		if rank.ID == 16979 {
			chargeMovement = core.MakeDashAura(&druid.Unit, rank.Name+" Movement", core.ActionID{SpellID: rank.ID, Tag: 1}, 5*time.Second, nil)
			druid.FeralChargeMovementAura = chargeMovement
			config.RelatedAuraArrays = roots.ToMap()
		}
		// Cat Form's lands on the target. Bear Form's overshoots the discrete range updates to reach melee.
		landsAt := core.TernaryFloat64(rank.ID == 414924, 0, core.MaxMeleeRange-1)
		config.LandsAt = func(float64) float64 { return landsAt }
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
			if druid.InForm(Cat) {
				// Cat Charge ends Prowl in game, even though its row carries ATTR_EX_1_NO_STEALTH_BREAK:
				// https://github.com/ClassicWoWCommunity/forever-bugs/issues/94#issuecomment-5800438318
				druid.breakProwl(sim)
				// Timed movement must not restore the position of an earlier walk.
				druid.StopMoving(sim)
				// TODO: Verify the modeled travel speed and landing delay in game.
				travel := core.DurationFromSeconds(druid.DistanceTo(target) / 80)
				druid.ExtendGCDUntil(sim, max(druid.NextGCDAt(), sim.CurrentTime+travel))
				druid.StandAt(sim, landsAt)
				druid.MoveDuration(travel, sim)
				landingDelay := core.DurationFromSeconds(0.150 + sim.RandomFloat("Cat Charge")*0.6)
				druid.AutoAttacks.CancelMeleeSwing(sim)
				sim.AddPendingAction(&core.PendingAction{
					NextActionAt: sim.CurrentTime + travel + landingDelay,
					Priority:     core.ActionPriorityDOT,
					OnAction: func(sim *core.Simulation) {
						druid.AutoAttacks.EnableMeleeSwing(sim)
					},
				})
				return
			}
			if !druid.InForm(Bear) {
				return
			}
			chargeMovement.Activate(sim)
			druid.MoveTo(target, landsAt, sim)
			roots.Get(target).Activate(sim)
		}
		charge := druid.RegisterSpell(config)
		if (rank.ID == 414924 && druid.StartingForm == Cat) || (rank.ID == 16979 && druid.StartingForm != Cat) {
			druid.FeralCharge = charge
		}
	})
}
