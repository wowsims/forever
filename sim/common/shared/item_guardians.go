package shared

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
)

// A creature an item or a set bonus summons as a guardian, as the logs measure it. The game files hold no creature
// row, only the summon's, so the creature's health, armor, swing and spells are stated as shares of the creature
// numbers for its level, or as a flat swing where the logs read one.
type GuardianCreature struct {
	Name   string         // The pet's name; with more than one up at once, numbered.
	Level  int32          // The creature's own level when it does not take its owner's; 0 takes the owner's.
	Health float64        // Share of the creature health, unless the summon states it (HealthSummonProperties).
	Armor  float64        // Share of the creature armor.
	Swing  GuardianSwing  // A zero Speed: the guardian never swings.
	Casts  []GuardianCast // The spells the guardian casts between swings, each on its own timer.
}

// A physical swing whose normal hit before armor is Share of Speed seconds of the creature dps plus Damage, Variance
// either side.
type GuardianSwing struct {
	Share    float64
	Damage   float64
	Speed    float64
	Variance float64
	Glance   *GuardianGlance // Glancing blows as the logs read them, in place of the attack table's; nil keeps the table's.
}

// Glancing blows that follow the target's level: a chance of 2% for each point of defense, 5 a level, the target has
// over Skill, and a glancing blow's share of a hit drawn uniformly from the range Damage gives for the target's level.
type GuardianGlance struct {
	Skill  float64
	Damage map[int32][2]float64
}

func (glance *GuardianGlance) damage(level int32) [2]float64 {
	levels := slices.Sorted(maps.Keys(glance.Damage))
	pick := levels[0]
	for _, listed := range levels {
		if listed <= level {
			pick = listed
		}
	}
	return glance.Damage[pick]
}

// A spell the guardian casts, on its target or on itself: the first a uniform wait of FirstMin to FirstMax after the
// summon, each next one a uniform wait of WaitMin to WaitMax after the last one's cast end, or none with a zero
// WaitMax. A hardcast holds the swing. The wait is drawn as the cast ends, before the cast's own rolls, and a cast that
// fails to start waits a fresh draw from then.
type GuardianCast struct {
	FirstMin, FirstMax    time.Duration
	WaitMin, WaitMax      time.Duration
	FirstLabel, WaitLabel string
	Config                func(guardian *Guardian) core.SpellConfig
}

type Guardian struct {
	core.Pet

	summon   *spelldata.Spell
	creature GuardianCreature
	casts    []*guardianCast
	walkEnd  time.Duration
}

type guardianCast struct {
	GuardianCast
	spell  *core.Spell
	nextAt time.Duration
}

// Builds the guardians an item summons with the item's owner: as many as the summon brings at once.
// Where more can be up than one summon brings, each piece carrying one registers its own under its own name.
func RegisterItemGuardian(itemID int32, summon *spelldata.Spell, creature GuardianCreature) {
	count := summonCount(summon)
	builders := make([]func(owner *core.Character) core.PetAgent, count)
	for i := range builders {
		name := creature.Name
		if count > 1 {
			name = fmt.Sprintf("%s %d", creature.Name, i+1)
		}
		builders[i] = func(owner *core.Character) core.PetAgent {
			return newGuardian(owner, name, summon, creature)
		}
	}
	core.NewItemPet(itemID, builders...)
}

// A use item whose spell summons a guardian. The item keeps only its stats until the creature is measured.
// The use's buff on the wearer lasts as long as the summon, so Multiple CD Usages can time the use.
func NewGuardianOnUse(itemID int32, summonID int32, creatures map[int32]GuardianCreature) {
	summon := spelldata.MustFind(summonID)
	creature, measured := creatures[summon.SummonEffect().Misc]
	if !measured {
		return
	}
	RegisterItemGuardian(itemID, summon, creature)
	registerSpellDataOnUse(itemID, core.CooldownTypeDPS, func(character *core.Character, row *spelldata.Spell) core.SpellConfig {
		guardians := Guardians(character, summon)
		// Barov Peasant Caller's two summons share a name.
		buff := character.RegisterAura(spelldata.AuraConfig(summon, spelldata.Label(fmt.Sprintf("%s (%d)", summon.Name, summon.ID))))
		config := spelldata.SpellConfig(&character.Unit, row, castBy(false))
		config.ProcMask = core.ProcMaskEmpty
		config.RelatedSelfBuff = buff
		config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			SummonGuardians(sim, guardians, character.CurrentTarget)
			buff.Activate(sim)
		}
		return config
	})
}

// How many creatures one cast of the summon puts up: its base points, one where it states none or they are the
// creature's health.
func summonCount(summon *spelldata.Spell) int {
	if statesHealth(summon) {
		return 1
	}
	return max(1, int(summon.SummonEffect().BasePoints))
}

func statesHealth(summon *spelldata.Spell) bool {
	return slices.Contains(spelldata.HealthSummonProperties, summon.SummonEffect().Misc2)
}

// The spots beside the caster a summon can put its creature on.
var casterSummonSpots = []dbcenums.ImplicitTarget{
	dbcenums.TARGET_DEST_CASTER, dbcenums.TARGET_DEST_CASTER_SUMMON, dbcenums.TARGET_DEST_CASTER_UNK_36,
	dbcenums.TARGET_DEST_CASTER_FRONT_RIGHT, dbcenums.TARGET_DEST_CASTER_BACK_RIGHT, dbcenums.TARGET_DEST_CASTER_BACK_LEFT,
	dbcenums.TARGET_DEST_CASTER_FRONT_LEFT, dbcenums.TARGET_DEST_CASTER_FRONT, dbcenums.TARGET_DEST_CASTER_BACK,
	dbcenums.TARGET_DEST_CASTER_RIGHT, dbcenums.TARGET_DEST_CASTER_LEFT, dbcenums.TARGET_DEST_CASTER_RANDOM,
	dbcenums.TARGET_DEST_CASTER_RADIUS,
}

// A summon appears where its spell puts it (R-0055).
func summonsBesideCaster(summon *spelldata.Spell) bool {
	return slices.Contains(casterSummonSpots, summon.SummonEffect().Target[0])
}

func newGuardian(owner *core.Character, name string, summon *spelldata.Spell, creature GuardianCreature) *Guardian {
	level := cmp.Or(creature.Level, core.CharacterLevel)
	values, listed := core.CreatureStatsByLevel[level]
	if !listed {
		panic(fmt.Sprintf("%s: the game files hold no creature values for level %d", creature.Name, level))
	}
	health := creature.Health * values.Health
	if statesHealth(summon) {
		health = summon.SummonEffect().BasePoints
	}
	guardian := &Guardian{summon: summon, creature: creature, Pet: core.NewPet(core.PetConfig{
		Name:  name,
		Owner: owner,
		BaseStats: stats.Stats{
			stats.Health: health,
			stats.Armor:  creature.Armor * values.Armor,
		},
		StatInheritance: func(_ stats.Stats) stats.Stats {
			return stats.Stats{}
		},
		IsGuardian:         true,
		StartsInMeleeRange: !summonsBesideCaster(summon),
	})}
	guardian.Level = level
	// A guardian walks in at 7 yd/s: none of Book of the Dead's skeletons reached its target faster than 6.6 (EV-0217).
	guardian.PseudoStats.MovementSpeedMultiplier = 7 / guardian.GetMovementSpeed()
	if swing := creature.Swing; swing.Speed > 0 {
		average := swing.Share*values.AutoAttackDps*swing.Speed + swing.Damage
		guardian.EnableAutoAttacks(guardian, core.AutoAttackOptions{
			MainHand: core.Weapon{
				BaseDamageMin: average * (1 - swing.Variance),
				BaseDamageMax: average * (1 + swing.Variance),
				SwingSpeed:    swing.Speed,
				MaxRange:      core.MaxMeleeRange,
			},
			AutoSwingMelee: true,
		})
	}
	return guardian
}

// The creature numbers for the guardian's level, which its spells scale with.
func (guardian *Guardian) CreatureStats() core.CreatureStats {
	return core.CreatureStatsByLevel[guardian.Level]
}

func (guardian *Guardian) GetPet() *core.Pet { return &guardian.Pet }

func (guardian *Guardian) Reset(_ *core.Simulation) {}

func (guardian *Guardian) OnEncounterStart(_ *core.Simulation) {}

func (guardian *Guardian) Initialize() {
	guardian.Pet.Initialize()
	if glance := guardian.creature.Swing.Glance; glance != nil {
		// The guardian's own glancing blows replace the ones its tables against the enemies are built with.
		guardian.Env.RegisterPostFinalizeEffect(func() {
			for _, target := range guardian.Env.Encounter.AllTargetUnits {
				hand := &guardian.AttackTables[target.UnitIndex].MH
				damage := glance.damage(target.Level)
				hand.BaseGlanceChance = core.Clamp((5*float64(target.Level)-glance.Skill)*0.02, 0, 1)
				hand.GlanceMultiplierMin, hand.GlanceMultiplierMax = damage[0], damage[1]
			}
		})
	}
	for _, c := range guardian.creature.Casts {
		cast := &guardianCast{GuardianCast: c}
		config := cast.Config(guardian)
		applyEffects := config.ApplyEffects
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			cast.nextAt = cast.next(sim)
			applyEffects(sim, target, spell)
		}
		cast.spell = guardian.RegisterSpell(config)
		guardian.casts = append(guardian.casts, cast)
	}
	guardian.OnPetEnable = func(sim *core.Simulation) {
		for _, cast := range guardian.casts {
			cast.nextAt = sim.CurrentTime + time.Duration(sim.RollWithLabel(float64(cast.FirstMin), float64(cast.FirstMax), cast.FirstLabel))
		}
	}
}

func (cast *guardianCast) next(sim *core.Simulation) time.Duration {
	if cast.WaitMax == 0 {
		return core.NeverExpires
	}
	return sim.CurrentTime + time.Duration(sim.RollWithLabel(float64(cast.WaitMin), float64(cast.WaitMax), cast.WaitLabel))
}

// How close the guardian walks: into melee range when it swings, else to its first spell's range.
func (guardian *Guardian) reach() float64 {
	if guardian.creature.Swing.Speed > 0 || len(guardian.casts) == 0 || guardian.casts[0].spell.MaxRange == 0 {
		return core.MaxMeleeRange
	}
	return guardian.casts[0].spell.EffectiveMaxRange()
}

func (guardian *Guardian) dueCast(sim *core.Simulation) *guardianCast {
	for _, cast := range guardian.casts {
		if sim.CurrentTime >= cast.nextAt && cast.spell.InRange(guardian.CurrentTarget) {
			return cast
		}
	}
	return nil
}

// A guardian casts only standing within its range (R-0055). One with no spell only swings, so its rotation
// sleeps for as long as it can be up once it stands in melee range.
func (guardian *Guardian) ExecuteCustomRotation(sim *core.Simulation) {
	due := guardian.dueCast(sim)
	switch reach := guardian.reach(); {
	case due != nil && !guardian.Moving:
		if !due.spell.Cast(sim, guardian.CurrentTarget) {
			due.nextAt = due.next(sim)
			guardian.WaitUntil(sim, guardian.nextCastAt(sim))
		}
	case guardian.Moving:
		guardian.WaitUntil(sim, max(guardian.walkEnd, guardian.WalkEndsAt(), sim.CurrentTime))
	case guardian.DistanceTo(guardian.CurrentTarget) > reach:
		walk := guardian.DistanceTo(guardian.CurrentTarget) - (reach - 1)
		guardian.MoveTo(guardian.CurrentTarget, reach-1, sim)
		guardian.walkEnd = sim.CurrentTime + core.DurationFromSeconds(walk/guardian.GetMovementSpeed())
		guardian.WaitUntil(sim, guardian.walkEnd)
	case len(guardian.casts) == 0:
		guardian.WaitUntil(sim, sim.CurrentTime+guardian.summon.Duration())
	default:
		guardian.WaitUntil(sim, guardian.nextCastAt(sim))
	}
}

func (guardian *Guardian) nextCastAt(sim *core.Simulation) time.Duration {
	next := core.NeverExpires
	for _, cast := range guardian.casts {
		next = min(next, cast.nextAt)
	}
	return max(next, sim.CurrentTime)
}

// A buff the guardian casts on itself, which lands on its owner as well where the spell targets the master.
func GuardianBuff(spellID int32) func(guardian *Guardian) core.SpellConfig {
	return func(guardian *Guardian) core.SpellConfig {
		row := spelldata.MustFind(spellID)
		units := []*core.Character{&guardian.Character}
		if slices.ContainsFunc(row.Effects, func(effect spelldata.Effect) bool {
			return slices.Contains(effect.Target[:], dbcenums.TARGET_UNIT_MASTER)
		}) {
			units = append(units, guardian.Owner)
		}
		auras := make([]*core.Aura, len(units))
		for i, unit := range units {
			auras[i] = unit.RegisterAura(spelldata.AuraConfig(row))
			spelldata.ParseEffects(unit, auras[i], row)
		}
		config := spelldata.SpellConfig(&guardian.Unit, row)
		config.ProcMask = core.ProcMaskEmpty
		config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			for _, aura := range auras {
				aura.Activate(sim)
			}
		}
		return config
	}
}

// The guardians the character owns for a summon, in the order it built them.
func Guardians(character *core.Character, summon *spelldata.Spell) []*Guardian {
	var guardians []*Guardian
	for _, pet := range character.PetAgents {
		if guardian, ok := pet.(*Guardian); ok && guardian.summon.ID == summon.ID {
			guardians = append(guardians, guardian)
		}
	}
	return guardians
}

// Puts up as many guardians as the summon brings against the target for the spell's duration. A summon takes
// the guardians that are not up first, then the first ones.
func SummonGuardians(sim *core.Simulation, guardians []*Guardian, target *core.Unit) {
	if len(guardians) == 0 {
		return
	}
	count := summonCount(guardians[0].summon)
	order := append(core.FilterSlice(guardians, func(g *Guardian) bool { return !g.IsEnabled() }),
		core.FilterSlice(guardians, func(g *Guardian) bool { return g.IsEnabled() })...)
	for _, guardian := range order[:min(count, len(order))] {
		guardian.CurrentTarget = target
		if !guardian.IsEnabled() && summonsBesideCaster(guardian.summon) {
			guardian.Owner.UpdatePosition(sim, false)
			guardian.StandBeside(sim, &guardian.Owner.Unit)
		}
		guardian.EnableWithTimeout(sim, guardian, guardian.summon.Duration())
	}
}
