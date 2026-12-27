package core

import (
	"time"

	"github.com/wowsims/forever/sim/core/proto"
)

const CharacterLevel = 60
const MinIlvl = 60
const MaxIlvl = 600

const GCDMin = time.Second * 1
const GCDDefault = time.Millisecond * 1500
const BossGCD = time.Millisecond * 1620
const MaxSpellQueueWindow = time.Millisecond * 400
const SpellBatchWindow = time.Millisecond * 10
const PetUpdateInterval = time.Millisecond * 5250
const SpellPushbackFirst = time.Second           // How far the first hit that pushes a hardcast back moves it (EV-0240).
const SpellPushbackStep = time.Millisecond * 200 // Each later hit moves it this much less, down to this much (EV-0240).

// A ranged auto's windup before ranged haste is applied.
const RangedSwingWindup = time.Millisecond * 500

const MaxMeleeRange = 5.0 // in yards

// Where Charge and Intercept stop, and a melee unit that runs after its target.
const ChargeYards = MaxMeleeRange - 0.5

// The yards a bow, gun or crossbow cannot fire inside, in the sim's distance, where melee range is
// 5 yd. The game counts a shot's 8 yd minimum from both units' combat reach, and melee range is
// both reaches plus 4/3 yd, so the deadzone past melee range is 8 - 4/3 yd whatever the target's
// size, once the two reaches sum to 5 - 4/3 yd or more, as every boss's do with a player's 1.5.
const MinRangedRange = MaxMeleeRange + 8.0 - 4.0/3.0

// The points a health curve holds.
const MaxHealthKnots = 16

// The occurrences of one repeating event of an encounter plan per iteration. A repeat until the fight ends stops there.
const MaxPlanOccurrences = 1000

// The targets one add wave of a plan allocates. A wave with more adds is skipped.
const MaxPlanWaveTargets = 64

// A plan's boss abilities carry this plus their index as their spells' tag, which no spell id reaches, so an extra
// attack's tag names no spell.
const PlanBossAbilityTag int32 = 2_000_000

const DefaultAttackPowerPerDPS = 14.0

const ArmorPenPerPercentArmor = 5.92
const MissDodgeParryBlockCritChancePerDefense = 0.04
const DefenseRatingPerAvoidancePercent = DefenseRatingPerDefenseLevel / MissDodgeParryBlockCritChancePerDefense

// Per point of attack power, a creature's swing gains this share of its minimum base damage before the content's
// creature melee mod (EV-0287).
const CreatureAutoAttackAPCoefficient = 0.00143

// The share an enemy with no creature melee mod takes: CreatureAutoAttackAPCoefficient over a mod of 1.40 (EV-0287).
const EnemyAutoAttackAPCoefficient = 0.00102

// IDs for items used in core
// const ()

type Hand bool

const MainHand Hand = true
const OffHand Hand = false

const CombatTableCoverageCap = 1.024 // 102.4% chance to avoid an attack

const NumItemSlots = proto.ItemSlot_ItemSlotRanged + 1

func TrinketSlots() []proto.ItemSlot {
	return []proto.ItemSlot{proto.ItemSlot_ItemSlotTrinket1, proto.ItemSlot_ItemSlotTrinket2}
}

func AllWeaponSlots() []proto.ItemSlot {
	return []proto.ItemSlot{proto.ItemSlot_ItemSlotMainHand, proto.ItemSlot_ItemSlotOffHand, proto.ItemSlot_ItemSlotRanged}
}

func AllMeleeWeaponSlots() []proto.ItemSlot {
	return []proto.ItemSlot{proto.ItemSlot_ItemSlotMainHand, proto.ItemSlot_ItemSlotOffHand}
}

//go:generate stringer -type=DefenseType

// Which hit table a spell rolls on and which crit multiplier it takes. Values match the
// DefenseType column of the game files' SpellCategories table, so a spell's value is looked up
// there rather than inferred from its school: Thunder Clap is Physical but rolls as Magic.
type DefenseType byte

const (
	DefenseTypeNone DefenseType = iota
	DefenseTypeMagic
	DefenseTypeMelee
	DefenseTypeRanged

	DefenseTypeLen
)
