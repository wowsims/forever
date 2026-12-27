package hunter

import (
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

var TalentTreeSizes = [3]int{16, 16, 18}

var autoShotRank = spellData.AutoShot.Highest()

// Normalised shot bonus in EV-0068.
// TODO: In-game testing required: whether the 9 is flat or grows with ranged attack power, and whether Sniper Shot,
// which no log has shown, takes it too.
const normalizedShotBonus = 9

type Hunter struct {
	core.Character

	Talents *proto.HunterTalents
	Options *proto.HunterOptions

	Pet      *HunterPet
	Hawks    []*HawkPet
	nextHawk int // The hawk the next Summon Hawk sends.

	// The weave window of the last Auto Shot: whether it is rolled yet, for which Auto Shot, and whether it is taken.
	weaveRolled   bool
	weaveRolledAt time.Duration
	weaveTaken    bool

	trap *core.PendingAction // The checks of the trap placed last, nil before the first.

	RapidFire         *core.Spell
	RaptorStrike      *core.Spell
	raptorStrikeQueue *core.Aura

	AspectOfTheBeastAura *core.Aura
	MongooseBiteAura     *core.Aura

	rapidRecuperationAura  *core.Aura
	rapidRecuperationShare float64 // The share of regeneration while casting the aura grants, set by what granted it.
	rapidRecuperationSpend float64 // The share using Rapid Killing grants.
}

func (hunter *Hunter) GetCharacter() *core.Character {
	return &hunter.Character
}

func (hunter *Hunter) GetHunter() *Hunter {
	return hunter
}

func RegisterHunter() {
	core.RegisterAgentFactory(
		proto.Player_Hunter{},
		proto.Spec_SpecHunter,
		func(character *core.Character, options *proto.Player, raid *proto.Raid) core.Agent {
			return NewHunter(character, options, options.GetHunter().Options.ClassOptions, raid)
		},
		func(player *proto.Player, spec any) {
			playerSpec, ok := spec.(*proto.Player_Hunter)
			if !ok {
				panic("Invalid spec value for Hunter!")
			}
			player.Spec = playerSpec
		},
	)
}

func NewHunter(character *core.Character, options *proto.Player, hunterOptions *proto.HunterOptions, raid *proto.Raid) *Hunter {
	hunter := &Hunter{
		Character: *character,
		Talents:   &proto.HunterTalents{},
		Options:   hunterOptions,
	}

	hunter.FillTalentsProto(hunter.Talents.ProtoReflect(), options.TalentsString, TalentTreeSizes)

	// The hunter casts its own mark, so a raid's permanent one would credit it before the cast.
	if raid.Debuffs != nil {
		raid.Debuffs.HuntersMark = false
	}

	hunter.PseudoStats.CanParry = true

	hunter.EnableManaBar()

	// Arrows and bullets fit any ranged weapon here.
	ammo, ok := arrows[hunterOptions.Ammo.String()]
	if !ok {
		ammo = bullets[hunterOptions.Ammo.String()]
	}
	hunter.PseudoStats.BonusRangedDps += ammo.DPS
	hunter.PseudoStats.RangedSpeedMultiplier *= core.SymmetricMultiplierFromPercent(quivers[hunterOptions.QuiverBonus.String()].Haste)

	hunter.EnableAutoAttacks(hunter, core.AutoAttackOptions{
		Ranged:          hunter.WeaponFromRanged(),
		MainHand:        hunter.WeaponFromMainHand(),
		OffHand:         hunter.WeaponFromOffHand(),
		ReplaceMHSwing:  hunter.TryRaptorStrike,
		AutoSwingRanged: true,
		AutoSwingMelee:  true,
	})

	// Auto Shot is spell 75. Its class flags put the auto inside the talents that name it.
	rangedConfig := hunter.AutoAttacks.RangedConfig()
	rangedConfig.MinRange = core.MinRangedRange // the spell's 8 yd, counted from both units' reach
	rangedConfig.MaxRange = float64(autoShotRank.MaxRange)
	rangedConfig.MissileSpeed = float64(autoShotRank.Speed)
	rangedConfig.ClassFlags = autoShotRank.ClassFlags
	rangedConfig.CastRequirement = autoShotRank.CastRequirement()

	hunter.AddStatDependency(stats.Strength, stats.AttackPower, 1)
	hunter.AddStatDependency(stats.Agility, stats.AttackPower, 1)
	hunter.AddStatDependency(stats.Agility, stats.RangedAttackPower, 2)
	hunter.AddStatDependency(stats.Agility, stats.PhysicalCritPercent, core.CritPerAgiMaxLevel[hunter.Class])

	hunter.Pet = hunter.NewHunterPet()
	hunter.Hawks = hunter.newHawks()

	return hunter
}

func (hunter *Hunter) Initialize() {
	hunter.registerAimedShot()
	hunter.registerArcaneShot()
	hunter.registerMultiShot()
	hunter.registerVolley()
	hunter.registerSerpentSting()
	hunter.registerTraps()
	hunter.registerScorpidSting()
	hunter.registerRaptorStrike()
	hunter.registerWingClip()
	hunter.registerMongooseBite()
	hunter.registerRapidFire()
	hunter.registerAspects()
	if berserking := hunter.GetAura("Berserking"); berserking != nil {
		hunter.speedPetFocusWith(berserking, 1.1)
	}
	hunter.registerHuntersMark()
	hunter.addPvpGloves()
}

// A ranged cast shortens with ranged haste. Core's cast path applies spell haste, which the physical
// school's IgnoreHaste turns off, so the ranged multiplier is read here instead.
func (hunter *Hunter) hasteRangedCast(config *core.SpellConfig) {
	config.Cast.CastTime = func(spell *core.Spell) time.Duration {
		return hunter.ApplyRangedSpeed(spell.DefaultCast.CastTime)
	}
	config.Cast.ModifyCast = func(sim *core.Simulation, spell *core.Spell, cast *core.Cast, _ *core.Unit) {
		cast.CastTime = spell.CastTime()
	}
}

func (hunter *Hunter) stingTag() string {
	return "Sting-" + hunter.Label
}

// One sting per hunter on a target: applying either sting drops the hunter's other one. Two ranks of Serpent Sting
// are the dot's rank group's to settle, which keeps the higher.
func dropOtherSting(sim *core.Simulation, sting *core.Aura) {
	active := sting.Unit.GetActiveAuraWithTag(sting.Tag)
	if active == nil || active == sting || (isSerpentSting(active) && isSerpentSting(sting)) {
		return
	}
	active.Deactivate(sim)
}

func isSerpentSting(aura *core.Aura) bool {
	isRank := false
	spellData.SerpentSting.Each(func(_ int32, rank *spelldata.Spell) {
		isRank = isRank || rank.ID == aura.ActionID.SpellID
	})
	return isRank
}

func (hunter *Hunter) AddRaidBuffs(raidBuffs *proto.RaidBuffs) {
	if hunter.Talents.TrueshotAura {
		raidBuffs.TrueshotAura = true
	}
}

func (hunter *Hunter) AddPartyBuffs(_ *proto.PartyBuffs) {
}

func (hunter *Hunter) Reset(_ *core.Simulation) {
	hunter.nextHawk = 0
	hunter.weaveRolled = false
}

// Whether the hunter takes the weave window its last Auto Shot opened: rolled at the first ask after each Auto Shot,
// so a window missed stays missed until the next Auto Shot.
func (hunter *Hunter) weaveWindowTaken(sim *core.Simulation) bool {
	missed := hunter.Options.GetMissedWeaves()
	if missed <= 0 {
		return true
	}
	if last := hunter.AutoAttacks.PreviousRangedAttack(); !hunter.weaveRolled || last != hunter.weaveRolledAt {
		hunter.weaveRolled, hunter.weaveRolledAt = true, last
		hunter.weaveTaken = !sim.Proc(missed, "Missed Weave")
	}
	return hunter.weaveTaken
}

func (hunter *Hunter) OnEncounterStart(sim *core.Simulation) {
}

// Agent is a generic way to access underlying hunter on any of the agents.
type HunterAgent interface {
	GetHunter() *Hunter
}
