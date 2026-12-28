package warlock

import (
	"github.com/wowsims/forever/sim/common/shared"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

var TalentTreeSizes = [3]int{17, 19, 16}

type Warlock struct {
	core.Character
	Talents *proto.WarlockTalents
	Options *proto.WarlockOptions

	// Base Spells
	Corruption  *core.Spell
	DrainLife   *core.Spell
	DrainSoul   *core.Spell
	Hellfire    *core.Spell
	Immolate    []*core.Spell // Every registered rank
	Incinerate  *core.Spell
	RainOfFire  *core.Spell
	SearingPain *core.Spell
	ShadowBolt  *core.Spell
	Soulfire    *core.Spell

	LifeTap *core.Spell

	// Curses
	CurseOfElements          *core.Spell
	CurseOfElementsAuras     core.AuraArray
	CurseOfRecklessness      *core.Spell
	CurseOfRecklessnessAuras core.AuraArray
	CurseOfWeakness          *core.Spell
	CurseOfWeaknessAuras     core.AuraArray
	CurseOfWeaknessAmpAuras  core.AuraArray
	Curses                   []*core.Spell

	// Banes
	BaneOfAgony *core.Spell
	BaneOfDoom  *core.Spell
	Banes       []*core.Spell

	BaneOfHavoc      *core.Spell
	BaneOfHavocAuras core.AuraArray

	// Summons
	SummonImp        *core.Spell
	SummonVoidwalker *core.Spell
	SummonSuccubus   *core.Spell
	SummonFelhunter  *core.Spell

	// Talent Tree Spells
	AmplifyCurse     *core.Spell
	DemonicSacrifice *core.Spell
	Conflagrate      *core.Spell
	Shadowburn       *core.Spell
	SiphonLife       *core.Spell
	Wrack            *core.Spell

	// Auras
	DemonicSacrificeAuras  map[proto.WarlockOptions_Summon]*core.Aura // Demonic Sacrifice's effect, by the demon sacrificed
	FelDominationAura      *core.Aura
	AmplifyCurseAura       *core.Aura
	AmplifyCurseMultiplier float64

	ShadowVulnerabilityAuras core.AuraArray
	DemonicBrandAuras        core.AuraArray
	conflagrateKeepsImmolate float64 // Shadow and Flame's chance that Conflagrate leaves Immolate burning
	NightfallProcAura        *core.Aura
	ShadowEmbraceAura        *core.Aura
	DemonicKnowledgeAura     *core.Aura

	// Pets
	ActivePet  *WarlockPet
	Felhunter  *WarlockPet
	Imp        *WarlockPet
	Succubus   *WarlockPet
	Voidwalker *WarlockPet

	// Armors
	DemonArmor *core.Aura

	SoulShardsAura *core.Aura      // the Soul Shards left this iteration, as its stacks
	reagentWaivers []reagentWaiver // the effects that lift the reagents of some spells while up

	afflictionDots   []*core.Spell               // Corruption, Siphon Life and Bane of Agony at every rank: what Soul Siphon counts and Wrack adds half points to
	drainSouls       []*core.Spell               // every registered rank of Drain Soul
	petActiveAuras   []*core.Aura                // the warlock's effects that last while a demon is out
	sacrificedDemon  proto.WarlockOptions_Summon // the demon whose Demonic Sacrifice effect is up, NoSummon for none
	lifeTapPetShare  float64                     // Demonic Energies: the share of Life Tap's mana the demon gains
	lifeTapManaBonus float64                     // Demonheart Raiment's 5pc: the share of mana Life Tap gains, added to Improved Life Tap's, at no more health
}

func (warlock *Warlock) GetCharacter() *core.Character {
	return &warlock.Character
}

func (warlock *Warlock) GetWarlock() *Warlock {
	return warlock
}

func RegisterWarlock() {
	core.RegisterAgentFactory(
		proto.Player_Warlock{},
		proto.Spec_SpecWarlock,
		func(character *core.Character, options *proto.Player, raid *proto.Raid) core.Agent {
			return NewWarlock(character, options, options.GetWarlock().Options.ClassOptions, raid)
		},
		func(player *proto.Player, spec any) {
			playerSpec, ok := spec.(*proto.Player_Warlock)
			if !ok {
				panic("Invalid spec value for Warlock!")
			}
			player.Spec = playerSpec
		},
	)
}

func (warlock *Warlock) Initialize() {

	// Curses
	warlock.registerCurseOfElements()
	warlock.registerBaneOfDoom()
	// Every trainer rank, for downranking, with rank 6 last.
	warlock.BaneOfAgony = spelldata.RegisterRanks(spellData.BaneOfAgony.Trained(), warlock.registerBaneOfAgonyRank)
	warlock.registerCurseOfRecklessness()
	warlock.registerCurseOfWeakness()

	// Every trainer rank, for downranking, with rank 6 last. Rank 7 comes from the Grimoire of
	// Corruption VII book and is not registered.
	warlock.Corruption = spelldata.RegisterRanks(spellData.Corruption.Trained(), warlock.registerCorruptionRank)
	warlock.registerDeathCoil()
	// Every trainer rank, for downranking, with rank 6 last.
	warlock.DrainLife = spelldata.RegisterRanks(spellData.DrainLife.Trained(), warlock.registerDrainLifeRank)
	warlock.registerDrainSoul()
	// Every trainer rank, for downranking, with rank 3 last.
	warlock.Hellfire = spelldata.RegisterRanks(spellData.Hellfire.Trained(), warlock.registerHellfireRank)
	warlock.registerImmolate()
	warlock.registerLifeTap()
	// Every trainer rank, for downranking, with rank 4 last.
	warlock.RainOfFire = spelldata.RegisterRanks(spellData.RainOfFire.Trained(), warlock.registerRainOfFireRank)
	// Every trainer rank, for downranking, with rank 9 last. Rank 10 comes from the Grimoire of Shadow Bolt X
	// book and is not registered.
	warlock.ShadowBolt = spelldata.RegisterRanks(spellData.ShadowBolt.Trained(), warlock.registerShadowBoltRank)
	// Every trainer rank, for downranking, with rank 6 last.
	warlock.SearingPain = spelldata.RegisterRanks(spellData.SearingPain.Trained(), warlock.registerSearingPainRank)

	warlock.registerSoulfire()
	warlock.registerSoulShards()
	shared.RegisterShoot(&warlock.Character)

	warlock.registerSummons()
	warlock.registerBloodPact()

	warlock.registerArmors()

	warlock.PseudoStats.SelfHealingMultiplier = 1.0
}

func (warlock *Warlock) AddRaidBuffs(raidBuffs *proto.RaidBuffs) {

}

func (warlock *Warlock) Reset(sim *core.Simulation) {
}

func (warlock *Warlock) OnEncounterStart(sim *core.Simulation) {}

func NewWarlock(character *core.Character, options *proto.Player, warlockOptions *proto.WarlockOptions, raid *proto.Raid) *Warlock {
	warlock := &Warlock{
		Character: *character,
		Talents:   &proto.WarlockTalents{},
		Options:   warlockOptions,
	}

	warlock.FillTalentsProto(warlock.Talents.ProtoReflect(), options.TalentsString, TalentTreeSizes)

	warlock.resolveSacrifice()

	if raid.Debuffs != nil {
		// The assigned curse replaces the raid's copy of it, which is turned off. Matches GetAssignedCurse.
		switch warlock.Options.CurseOptions {
		case proto.WarlockOptions_NoCurse:
		case proto.WarlockOptions_Recklessness:
			raid.Debuffs.CurseOfRecklessness = false
		case proto.WarlockOptions_Weakness:
			raid.Debuffs.CurseOfWeakness = false
		default:
			raid.Debuffs.CurseOfElements = false
		}
	}

	warlock.EnableManaBar()
	warlock.AddStatDependency(stats.Strength, stats.AttackPower, 1)
	warlock.AddStatDependency(stats.Agility, stats.PhysicalCritPercent, core.CritPerAgiMaxLevel[character.Class])

	warlock.registerPets()

	return warlock
}

// Settles which demon is sacrificed and which is out:
//   - Without Demonic Sacrifice, nothing is sacrificed.
//   - Without Demonic Pact, summoning any demon cancels the effect, so no demon is out.
//   - With it, the demon out may be another. Resummoning the sacrificed one still cancels the effect.
func (warlock *Warlock) resolveSacrifice() {
	options := warlock.Options
	switch {
	case !warlock.Talents.DemonicSacrifice:
		options.SacrificedDemon = proto.WarlockOptions_NoSummon
	case options.SacrificedDemon == proto.WarlockOptions_NoSummon:
	case !warlock.Talents.DemonicPact:
		options.Summon = proto.WarlockOptions_NoSummon
	case options.Summon == options.SacrificedDemon:
		options.SacrificedDemon = proto.WarlockOptions_NoSummon
	}
}

// The number of this warlock's Corruption, Siphon Life and Bane of Agony effects active on the target, the
// effects Soul Siphon's tooltip counts. One rank of each is up at a time, so the count is at most three.
func (warlock *Warlock) AfflictionCount(target *core.Unit) float64 {
	count := 0.0
	for _, spell := range warlock.afflictionDots {
		if spell.Dot(target).IsActive() {
			count++
		}
	}
	return count
}

// Only one Bane per Warlock can be active on any one target, so a Bane landing takes the others off it.
func (warlock *Warlock) deactivateOtherBanes(sim *core.Simulation, bane *core.Spell, target *core.Unit) {
	deactivateOthersOnTarget(sim, warlock.Banes, bane, target)
}

// Only one Curse per Warlock can be active on any one target, so a Curse landing takes the others off it.
func (warlock *Warlock) deactivateOtherCurses(sim *core.Simulation, curse *core.Spell, target *core.Unit) {
	deactivateOthersOnTarget(sim, warlock.Curses, curse, target)
}

// A cast that deals no damage of its own: onLand runs where it lands, before the outcome is dealt.
func landMagic(onLand core.ApplySpellResults) core.ApplySpellResults {
	return func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcOutcome(sim, target, spell.OutcomeMagicHitNoHitCounter)
		if result.Landed() {
			onLand(sim, target, spell)
		}
		spell.DealOutcome(sim, result)
	}
}

// Takes every spell in the provided group off of the target, except the landing spell and its other ranks, which its
// dot's rank group settles: a higher rank stays up and a lower one's dot stays off.
func deactivateOthersOnTarget(sim *core.Simulation, group []*core.Spell, landing *core.Spell, target *core.Unit) {
	for _, other := range group {
		if other == landing || (other.ClassSpellMask != 0 && other.ClassSpellMask == landing.ClassSpellMask) {
			continue
		}
		if dot := other.Dot(target); dot != nil {
			dot.Deactivate(sim)
		}
		for _, auras := range other.RelatedAuraArrays {
			if aura := auras.Get(target); aura != nil {
				aura.Deactivate(sim)
			}
		}
	}
}

// Slots in a target's per-caster damage multipliers, one per warlock debuff. Each needs its own slot so one
// debuff's expiry cannot clear another's, and every caller passes DDBC_Total so the slice is sized alike.
const (
	DDBC_ShadowVulnerability int = iota
	DDBC_Total
)

// Scales a result already calculated and keeps its threat in step with the damage, which the calculation
// set from the damage before the scaling.
//
// Landed warlock dots tested hit once, when applied, so a tick rolls only the crit the spell's Periodic
// Can Crit allows (EV-0084). Area effects that tick, Hellfire
// and Rain of Fire, roll hit on every tick.
func scaleResult(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, multiplier float64) {
	result.Damage *= multiplier
	result.Threat = spell.ThreatFromDamage(sim, result.Outcome, result.Damage, spell.Unit.AttackTables[result.Target.UnitIndex])
}

// Combines the class flags of several spells into one set, for filters the data doesn't name the spells for.
func combineClassFlags(flags ...core.ClassFlags) core.ClassFlags {
	var combined core.ClassFlags
	for _, f := range flags {
		if combined.Family != 0 && f.Family != combined.Family {
			panic("combineClassFlags: spells from different families")
		}
		combined.Family = f.Family
		for i := range combined.Mask {
			combined.Mask[i] |= f.Mask[i]
		}
	}
	return combined
}

// Agent is a generic way to access underlying warlock on any of the agents.
type WarlockAgent interface {
	GetWarlock() *Warlock
}

const (
	WarlockSpellFlagNone    int64 = 0
	WarlockSpellConflagrate int64 = 1 << iota
	WarlockSpellShadowBolt
	WarlockSpellImmolate
	WarlockSpellIncinerate
	WarlockSpellSoulFire
	WarlockSpellShadowBurn
	WarlockSpellLifeTap
	WarlockSpellCorruption
	WarlockSpellCurseOfElements
	WarlockSpellBaneOfAgony
	WarlockSpellBaneOfDoom
	WarlockSpellDrainLife
	WarlockSpellHellfire
	WarlockSpellSearingPain
	WarlockSpellImpFireBolt
	WarlockSpellSuccubusLashOfPain
	WarlockSpellRainOfFire
	WarlockSpellCurseOfRecklessness
	WarlockSpellCurseOfWeakness
	WarlockSpellSiphonLife
	WarlockSpellWrack
	WarlockSpellDrainSoul
	WarlockSpellDeathCoil
	WarlockSpellSummonDemon
	WarlockSpellAll int64 = 1<<iota - 1
)
