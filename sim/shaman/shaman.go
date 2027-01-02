package shaman

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

var TalentTreeSizes = [3]int{16, 18, 16}

const (
	SpellFlagShamanSpell = core.SpellFlagAgentReserved1
	SpellFlagShock       = core.SpellFlagAgentReserved2
	SpellFlagInstant     = core.SpellFlagAgentReserved3
	SpellFlagFocusable   = core.SpellFlagAgentReserved4
)

func NewShaman(character *core.Character, talents string, selfBuffs SelfBuffs) *Shaman {
	shaman := &Shaman{
		Character: *character,
		Talents:   &proto.ShamanTalents{},
		Totems:    &proto.ShamanTotems{},
		SelfBuffs: selfBuffs,
	}

	shaman.FillTalentsProto(shaman.Talents.ProtoReflect(), talents, TalentTreeSizes)

	// Add Shaman stat dependencies
	shaman.AddStatDependency(stats.Agility, stats.PhysicalCritPercent, core.CritPerAgiMaxLevel[shaman.Class])
	shaman.EnableManaBarWithModifier()

	shaman.AddStatDependency(stats.Strength, stats.AttackPower, 2.0)

	shaman.windfuryWeaponMultiplier = 1
	shaman.rockbiterWeaponMultiplier = 1
	shaman.chainLightningJumpMultiplier = 1

	return shaman
}

// Which buffs this shaman is using.
type SelfBuffs struct {
	ShieldProcrate float64
	ImbueMH        proto.ShamanImbue
	ImbueMHSwap    proto.ShamanImbue
}

// Indexes into NextTotemDrops for self buffs
const (
	AirTotem int = iota
	EarthTotem
	FireTotem
	WaterTotem
)

// Shaman represents a shaman character.
type Shaman struct {
	core.Character

	// Elemental Weapons' share of the imbues' attack power, and the threat Spirit Weapons adds to
	// Rockbiter Weapon's effect 2.
	windfuryWeaponMultiplier     float64
	rockbiterWeaponMultiplier    float64
	spiritWeaponsRockbiterThreat float64

	chainLightningJumpMultiplier float64    // Scales the share of the damage each Chain Lightning jump keeps.
	earthshattererAura           *core.Aura // The Earthshatterer's 8pc, which Lightning Shield's mana per 5 sec follows.
	maelstromWeaponAura          *core.Aura // Its stacks decide whether a Lightning Bolt keeps Clearcasting.
	maelstromReadyAura           *core.Aura // Up while a Chain Lightning keeps Clearcasting.

	// The equipped main hand and the swap set's, which the imbue options name.
	mainHandID     int32
	swapMainHandID int32

	// The imbue on each of those main hands as the sim runs.
	imbues        [2]proto.ShamanImbue
	imbueAuras    [proto.ShamanImbue_RockbiterWeapon + 1]*core.Aura // Active while the main hand in use carries that imbue.
	onImbueChange []func(sim *core.Simulation)

	Talents   *proto.ShamanTalents
	SelfBuffs SelfBuffs

	Totems *proto.ShamanTotems

	// The expiration time of each totem (earth, air, fire, water).
	TotemExpirations [4]time.Duration

	Stormstrike *core.Spell
	riptides    []riptideRank

	LightningShield     *core.Spell
	LightningShieldAura *core.Aura
	WaterShieldAura     *core.Aura
	// Spends a charge of the shield that is up the way a hit taken does, for the shield proc rate option.
	ShieldSelfProc func(sim *core.Simulation)

	EarthShock []*core.Spell // One per rank, lowest first.
	FlameShock []*core.Spell
	FrostShock []*core.Spell

	StormstrikeDebuffAuras core.AuraArray

	MagmaTotem   *core.Spell
	SearingTotem *core.Spell
	FireNova     *core.Spell

	WindfuryTotem    *core.Spell
	FlametongueTotem *core.Spell
	// Always nil: its registrar is commented out in totems.go, upstream of the fork.
	HealingStreamTotem *core.Spell

	// The cast that stood the totem in each element's slot, indexed like TotemExpirations. Its aura is RelatedSelfBuff.
	TotemSpells [4]*core.Spell

	fireTotemAreas []*core.Spell // The hits around the active fire totem, Magma Totem's and Fire Nova's, laid where the shaman drops it.
}

// Implemented by each Shaman spec.
type ShamanAgent interface {
	core.Agent

	// The Shaman controlled by this Agent.
	GetShaman() *Shaman
}

func (shaman *Shaman) GetCharacter() *core.Character {
	return &shaman.Character
}

func (shaman *Shaman) GetShaman() *Shaman {
	return shaman
}

func (shaman *Shaman) AddRaidBuffs(raidBuffs *proto.RaidBuffs) {
}

// The shocks, Lightning Bolt, Chain Lightning, Fire Nova and Magma Totem register every rank: a low rank takes no
// level penalty on its spell power coefficient at level 60 (EV-0246), which Chain Lightning, Fire Nova and Magma Totem
// are taken to share unmeasured. The two totems with a book rank register it beside the trainer's, and the other
// spells their highest rank.
func (shaman *Shaman) Initialize() {
	shaman.registerChainLightningSpell()
	shaman.registerLightningBoltSpell()
	shaman.registerShieldsSpells()
	// Every rank, for downranking, with rank 4 last.
	shaman.MagmaTotem = spelldata.RegisterRanks(spellData.MagmaTotem, shaman.registerMagmaTotemRank)
	shaman.registerSearingTotemSpell()
	shaman.registerFireNovaSpell()
	shaman.registerWindfuryTotemSpell()
	shaman.registerFlametongueTotemSpell()
	shaman.registerFrostResistanceTotemSpell()
	shaman.registerStrengthOfEarthTotemSpell()
	shaman.registerGraceOfAirTotemSpell()
	shaman.registerManaSpringTotemSpell()
	shaman.registerHealingStreamTotemSpell()
	shaman.registerStoneskinTotemSpell()
	shaman.registerWindwallTotemSpell()
	shaman.registerGroundingTotemSpell()
	shaman.registerTotemicRecallSpell()
	shaman.registerShocks()

	// In Initialize so that the imbues read the multipliers the talents set.
	shaman.registerImbues()
}

func (shaman *Shaman) ApplyTalents() {
	shaman.registerElementalTalents()
	shaman.registerEnhancementTalents()
	shaman.registerRestorationTalents()
}

func (shaman *Shaman) Reset(sim *core.Simulation) {
	shaman.TotemExpirations[FireTotem] = -10 * time.Hour
	shaman.TotemExpirations[AirTotem] = -10 * time.Hour
	shaman.TotemExpirations[EarthTotem] = -10 * time.Hour
	shaman.TotemExpirations[WaterTotem] = -10 * time.Hour

	shaman.imbues = [2]proto.ShamanImbue{shaman.SelfBuffs.ImbueMH, shaman.SelfBuffs.ImbueMHSwap}
	shaman.applyImbues(sim)
}

func (shaman *Shaman) OnEncounterStart(sim *core.Simulation) {
	shaman.startShieldProcPeriodicAction(sim)
}

// The chance is the talent's ranked dummy. The effect's base points, 30, are what the talent's ranks
// replace. Rank fit in EV-0137.
func (shaman *Shaman) GetOverloadChance() float64 {
	return spellData.LightningOverload.FractionAt(shaman.Talents.LightningOverload)
}

const (
	SpellMaskNone             int64 = 0
	SpellMaskFlameShockDirect int64 = 1 << iota
	SpellMaskFlameShockDot
	SpellMaskLightningBolt
	SpellMaskLightningBoltOverload
	SpellMaskChainLightning
	SpellMaskChainLightningOverload
	SpellMaskEarthShock
	SpellMaskLightningShield
	SpellMaskMagmaTotem
	SpellMaskSearingTotem
	SpellMaskFireNova
	SpellMaskStormstrike
	SpellMaskEarthShield
	SpellMaskFrostShock
	SpellMaskFlametongueWeapon
	SpellMaskFrostbrandWeapon
	SpellMaskLightningMastery
	SpellMaskShamanisticRage
	SpellMaskBasicTotem

	SpellMaskFlameShock = SpellMaskFlameShockDirect | SpellMaskFlameShockDot
	SpellMaskFire       = SpellMaskFlameShock
	SpellMaskNature     = SpellMaskLightningBolt | SpellMaskLightningBoltOverload | SpellMaskChainLightning | SpellMaskChainLightningOverload | SpellMaskEarthShock
	SpellMaskFrost      = SpellMaskFrostShock
	SpellMaskOverload   = SpellMaskLightningBoltOverload | SpellMaskChainLightningOverload
	SpellMaskShock      = SpellMaskFlameShock | SpellMaskEarthShock | SpellMaskFrostShock
	SpellMaskFireTotem  = SpellMaskMagmaTotem | SpellMaskSearingTotem
	SpellMaskTotem      = SpellMaskFireTotem | SpellMaskBasicTotem
)

func (shaman *Shaman) healConfig(row *spelldata.Spell) core.SpellConfig {
	config := spelldata.SpellConfig(&shaman.Unit, row, spelldata.Magic(core.ProcMaskSpellHealing))
	config.ExtraCastCondition = func(_ *core.Simulation, target *core.Unit) bool {
		return target != nil && target.Type != core.EnemyUnit
	}
	return config
}

func (shaman *Shaman) directHealSpellConfig(row *spelldata.Spell) core.SpellConfig {
	heal := row.HealEffect()
	config := shaman.healConfig(row)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealHealing(sim, target, heal.Average(), spell.OutcomeHealingCrit)
	}
	return config
}
