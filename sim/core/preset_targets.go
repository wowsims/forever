package core

import (
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/stats"
	googleProto "google.golang.org/protobuf/proto"
)

type TargetAI interface {
	Initialize(*Target, *proto.Target)
	Reset(*Simulation)
	ExecuteCustomRotation(*Simulation)
}

// The times a preset target's AI spawns and despawns it, read by Target.NextActiveAt and Target.DiesAt.
type TargetSchedule interface {
	NextActiveAt(*Simulation) time.Duration // The next spawn while the target is down, NeverExpires for none.
	DiesAt(*Simulation) time.Duration       // The despawn that ends the target's current life, or the life its next spawn starts; NeverExpires for none.
}

func (target *Target) initialize(config *proto.Target) {
	if config == nil {
		return
	}

	if config.SwingSpeed > 0 {
		aaOptions := AutoAttackOptions{
			MainHand: Weapon{
				BaseDamageMin: config.MinBaseDamage,
				SwingSpeed:    config.SwingSpeed,
				SpellSchool:   SpellSchoolFromProto(config.SpellSchool),
			},
			AutoSwingMelee: true,
		}
		if config.DualWield {
			aaOptions.OffHand = aaOptions.MainHand
			if !config.DualWieldPenalty {
				target.PseudoStats.DisableDWMissPenalty = true
			}
		}
		target.EnableAutoAttacks(target, aaOptions)
	}

	if target.AI != nil {
		target.AI.Initialize(target, config)

		target.rotationAction = &PendingAction{
			Priority: ActionPriorityGCD,
			OnAction: func(sim *Simulation) {
				target.Rotation.DoNextAction(sim)
			},
		}
	}
}

// Empty Agent interface functions.
func (target *Target) AddRaidBuffs(_ *proto.RaidBuffs)   {}
func (target *Target) AddPartyBuffs(_ *proto.PartyBuffs) {}
func (target *Target) ApplyTalents()                     {}
func (target *Target) GetCharacter() *Character          { return nil }
func (target *Target) Initialize()                       {}
func (target *Target) OnEncounterStart(_ *Simulation)    {}

func (target *Target) ExecuteCustomRotation(sim *Simulation) {
	if (target.AI != nil) && target.IsEnabled() {
		target.AI.ExecuteCustomRotation(sim)
	}
}

type AIFactory func() TargetAI

// The creature mods of an ExpectedStatMod row, or the product of the rows a content's tuning lists.
type ExpectedStatMod struct {
	CreatureMeleeDamageMod float64 // CreatureAutoAttackDPSMod in the game files.
	CreatureSpellDamageMod float64
	CreatureArmorMod       float64
}

// The ExpectedStatMod row each creature class takes its mods from (EV-0303).
var UnitClassExpectedStatMods = map[proto.Class]int32{
	proto.Class_ClassWarrior: 4,
	proto.Class_ClassPaladin: 2,
}

// ExpectedStat's armor at the level times the class's armor mod, rounded down (EV-0303). An unset class is a
// warrior.
func CreatureArmor(level int32, class proto.Class) float64 {
	if class == proto.Class_ClassUnknown {
		class = proto.Class_ClassWarrior
	}
	return math.Floor(CreatureStatsByLevel[level].Armor * ExpectedStatMods[UnitClassExpectedStatMods[class]].CreatureArmorMod)
}

type PresetTarget struct {
	// String in folder-structure format identifying a category for this unit, e.g. "Black Temple/Bosses".
	PathPrefix string

	Config *proto.Target // The min base damage and attack power before the content's creature melee mod.

	MapDifficulty   int32 // The MapDifficulty whose ExpectedStatMod rows tune the target, 0 for none.
	ExpectedStatMod int32 // The ExpectedStatMod row that tunes the target when its map's difficulty names none, 0 for none.

	AI AIFactory
}

func (pt PresetTarget) Path() string {
	return pt.PathPrefix + "/" + pt.Config.Name
}

// The mods of the target's content, false when it names none or the tables lack its row.
func (pt PresetTarget) Tuning() (ExpectedStatMod, bool) {
	if pt.MapDifficulty != 0 {
		mod, ok := MapDifficultyExpectedStatMods[pt.MapDifficulty]
		return mod, ok
	}
	mod, ok := ExpectedStatMods[pt.ExpectedStatMod]
	return mod, ok
}

// A copy of the config with the min base damage and attack power times the content's creature melee mod, which it
// carries for the swing's attack power share.
func (pt PresetTarget) TunedConfig() *proto.Target {
	target := googleProto.Clone(pt.Config).(*proto.Target)
	mod, ok := pt.Tuning()
	if !ok {
		return target
	}
	// To the cent, so the database and the UI read 337.47 and not 337.46999999999997.
	tune := func(value float64) float64 { return math.Round(value*mod.CreatureMeleeDamageMod*100) / 100 }
	target.Stats[stats.AttackPower] = tune(target.Stats[stats.AttackPower])
	target.MinBaseDamage = tune(target.MinBaseDamage)
	target.CreatureMeleeDamageMod = mod.CreatureMeleeDamageMod
	return target
}

func (pt PresetTarget) ToProto() *proto.PresetTarget {
	return &proto.PresetTarget{
		Path:   pt.Path(),
		Target: pt.TunedConfig(),
	}
}

var presetTargets []*PresetTarget
var PresetEncounters []*proto.PresetEncounter

func AddPresetTarget(newPreset *PresetTarget) {
	for _, preset := range presetTargets {
		if preset.Path() == newPreset.Path() {
			log.Fatalf("Preset Target with path %s already added!", newPreset.Path())
		}
	}
	presetTargets = append(presetTargets, newPreset)
}

func GetPresetTargetWithPath(path string) *PresetTarget {
	for _, preset := range presetTargets {
		if preset.Path() == path {
			return preset
		}
	}
	return nil
}

func GetPresetTargetWithID(id int32) *PresetTarget {
	for _, preset := range presetTargets {
		if preset.Config.Id == id {
			return preset
		}
	}
	return nil
}

// The plan, when not nil, becomes the preset encounter's plan.
func AddPresetEncounter(name string, targetPaths []string, plan *proto.EncounterPlan) *proto.PresetEncounter {
	if len(targetPaths) == 0 {
		log.Fatalf("Encounter must have targets!")
	}

	var path string
	targetProtos := make([]*proto.PresetTarget, len(targetPaths))

	for i, targetPath := range targetPaths {
		presetTarget := GetPresetTargetWithPath(targetPath)
		if presetTarget == nil {
			log.Fatalf("No preset target with path: %s", targetPath)
		}
		targetProtos[i] = presetTarget.ToProto()

		if i == 0 {
			path = presetTarget.PathPrefix + "/" + name
		}
	}

	for _, preset := range PresetEncounters {
		if preset.Path == path {
			log.Fatalf("Preset Encounter with path %s already added!", path)
		}
	}

	preset := &proto.PresetEncounter{
		Path:    path,
		Targets: targetProtos,
		Plan:    plan,
	}
	PresetEncounters = append(PresetEncounters, preset)
	return preset
}

// Takes ExpectedStatMod tables read after the sim was built and rebuilds every preset encounter's targets from them.
// The error names each preset whose tuning the tables lack.
func RetunePresets(mods map[int32]ExpectedStatMod, mapDifficultyMods map[int32]ExpectedStatMod) error {
	ExpectedStatMods, MapDifficultyExpectedStatMods = mods, mapDifficultyMods
	for _, encounter := range PresetEncounters {
		for _, target := range encounter.Targets {
			target.Target = GetPresetTargetWithPath(target.Path).TunedConfig()
		}
	}
	var untuned []string
	for _, preset := range presetTargets {
		if _, ok := preset.Tuning(); !ok && (preset.MapDifficulty != 0 || preset.ExpectedStatMod != 0) {
			untuned = append(untuned, preset.Path())
		}
	}
	if len(untuned) > 0 {
		return fmt.Errorf("no ExpectedStatMod rows for the presets %s", strings.Join(untuned, ", "))
	}
	return nil
}
