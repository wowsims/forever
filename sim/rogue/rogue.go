package rogue

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
)

const (
	SpellFlagBuilder     = core.SpellFlagAgentReserved2
	SpellFlagFinisher    = core.SpellFlagAgentReserved3
	SpellFlagColdBlooded = core.SpellFlagAgentReserved4
)

// Damage Done By Caster setup
const (
	DDBC_Hemorrhage = iota

	DDBC_Total
)

var TalentTreeSizes = [3]int{17, 19, 18}

const RogueBleedTag = "RogueBleed"

type Rogue struct {
	core.Character

	ClassSpellScaling float64

	Talents              *proto.RogueTalents
	Options              *proto.RogueOptions
	AssassinationOptions *proto.Rogue_Options

	AdditiveEnergyRegenBonus float64

	BladeFlurry    *core.Spell
	DeadlyPoison   *core.Spell
	Feint          *core.Spell
	Garrote        *core.Spell
	Ambush         *core.Spell
	Hemorrhage     *core.Spell
	GhostlyStrike  *core.Spell
	Riposte        *core.Spell
	WoundPoison    *core.Spell
	Mutilate       *core.Spell
	MutilateMH     *core.Spell
	MutilateOH     *core.Spell
	SinisterStrike *core.Spell
	Shank          *core.Spell
	DeathMark      *core.Spell
	Shadowstep     *core.Spell
	Preparation    *core.Spell
	Premeditation  *core.Spell
	ColdBlood      *core.Spell
	Vanish         *core.Spell
	AdrenalineRush *core.Spell
	InstantPoison  *core.Spell

	ExposeArmor  *core.Spell
	Rupture      *core.Spell
	SliceAndDice *core.Spell

	AdrenalineRushAura   *core.Aura
	BladeFlurryAura      *core.Aura
	ExposeArmorAuras     core.AuraArray
	SliceAndDiceAura     *core.Aura
	MasterOfSubtletyAura *core.Aura
	ShadowstepAura       *core.Aura
	StealthAura          *core.Aura
	GhostlyStrikeAura    *core.Aura

	WoundPoisonDebuffAuras core.AuraArray

	ruthlessnessMetrics               *core.ResourceMetrics
	ruthlessnessChance                float64
	relentlessStrikesChance           float64 // Per combo point used.
	relentlessStrikesMetrics          *core.ResourceMetrics
	puncturingWoundsComboPointMetrics *core.ResourceMetrics

	HasPvpEnergy              bool
	DeathmantleBonus          float64
	SliceAndDiceBonusDuration time.Duration
}

// ApplyTalents implements core.Agent.
func (rogue *Rogue) ApplyTalents() {
	rogue.registerAssassinationTalents()
	rogue.registerCombatTalents()
	rogue.registerSubtletyTalents()
}

func (rogue *Rogue) GetCharacter() *core.Character {
	return &rogue.Character
}

func (rogue *Rogue) GetRogue() *Rogue {
	return rogue
}

func (rogue *Rogue) AddRaidBuffs(_ *proto.RaidBuffs)   {}
func (rogue *Rogue) AddPartyBuffs(_ *proto.PartyBuffs) {}

// Apply the effect of successfully casting a finisher to combo points
func (rogue *Rogue) ApplyFinisher(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
	numPoints := rogue.ComboPoints(target)
	rogue.SpendComboPoints(sim, target, spell.ComboPointMetrics())

	// Relentless Strikes
	if rogue.Talents.RelentlessStrikes > 0 && sim.Proc(rogue.relentlessStrikesChance*float64(numPoints), "Relentless Strikes") {
		rogue.AddEnergy(sim, relentlessStrikesEnergy, rogue.relentlessStrikesMetrics)
	}

	// Ruthlessness
	if rogue.Talents.Ruthlessness > 0 && sim.Proc(rogue.ruthlessnessChance, "Ruthlessness") {
		rogue.AddComboPoints(sim, target, 1, rogue.ruthlessnessMetrics)
	}
}

func (rogue *Rogue) GetBaseDamageFromCoefficient(c float64) float64 {
	return c * rogue.ClassSpellScaling
}

func (rogue *Rogue) Initialize() {
	rogue.registerAmbushSpell()
	rogue.registerBackstabSpell()
	rogue.registerEviscerate()
	rogue.registerExposeArmorSpell()
	rogue.registerGarrote()
	rogue.registerRupture()
	rogue.registerSinisterStrikeSpell()
	rogue.registerShank()
	rogue.registerSliceAndDice()
	rogue.registerVanishSpell()
	rogue.registerStealthAura()
	rogue.registerKickSpell()
	rogue.registerFeintSpell()
	rogue.registerPoised()

	ruthRank := spellData.Ruthlessness.Rank(rogue.Talents.Ruthlessness)
	if ruthRank != nil {
		rogue.ruthlessnessMetrics = rogue.NewComboPointMetrics(core.ActionID{SpellID: ruthRank.ID})
	}
	// Forever states a flat SpellAuraOptions.ProcChance of 100 on the talent spell and puts the
	// real per-rank chance on the effect, so ProcChanceAt would read 100% at every rank.
	rogue.ruthlessnessChance = spellData.Ruthlessness.FractionAt(rogue.Talents.Ruthlessness)
	rogue.relentlessStrikesChance = spellData.RelentlessStrikes.FractionAt(rogue.Talents.RelentlessStrikes)
	rogue.relentlessStrikesMetrics = rogue.NewEnergyMetrics(core.ActionID{SpellID: spellData.RelentlessStrikes.Highest().ID})
}

// The restored energy is a dummy effect of the triggered spell, which the talent's tooltip quotes.
var relentlessStrikesEnergy = spellData.RelentlessStrikesTriggered.Highest().EffectN(1).Average()

func (rogue *Rogue) ApplyAdditiveEnergyRegenBonus(sim *core.Simulation, increment float64) {
	oldBonus := rogue.AdditiveEnergyRegenBonus
	newBonus := oldBonus + increment
	rogue.AdditiveEnergyRegenBonus = newBonus
	rogue.MultiplyEnergyRegenSpeed(sim, (1.0+newBonus)/(1.0+oldBonus))
}

func (rogue *Rogue) Reset(sim *core.Simulation) {
	rogue.MultiplyEnergyRegenSpeed(sim, 1.0+rogue.AdditiveEnergyRegenBonus)
}

func (rogue *Rogue) OnEncounterStart(sim *core.Simulation) {
}

func NewRogue(character *core.Character, options *proto.Player, talents string) *Rogue {
	rogueOptions := options.GetRogue()
	rogue := &Rogue{
		Character: *character,
		Talents:   &proto.RogueTalents{},
		Options:   rogueOptions.Options.ClassOptions,
	}

	rogue.FillTalentsProto(rogue.Talents.ProtoReflect(), talents, TalentTreeSizes)

	// Passive rogue threat reduction: https://wotlk.wowhead.com/spell=21184/rogue-passive-dnd
	rogue.PseudoStats.ThreatMultiplier *= 1 + spellData.RoguePassive.Highest().EffectN(1).Percent()
	rogue.PseudoStats.CanParry = true

	maxEnergy := 100.0 + spellData.Vigor.ValueAt(rogue.Talents.Vigor)

	if rogue.HasPvpEnergy {
		maxEnergy += 10
	}

	rogue.EnableEnergyBar(core.EnergyBarOptions{
		MaxComboPoints: 5,
		MaxEnergy:      maxEnergy,
		UnitClass:      proto.Class_ClassRogue,
	})

	rogue.EnableAutoAttacks(rogue, core.AutoAttackOptions{
		MainHand:       rogue.WeaponFromMainHand(),
		OffHand:        rogue.WeaponFromOffHand(),
		AutoSwingMelee: true,
	})

	rogue.AddStatDependency(stats.Strength, stats.AttackPower, 1)
	rogue.AddStatDependency(stats.Agility, stats.AttackPower, 1)
	rogue.AddStatDependency(stats.Agility, stats.PhysicalCritPercent, core.CritPerAgiMaxLevel[character.Class])

	return rogue
}

// Deactivate Stealth if it is active. This must be added to all abilities that cause Stealth to fade.
func (rogue *Rogue) BreakStealth(sim *core.Simulation) {
	if rogue.StealthAura.IsActive() {
		rogue.StealthAura.Deactivate(sim)
		rogue.AutoAttacks.EnableAutoSwing(sim)
	}
}

// Does the rogue have a dagger equipped in the specified hand (main or offhand)?
func (rogue *Rogue) HasDagger(hand core.Hand) bool {
	if hand == core.MainHand && rogue.MainHand() != nil {
		return rogue.MainHand().WeaponType == proto.WeaponType_WeaponTypeDagger
	}

	if rogue.OffHand() != nil {
		return rogue.OffHand().WeaponType == proto.WeaponType_WeaponTypeDagger
	}

	return false
}

// Does the rogue have a thrown weapon equipped in the ranged slot?
func (rogue *Rogue) HasThrown() bool {
	weapon := rogue.Ranged()
	return weapon != nil && weapon.RangedWeaponType == proto.RangedWeaponType_RangedWeaponTypeThrown
}

// Check if the rogue is considered in "stealth" for the purpose of casting abilities
func (rogue *Rogue) IsStealthed() bool {
	return rogue.StealthAura.IsActive()
}

// What every finisher's cast has: it needs a combo point, and its metrics are split by the points it spends.
func (rogue *Rogue) finisher(config *core.SpellConfig) {
	config.ExtraCastCondition = rogue.FinisherExtraCastCondition
	config.MetricSplits = 6
	config.Cast.ModifyCast = rogue.setFinisherMetricsSplit
}

func (rogue *Rogue) FinisherExtraCastCondition(sim *core.Simulation, target *core.Unit) bool {
	return rogue.ComboPoints(target) > 0
}

func (rogue *Rogue) setFinisherMetricsSplit(_ *core.Simulation, spell *core.Spell, _ *core.Cast, target *core.Unit) {
	spell.SetMetricsSplit(rogue.ComboPoints(target))
}

func RegisterRogue() {
	core.RegisterAgentFactory(
		proto.Player_Rogue{},
		proto.Spec_SpecRogue,
		func(character *core.Character, options *proto.Player, _ *proto.Raid) core.Agent {
			return NewRogue(character, options, options.TalentsString)
		},
		func(player *proto.Player, spec any) {
			playerSpec, ok := spec.(*proto.Player_Rogue)
			if !ok {
				panic("Invalid spec value for Combat Rogue!")
			}
			player.Spec = playerSpec
		},
	)
}

// Agent is a generic way to access underlying rogue on any of the agents.
type RogueAgent interface {
	GetRogue() *Rogue
}

const (
	RogueSpellFlagNone int64 = 0
	RogueSpellAmbush   int64 = 1 << iota
	RogueSpellBackstab
	RogueSpellEviscerate
	RogueSpellExposeArmor
	RogueSpellFeint
	RogueSpellGarrote
	RogueSpellGouge
	RogueSpellRupture
	RogueSpellSinisterStrike
	RogueSpellSliceAndDice
	RogueSpellStealth
	RogueSpellVanish
	RogueSpellHemorrhage
	RogueSpellPremeditation
	RogueSpellPreparation
	RogueSpellShadowstep
	RogueSpellAdrenalineRush
	RogueSpellBladeFlurry
	RogueSpellColdBlood
	RogueSpellMutilate
	RogueSpellMutilateHit
	RogueSpellRiposte
	RogueSpellGhostlyStrike
	RogueSpellInstantPoison
	RogueSpellWoundPoison
	RogueSpellDeadlyPoison

	RogueSpellLast
	RogueSpellsAll    = RogueSpellLast<<1 - 1
	RogueSpellActives = RogueSpellGhostlyStrike<<1 - 1

	RogueSpellPoisons        = RogueSpellWoundPoison | RogueSpellDeadlyPoison | RogueSpellInstantPoison
	RogueSpellLethality      = RogueSpellSinisterStrike | RogueSpellGouge | RogueSpellBackstab | RogueSpellGhostlyStrike | RogueSpellMutilateHit | RogueSpellHemorrhage
	RogueSpellDirectFinisher = RogueSpellEviscerate
	RogueSpellFinisher       = RogueSpellDirectFinisher | RogueSpellSliceAndDice | RogueSpellRupture | RogueSpellExposeArmor
)
