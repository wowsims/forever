package paladin

import (
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/spelldata"
)

var HolyStrikeRankMap = spellData.HolyStrike

// Holy Strike
// https://www.wowhead.com/forever/spell=10333
//
// An instant strike that causes 50% weapon damage plus an additional 97 to 121 as Holy damage.
//
// The spell states the flat part as its normalized-weapon-damage effect and the percentage as a
// second effect, and the percentage scales the flat part too.
//
// The spell power coefficient sits on the flat effect, but the paladin's own spell power goes
// through the weapon percent. Creature type damage in EV-0189.
// Judgement of the Crusader is taken at the full coefficient after the done multipliers.
// Seal of the Crusader's lighter swings cut the weapon damage, attack power share included, and
// leave the flat part whole (EV-0273).
// TODO: the spell power share stays whole, which the logs favour but do not settle (EV-0273).
func (paladin *Paladin) registerHolyStrike(_ int32, rank *spelldata.Spell) {
	coefficient := rank.DamageEffect().Coeff()

	// No BonusCoefficient: the spell power goes through the weapon percent, so the strike adds it by hand.
	config := spelldata.SpellConfig(&paladin.Unit, rank, spelldata.Melee(core.ProcMaskMeleeMHSpecial))
	config.ClassSpellMask = SpellMaskHolyStrike
	config.TakenBonusCoefficient = coefficient
	// Shieldsworn makes the strike hit with the shield, which the spell does not require, so the talent marks it.
	if paladin.Talents.Shieldsworn {
		config.Flags |= core.SpellFlagStrikesWithShield
	}

	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		weaponDamage := spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower(target)) / spell.Unit.PseudoStats.WeaponSpeedMultiplier
		baseDamage := rank.WeaponStrike(sim, spell, weaponDamage, coefficient*spell.SpellDamage(target))
		spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeSpecialHitAndCrit)
	}

	paladin.RegisterSpell(config)
}
