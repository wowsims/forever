package druid

import (
	"math"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

type DruidForm uint8

const (
	Humanoid DruidForm = 1 << iota
	Bear
	Cat
	Moonkin
	Tree
	DireBear
)

func (form DruidForm) Matches(other DruidForm) bool {
	return (form & other) != 0
}

func (druid *Druid) setForm(form DruidForm) {
	switch {
	case form.Matches(DireBear):
		// Dire Bear keeps the bear bit so a bear-only cast and InForm(Bear) both match.
		druid.form = Bear | DireBear
		druid.ShapeshiftForm = shapeshiftOf(spellData.DireBearForm.Highest())
	case form.Matches(Bear):
		druid.form = Bear
		druid.ShapeshiftForm = shapeshiftOf(spellData.BearForm.Highest())
	case form.Matches(Cat):
		druid.form = Cat
		druid.ShapeshiftForm = shapeshiftOf(spellData.CatForm.Highest())
	case form.Matches(Moonkin):
		druid.form = Moonkin
		druid.ShapeshiftForm = shapeshiftOf(spellData.MoonkinForm.Highest())
	default:
		druid.form = Humanoid
		druid.ShapeshiftForm = 0
	}
}

// The shapeshift aura's misc value is the game files' form id.
func shapeshiftOf(rank *spelldata.Spell) dbcenums.ShapeshiftForm {
	return dbcenums.ShapeshiftForm(rank.EffectN(1).Misc)
}

func (druid *Druid) InForm(form DruidForm) bool {
	return druid.form.Matches(form)
}

func (druid *Druid) leaveForm(sim *core.Simulation) {
	switch {
	case druid.CatFormAura != nil && druid.CatFormAura.IsActive():
		druid.CatFormAura.Deactivate(sim)
	case druid.DireBearFormAura != nil && druid.DireBearFormAura.IsActive():
		druid.DireBearFormAura.Deactivate(sim)
	case druid.BearFormAura != nil && druid.BearFormAura.IsActive():
		druid.BearFormAura.Deactivate(sim)
	case druid.MoonkinFormAura != nil && druid.MoonkinFormAura.IsActive():
		druid.MoonkinFormAura.Deactivate(sim)
	}
}

func (druid *Druid) ClearForm(sim *core.Simulation) {
	druid.leaveForm(sim)
	druid.setForm(Humanoid)
	if druid.HasManaBar() {
		druid.SetCurrentPowerBar(core.ManaBar)
	}
}

const catAttackPowerPerWeaponDPS = 15 // Cat Form attack power per point of the main hand's table DPS (EV-0259).

func (druid *Druid) catWeaponAttackPower() float64 {
	if item := druid.GetMHWeapon(); item != nil {
		return catAttackPowerPerWeaponDPS * (float64(item.UnroundedDPS) + druid.PseudoStats.BonusMHDps)
	}
	return 0
}

// Moves Cat Form's weapon attack power to ap.
func (druid *Druid) setCatWeaponAP(sim *core.Simulation, ap float64) {
	druid.AddStatDynamic(sim, stats.AttackPower, ap-druid.catWeaponAP)
	druid.catWeaponAP = ap
}

// The paw leaves out what the weapon's attack power adds to a swing, so a white hit keeps the endpoints EV-0041 measured.
func (druid *Druid) GetCatWeapon() core.Weapon {
	paw := druid.feralWeapon(1)
	share := druid.catWeaponAttackPower() * paw.SwingSpeed / paw.AttackPowerPerDPS
	paw.BaseDamageMin -= share
	paw.BaseDamageMax -= share
	return paw
}

// SpellShapeshiftForm.DamageVariance is 0.4 for Cat, Bear, and Dire Bear.
const feralPawVariance = 0.4

// The paw uses the weapon's table DPS and form variance, with single-precision endpoints
// rounded before AP and flat enchant or stone damage.
// TODO: Ingame test needed -- whether the paw also takes the QualityModifier the table DPS leaves out.
func (druid *Druid) feralWeapon(swingSpeed float64) core.Weapon {
	paw := core.Weapon{
		BaseDamageMin:        1,
		BaseDamageMax:        1,
		SwingSpeed:           swingSpeed,
		NormalizedSwingSpeed: swingSpeed,
		AttackPowerPerDPS:    core.DefaultAttackPowerPerDPS,
		MaxRange:             core.MaxMeleeRange,
	}
	if item := druid.GetMHWeapon(); item != nil {
		mean := float32(item.UnroundedDPS * float32(swingSpeed*1000))
		mean = float32(mean * 0.001)
		half := float32(float32(feralPawVariance) / 2)
		flat := item.Enchant.WeaponDamage + item.TempEnchantWeaponDamage + druid.PseudoStats.BonusMHDps*swingSpeed
		paw.BaseDamageMin = max(1, math.Floor(float64(float32(mean*float32(1-half))))) + flat
		paw.BaseDamageMax = max(1, math.Round(float64(float32(mean*float32(1+half))))) + flat
	}
	return paw
}

// Bear rage factor in EV-0037. No druid rage multiplier in game files.
const BearRageIsTwoHanded = true

func (druid *Druid) GetBearWeapon() core.Weapon {
	return druid.feralWeapon(2.5)
}

func (druid *Druid) RegisterCatFormAura() {
	form := spellData.CatForm.Highest()
	druid.CatFormAura = druid.registerFormAura(form, druid.StartingForm.Matches(Cat))
	spelldata.ParseEffects(&druid.Character, druid.CatFormAura, spellData.CatFormTriggered.Highest())
	druid.CatFormAura.AttachStatDependency(druid.NewDynamicStatDependency(stats.FeralAttackPower, stats.AttackPower, 1))

	druid.CatFormAura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
		druid.setCatWeaponAP(sim, druid.catWeaponAttackPower())
		druid.setForm(Cat)
		druid.SetFeralCombat(true)
		druid.SetCurrentPowerBar(core.EnergyBar)
		if !druid.Env.MeasuringStats {
			druid.AutoAttacks.SetMH(druid.GetCatWeapon())
		}
		druid.restoreCatEnergy(sim)
	})
	druid.CatFormAura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
		druid.setCatWeaponAP(sim, 0)
		druid.rememberCatEnergy(sim, druid.CurrentEnergy())
		druid.breakProwl(sim)
		druid.SetFeralCombat(false)
		druid.restoreHumanoidBody()
	})
}

// Bear Form (Passive2) 21178 holds the bear forms' threat, an A_MOD_THREAT on every school. Neither
// form's spell names it, so the store carries it as an extra spell.
const bearFormThreatSpellID = 21178

func (druid *Druid) RegisterBearFormAura() {
	druid.BearFormAura = druid.registerBearAura(spellData.BearForm.Highest(), spellData.BearFormTriggered.Highest(), Bear, druid.StartingForm == Bear)
	// Out of the APL with its spell, which Dire Bear Form replaces.
	druid.BearFormAura.HideFromAPL = true
	druid.DireBearFormAura = druid.registerBearAura(spellData.DireBearForm.Highest(), spellData.DireBearFormTriggered.Highest(), DireBear, druid.StartingForm.Matches(DireBear))
}

func (druid *Druid) registerBearAura(form *spelldata.Spell, passive *spelldata.Spell, kind DruidForm, starting bool) *core.Aura {
	aura := druid.registerFormAura(form, starting)
	aura.AttachStatDependency(druid.NewDynamicStatDependency(stats.FeralAttackPower, stats.AttackPower, 1))
	// Form health in EV-0037.
	// TODO: Ingame research needed -- effect 4 of Bear Form and Dire Bear Form is aura 668, which core
	// does not name.
	spelldata.ParseEffects(&druid.Character, aura, passive)
	spelldata.ParseEffects(&druid.Character, aura, spelldata.MustFind(bearFormThreatSpellID))
	aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
		druid.pauseCatEnergy(sim)
		druid.setForm(kind)
		druid.SetFeralCombat(true)
		druid.SetCurrentPowerBar(core.RageBar)
		if !druid.Env.MeasuringStats {
			druid.AutoAttacks.SetMH(druid.GetBearWeapon())
			// A swing replacement also asks the rotation to queue an attack before the swing.
			druid.AutoAttacks.SetReplaceMHSwing(druid.TryMaul)
		}
	})
	aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
		druid.AutoAttacks.SetReplaceMHSwing(nil)
		druid.cancelMaulQueue(sim)
		if druid.HasEnergyBar() && !druid.Env.MeasuringStats {
			druid.EnergyPerTick = druid.furorEnergyPerTick
			druid.rememberCatEnergy(sim, druid.CurrentEnergy())
		}
		druid.SetFeralCombat(false)
		druid.restoreHumanoidBody()
	})
	return aura
}

func (druid *Druid) registerFormAura(form *spelldata.Spell, starting bool) *core.Aura {
	return druid.RegisterAura(spelldata.AuraConfig(form, func(aura *core.Aura) {
		if starting {
			aura.BuildPhase = core.CharacterBuildPhaseBase
		}
	}))
}

// A change of form keeps the health percentage while the forms' health and Stamina move the maximum.
// It wraps the forms' handlers whole, so it runs in Initialize, after the talents have attached theirs.
func (druid *Druid) keepHealthPercentAcrossForms() {
	for _, aura := range []*core.Aura{druid.CatFormAura, druid.BearFormAura, druid.DireBearFormAura, druid.MoonkinFormAura} {
		if aura == nil {
			continue
		}
		onGain, onExpire := aura.OnGain, aura.OnExpire
		aura.OnGain = func(aura *core.Aura, sim *core.Simulation) {
			percent := druid.CurrentHealthPercent()
			onGain(aura, sim)
			druid.keepHealthPercent(percent)
		}
		aura.OnExpire = func(aura *core.Aura, sim *core.Simulation) {
			percent := druid.CurrentHealthPercent()
			onExpire(aura, sim)
			druid.keepHealthPercent(percent)
		}
	}
}

func (druid *Druid) keepHealthPercent(percent float64) {
	if !druid.Env.MeasuringStats {
		druid.SetCurrentHealthPercent(percent)
	}
}

func (druid *Druid) restoreHumanoidBody() {
	if druid.Env != nil && !druid.Env.MeasuringStats && druid.AutoAttacks.MH() != nil {
		druid.AutoAttacks.SetMH(druid.WeaponFromMainHand())
	}
	if druid.HasManaBar() {
		druid.SetCurrentPowerBar(core.ManaBar)
	}
	druid.setForm(Humanoid)
}

func (druid *Druid) registerCatFormSpell() {
	druid.CatForm = druid.registerShapeshiftSpell(spellData.CatForm.Highest(), druid.CatFormAura)
}

func (druid *Druid) registerBearFormSpell() {
	druid.BearForm = druid.registerShapeshiftSpell(spellData.BearForm.Highest(), druid.BearFormAura)
	// Dire Bear Form replaces Bear Form once learned, at level 40.
	druid.BearForm.Flags &^= core.SpellFlagAPL
	druid.DireBearForm = druid.registerShapeshiftSpell(spellData.DireBearForm.Highest(), druid.DireBearFormAura)
}

func (druid *Druid) registerShapeshiftSpell(rank *spelldata.Spell, aura *core.Aura) *DruidSpell {
	config := spelldata.SpellConfig(&druid.Unit, rank)
	config.Flags |= core.SpellFlagAPL
	config.ExtraCastCondition = func(_ *core.Simulation, _ *core.Unit) bool {
		return aura != nil && (aura == druid.BearFormAura || aura == druid.DireBearFormAura || !aura.IsActive())
	}
	// A shift into Bear or Dire Bear Form starts the rage bar at 0, and Furor's rage comes on top. The
	// starting form is not cast, so the pull keeps the starting rage.
	var rageMetrics *core.ResourceMetrics
	if aura == druid.BearFormAura || aura == druid.DireBearFormAura {
		rageMetrics = druid.NewRageMetrics(core.ActionID{SpellID: rank.ID})
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		druid.leaveForm(sim)
		if rageMetrics != nil && druid.CurrentRage() > 0 {
			druid.SpendRage(sim, druid.CurrentRage(), rageMetrics)
		}
		aura.Activate(sim)
		if rageMetrics != nil {
			druid.furorRageOnEnterBear(sim)
		}
	}
	return druid.RegisterSpell(config)
}

// TODO: Verify a companion-triggered swing reset before adding a snake-weaving option.

// The rage chance, the tooltip's $m1: 0.2 at 1/5 through 1 at 5/5.
func (druid *Druid) furorFraction() float64 {
	return spellData.Furor.EffectAt(1).FractionAt(druid.Talents.Furor)
}

func (druid *Druid) rememberCatEnergy(sim *core.Simulation, energy float64) {
	if !druid.HasEnergyBar() {
		return
	}
	druid.furorStoredEnergy = energy
	druid.furorStoredValid = true
	druid.furorLeftCatAt = sim.CurrentTime
}

// A bear form stops energy regeneration and keeps the pool. Bear form energy in EV-0144.
func (druid *Druid) pauseCatEnergy(sim *core.Simulation) {
	if !druid.HasEnergyBar() || druid.Env.MeasuringStats {
		return
	}
	energy := druid.CurrentEnergy()
	if druid.furorStoredValid {
		seconds := max(0, (sim.CurrentTime - druid.furorLeftCatAt).Seconds())
		energy = min(druid.furorStoredEnergy+10*seconds, 100)
	}
	druid.rememberCatEnergy(sim, energy)
	druid.setEnergy(sim, energy)
	druid.furorEnergyPerTick = druid.EnergyPerTick
	druid.EnergyPerTick = 0
}

// Moves the bar to energy, through Furor's metrics.
func (druid *Druid) setEnergy(sim *core.Simulation, energy float64) {
	if delta := energy - druid.CurrentEnergy(); delta > 0 {
		druid.AddEnergy(sim, delta, druid.furorEnergyMetrics())
	} else if delta < 0 {
		druid.SpendEnergy(sim, -delta, druid.furorEnergyMetrics())
	}
}

// The tooltip's rule, priced with $m2: the energy left in Cat Form, with what the bar gained in a bear
// form, plus ${10*($m2/100)} for each second spent outside Bear Form or Dire Bear Form, up to
// ${100*($m2/100)}. Talent ranks in EV-0037.
func (druid *Druid) restoreCatEnergy(sim *core.Simulation) {
	if !druid.HasEnergyBar() || druid.Env.MeasuringStats {
		return
	}
	// Only the starting Cat Form finds nothing stored, and it keeps the pull's bar: the cat was in Cat Form
	// before the pull. Furor's share on every entry in EV-0037.
	// TODO: Ingame research needed -- what death does to the stored energy.
	if !druid.furorStoredValid {
		return
	}
	seconds := max(0, (sim.CurrentTime - druid.furorLeftCatAt).Seconds())
	fraction := spellData.Furor.EffectAt(2).FractionAt(druid.Talents.Furor)
	druid.setEnergy(sim, fraction*min(druid.furorStoredEnergy+10*seconds, 100))
}

func (druid *Druid) furorRageOnEnterBear(sim *core.Simulation) {
	chance := druid.furorFraction()
	if chance == 0 || !druid.HasRageBar() || druid.Env.MeasuringStats {
		return
	}
	if !sim.Proc(chance, "Furor") {
		return
	}
	rage := spellData.FurorTriggered.Highest().EnergizeEffect().Tenths()
	druid.AddRage(sim, rage, druid.furorRageMetrics())
}

func (druid *Druid) furorEnergyMetrics() *core.ResourceMetrics {
	if druid.furorEnergyMetric == nil {
		druid.furorEnergyMetric = druid.NewEnergyMetrics(core.ActionID{SpellID: spellData.Furor.Highest().ID})
	}
	return druid.furorEnergyMetric
}

func (druid *Druid) furorRageMetrics() *core.ResourceMetrics {
	if druid.furorRageMetric == nil {
		druid.furorRageMetric = druid.NewRageMetrics(core.ActionID{SpellID: spellData.FurorTriggered.Highest().ID})
	}
	return druid.furorRageMetric
}

func (druid *Druid) RegisterMoonkinFormAura() {
	if !druid.Talents.MoonkinForm {
		return
	}
	druid.MoonkinFormAura = druid.registerFormAura(spellData.MoonkinForm.Highest(), druid.StartingForm.Matches(Moonkin))
	// The crit of Moonkin Aura 24907 is the raid buff AddRaidBuffs turns on.
	spelldata.ParseEffects(&druid.Character, druid.MoonkinFormAura, spellData.MoonkinFormTriggered.ByID(24905))
	// Of the form's own effects only Omen of Clarity's proc chance and proc cooldown have a sim kind.
	spelldata.ParseEffects(&druid.Character, druid.MoonkinFormAura, spellData.MoonkinForm.Highest(), spelldata.Effects(5, 6))
	druid.MoonkinFormAura.ApplyOnGain(func(_ *core.Aura, _ *core.Simulation) {
		druid.setForm(Moonkin)
		druid.SetCurrentPowerBar(core.ManaBar)
	})
	druid.MoonkinFormAura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
		druid.restoreHumanoidBody()
	})
}

func (druid *Druid) RegisterMoonkinFormSpell() {
	if druid.MoonkinFormAura == nil {
		return
	}
	druid.MoonkinForm = druid.registerShapeshiftSpell(spellData.MoonkinForm.Highest(), druid.MoonkinFormAura)
}
