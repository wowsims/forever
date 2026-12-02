package priest

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/wowsims/forever/sim/common"
	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/simsignals"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/sim/siml"
)

func init() {
	RegisterPriest()
	core.RegisterAgentFactory(
		proto.Player_HealerPriest{},
		proto.Spec_SpecHealerPriest,
		func(character *core.Character, options *proto.Player, _ *proto.Raid) core.Agent {
			return &healingPriest{Priest: New(character, SelfBuffs{}, options.TalentsString)}
		},
		func(player *proto.Player, spec any) {
			player.Spec = spec.(*proto.Player_HealerPriest)
		},
	)
	common.RegisterAllEffects()
}

// A priest with the healing spells, for the healer rules: the healer spec's package imports this one,
// so the tests here cannot build its agent.
type healingPriest struct {
	*Priest
}

func (healer *healingPriest) Initialize() {
	healer.Priest.Initialize()
	healer.Priest.InitializeHealingSpells()
}

// The Disc preset from ui/specs/priest/healer/presets.ts.
const discTalents = "005005031330011531-335020030301"

func newDiscSim(t *testing.T) (*core.Simulation, *Priest) {
	t.Helper()
	player := &proto.Player{
		Name:          "Disc",
		Race:          proto.Race_RaceTroll,
		Class:         proto.Class_ClassPriest,
		Equipment:     &proto.EquipmentSpec{},
		TalentsString: discTalents,
		Rotation:      &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
		Spec: &proto.Player_HealerPriest{
			HealerPriest: &proto.HealerPriest{
				Options: &proto.HealerPriest_Options{ClassOptions: &proto.PriestOptions{}},
			},
		},
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(10),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()

	return sim, sim.Raid.Parties[0].Players[0].(*healingPriest).Priest
}

// The Shadow page's default build, all from defaults.siml: race, professions, spec options, talents, gear, rotation,
// consumables, distance, timings, buffs, debuffs, target dummies and encounter.
var defaultBuild = readDefaultBuild()

var defaultGear = defaultBuild.GearSet

func readDefaultBuild() core.CharacterSuiteConfig {
	f, err := siml.ReadFile("../../ui/specs/priest/dps/defaults.siml")
	if err != nil {
		panic(err)
	}
	settings, player := f.Settings, f.Settings.GetPlayer()
	return core.CharacterSuiteConfig{
		Class:              proto.Class_ClassPriest,
		Race:               player.GetRace(),
		Profession1:        player.GetProfession1(),
		Profession2:        player.GetProfession2(),
		GearSet:            core.GearSetCombo{Label: "default", GearSet: f.Equipment()},
		SpecOptions:        core.SpecOptionsCombo{Label: "Shadow", SpecOptions: player.GetSpec()},
		Talents:            player.GetTalentsString(),
		Rotation:           core.RotationCombo{Label: "default", Rotation: f.Rotation()},
		Encounter:          core.EncounterCombo{Label: "default", Encounter: settings.GetEncounter()},
		StartingDistance:   player.GetDistanceFromTarget(),
		ReactionTimeMs:     player.GetReactionTimeMs(),
		ChannelClipDelayMs: player.GetChannelClipDelayMs(),
		Consumables:        player.GetConsumables(),
		IndividualBuffs:    player.GetBuffs(),
		PartyBuffs:         settings.GetPartyBuffs(),
		RaidBuffs:          settings.GetRaidBuffs(),
		Debuffs:            settings.GetDebuffs(),
		Cooldowns:          player.GetCooldowns(),
		TargetDummies:      settings.GetTargetDummies(),
	}
}

func TestShadowPriest(t *testing.T) {
	config := defaultBuild
	config.OtherRaces = []proto.Race{proto.Race_RaceTroll, proto.Race_RaceUndead, proto.Race_RaceDwarf, proto.Race_RaceNightElf, proto.Race_RaceGnome}
	config.ItemFilter = core.ItemFilter{
		WeaponTypes: []proto.WeaponType{
			proto.WeaponType_WeaponTypeDagger,
			proto.WeaponType_WeaponTypeStaff,
			proto.WeaponType_WeaponTypeMace,
			proto.WeaponType_WeaponTypeOffHand,
		},
		ArmorType: proto.ArmorType_ArmorTypeCloth,
		RangedWeaponTypes: []proto.RangedWeaponType{
			proto.RangedWeaponType_RangedWeaponTypeWand,
		},
		// Blacklist melee enchants that appear on cloth-relevant slots but
		// are never used by casters.
		EnchantBlacklist: []int32{2673, 3225, 3273},
	}
	core.RunTestSuite(t, t.Name(), core.FullCharacterTestSuiteGenerator([]core.CharacterSuiteConfig{config}))
}

// The priest's own Prayer of Fortitude bids in the raid buff's category. Arcane Intellect lifts the
// priest's mana pool above the cast's cost. With the raid buff up, the cast is turned away, and the
// priest's copy, put up anyway as another priest's cast would, adds nothing.
func TestPrayerOfFortitudeCountsOnceWithTheRaidBuff(t *testing.T) {
	rank := spellData.PrayerOfFortitude.Highest()
	rowStamina := rank.EffectN(1).BaseValue()

	newSim := func(t *testing.T, raidBuffs *proto.RaidBuffs) (*core.Simulation, *Priest, *core.Spell) {
		t.Helper()
		player := &proto.Player{
			Name:      "Prayer",
			Race:      proto.Race_RaceTroll,
			Class:     proto.Class_ClassPriest,
			Equipment: defaultGear.GearSet,
			Spec: &proto.Player_DpsPriest{
				DpsPriest: &proto.DpsPriest{
					Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}},
				},
			},
			Rotation: &proto.APLRotation{},
		}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, raidBuffs, &proto.Debuffs{}),
			Encounter:  core.MakeSingleTargetEncounter(0),
			SimOptions: &proto.SimOptions{RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()

		priest := sim.Raid.Parties[0].Players[0].(*Priest)
		spell := priest.GetSpell(core.ActionID{SpellID: rank.ID})
		if spell == nil {
			t.Fatalf("the priest has no %s %d", rank.Name, rank.ID)
		}
		return sim, priest, spell
	}

	t.Run("alone the cast adds the row's stamina for the row's mana", func(t *testing.T) {
		sim, priest, spell := newSim(t, &proto.RaidBuffs{ArcaneIntellect: true})
		stamina, mana := priest.GetStats()[stats.Stamina], priest.CurrentMana()

		if !spell.Cast(sim, &priest.Unit) {
			t.Fatal("the priest could not cast Prayer of Fortitude with nothing in its category")
		}
		if got := priest.GetStats()[stats.Stamina] - stamina; got != rowStamina {
			t.Errorf("the cast added %v stamina, want the game files' %v", got, rowStamina)
		}
		if got := mana - priest.CurrentMana(); got != rank.Cost() {
			t.Errorf("the cast spent %v mana, want the game files' %v", got, rank.Cost())
		}
	})

	t.Run("the raid buff holds the category", func(t *testing.T) {
		sim, priest, spell := newSim(t, &proto.RaidBuffs{PowerWordFortitude: true})
		stamina := priest.GetStats()[stats.Stamina]

		if spell.Cast(sim, &priest.Unit) {
			t.Error("the priest cast Prayer of Fortitude while the raid buff holds its category")
		}
		own := priest.GetAura("Prayer of Fortitude (Player)")
		if own == nil {
			t.Fatal("the priest carries no aura labelled \"Prayer of Fortitude (Player)\"")
		}
		own.Activate(sim)
		if got := priest.GetStats()[stats.Stamina]; got != stamina {
			t.Errorf("stamina is %v with both copies up, want the raid buff's %v counted once", got, stamina)
		}
	})
}

// The priest's spells that match the mask, lowest rank first.
func spellsMatching(priest *Priest, mask int64) []*core.Spell {
	return core.FilterSlice(priest.Spellbook, func(spell *core.Spell) bool { return spell.Matches(mask) })
}

func TestDivineAegisMetricsOnlyRecordDirectCriticalHeals(t *testing.T) {
	sim, priest := newDiscSim(t)
	if priest.Talents.DivineAegis == 0 {
		t.Fatal("test talents do not enable Divine Aegis")
	}
	target := &priest.Unit
	const divineAegisTriggeredID = 431624
	flashHeals := spellsMatching(priest, PriestSpellFlashHeal)
	if len(flashHeals) == 0 {
		t.Fatal("Flash Heal was not registered")
	}
	flashHeal := flashHeals[0]
	divineAegis := priest.GetSpell(core.ActionID{SpellID: divineAegisTriggeredID, Tag: flashHeal.ActionID.SpellID})
	if divineAegis == nil {
		t.Fatal("Divine Aegis metrics were not registered for Flash Heal")
	}
	penanceBoltAegis := false
	for _, aegis := range priest.Spellbook {
		if aegis.ActionID.SpellID != divineAegisTriggeredID {
			continue
		}
		source := priest.GetSpell(aegis.SourceActionID)
		if source == nil {
			t.Fatalf("Divine Aegis source %v was not registered", aegis.SourceActionID)
		}
		if row := spelldata.Find(source.ActionID.SpellID); row == spelldata.Nil || row.ClassFlags.Family != core.ClassSpellFamilies[priest.Class] {
			t.Errorf("Divine Aegis metrics were registered for %v, which is not a priest spell", source.ActionID)
		}
		if source.Matches(PriestSpellPowerWordShield) || (source.Matches(PriestSpellPenance) && source.Flags.Matches(core.SpellFlagChanneled)) {
			t.Errorf("Divine Aegis metrics were registered for %v, which lands no direct heal", source.ActionID)
		}
		if source.Matches(PriestSpellPenance) && source.ProcMask.Matches(core.ProcMaskSpellHealing) {
			penanceBoltAegis = true
		}
	}
	if !penanceBoltAegis {
		t.Error("Divine Aegis metrics were not registered for Penance's healing bolt")
	}

	priest.OnHealDealt(sim, flashHeal, &core.SpellResult{Target: target, Outcome: core.OutcomeCrit, Damage: 100})
	for sim.CurrentTime <= core.SpellBatchWindow && !sim.Step() {
	}
	if got := divineAegis.SpellMetrics[target.UnitIndex].TotalShielding; got <= 0 {
		t.Fatalf("Divine Aegis recorded %v shielding after a direct critical heal, want a positive absorb", got)
	}
	if got := divineAegis.SpellMetrics[target.UnitIndex].Hits; got != 1 {
		t.Fatalf("Divine Aegis recorded %d hits after one critical heal, want 1", got)
	}
	fillShield := func() {
		priest.OnHealDealt(sim, flashHeal, &core.SpellResult{Target: target, Outcome: core.OutcomeCrit, Damage: 1e9})
		until := sim.CurrentTime + core.SpellBatchWindow
		for sim.CurrentTime <= until && !sim.Step() {
		}
	}
	fillShield()
	capacity := divineAegis.SpellMetrics[target.UnitIndex].TotalShielding
	fillShield()
	if got := divineAegis.SpellMetrics[target.UnitIndex].TotalShielding; got != capacity {
		t.Errorf("refreshing a full Divine Aegis shield changed credited capacity from %v to %v", capacity, got)
	}

	periodicSim, periodicPriest := newDiscSim(t)
	renews := spellsMatching(periodicPriest, PriestSpellRenew)
	if len(renews) == 0 {
		t.Fatal("Renew was not registered")
	}
	renew := renews[0]
	periodicTarget := &periodicPriest.Unit
	if periodicPriest.GetSpell(core.ActionID{SpellID: divineAegisTriggeredID, Tag: renew.ActionID.SpellID}) != nil {
		t.Error("Divine Aegis metrics were registered for Renew, which lands no direct heal")
	}
	periodicPriest.OnPeriodicHealDealt(periodicSim, renew, &core.SpellResult{Target: periodicTarget, Outcome: core.OutcomeCrit, Damage: 100})
	for periodicSim.CurrentTime <= core.SpellBatchWindow && !periodicSim.Step() {
	}
	for _, spell := range periodicPriest.Spellbook {
		if spell.ActionID.SpellID != divineAegisTriggeredID {
			continue
		}
		if got := spell.SpellMetrics[periodicTarget.UnitIndex].TotalShielding; got != 0 {
			t.Errorf("Divine Aegis %v recorded %v shielding after a periodic critical heal, want 0", spell.ActionID, got)
		}
	}
}

func TestPowerWordShieldRecordsAppliedAbsorbOnce(t *testing.T) {
	sim, priest := newDiscSim(t)
	target := &priest.Unit
	shields := spellsMatching(priest, PriestSpellPowerWordShield)
	if len(shields) < 2 {
		t.Fatal("fewer than two ranks of Power Word: Shield were registered")
	}
	spell, lowerRank := shields[len(shields)-1], shields[0]
	if !spell.Cast(sim, target) {
		t.Fatal("Power Word: Shield could not be cast on the priest")
	}
	metrics := spell.SpellMetrics[target.UnitIndex]
	if metrics.TotalShielding <= 0 {
		t.Fatalf("Power Word: Shield recorded %v shielding, want a positive applied absorb", metrics.TotalShielding)
	}
	if metrics.Hits != 1 {
		t.Errorf("Power Word: Shield recorded %d hits for one applied shield, want 1", metrics.Hits)
	}

	spell.SkipCastAndApplyEffects(sim, target)
	if got := spell.SpellMetrics[target.UnitIndex].TotalShielding; got != metrics.TotalShielding {
		t.Errorf("replacing an unused shield changed credited capacity from %v to %v", metrics.TotalShielding, got)
	}

	lowerRank.SkipCastAndApplyEffects(sim, target)
	if got := lowerRank.SpellMetrics[target.UnitIndex].TotalShielding; got != 0 {
		t.Errorf("replacing an unused shield with a weaker one credited %v capacity, want 0", got)
	}
}

// Spirit Tap comes with a killing blow or the death of an enemy with the priest's Vampiric Embrace on it.
func TestSpiritTapComesWithAKillingBlowOrAnAfflictedDeath(t *testing.T) {
	newSim := func(t *testing.T, talents string, points int32) (*core.Simulation, *Priest, *core.Aura) {
		t.Helper()
		encounter := core.MakeSingleTargetEncounter(0)
		encounter.Targets = []*proto.Target{core.FreshDefaultTargetConfig()}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid: core.SinglePlayerRaidProto(&proto.Player{
				Name:          "Spirit Tap",
				Race:          proto.Race_RaceTroll,
				Class:         proto.Class_ClassPriest,
				Equipment:     defaultGear.GearSet,
				TalentsString: talents,
				Spec: &proto.Player_DpsPriest{
					DpsPriest: &proto.DpsPriest{
						Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}},
					},
				},
				Rotation: &proto.APLRotation{},
			}, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  encounter,
			SimOptions: &proto.SimOptions{RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()

		priest := sim.Raid.Parties[0].Players[0].(*Priest)
		if priest.Talents.SpiritTap != points || priest.VampiricEmbrace == nil {
			t.Fatalf("the build has Spirit Tap %d and Vampiric Embrace %v, want %d and the spell",
				priest.Talents.SpiritTap, priest.VampiricEmbrace, points)
		}
		buff := priest.GetAura(spellData.SpiritTapTriggered.Highest().Name)
		if buff == nil {
			t.Fatal("the priest carries no Spirit Tap buff")
		}
		return sim, priest, buff
	}
	afflict := func(sim *core.Simulation, priest *Priest, target *core.Target) {
		for _, auras := range priest.VampiricEmbrace.RelatedAuraArrays {
			auras.Get(&target.Unit).Activate(sim)
		}
	}

	t.Run("each death grants once at the full rank", func(t *testing.T) {
		// Spirit Tap 5/5, where the talent's chance is certain, and Vampiric Embrace in the Shadow tree.
		sim, priest, buff := newSim(t, "--00500000001", 5)
		target := sim.Encounter.AllTargets[0]
		grants := 0
		sim.Log = func(message string, vals ...any) {
			line := fmt.Sprintf(message, vals...)
			if strings.Contains(line, buff.ActionID.String()) && (strings.Contains(line, "Aura gained") || strings.Contains(line, "Aura refreshed")) {
				grants++
			}
		}

		for _, c := range []struct {
			name      string
			afflicted bool
			killShare float64
			grants    int
		}{
			{"an unafflicted death with no kill credit", false, 0, 0},
			{"an unafflicted killing blow", false, 1, 1},
			{"an afflicted death with no kill credit", true, 0, 1},
			{"an afflicted killing blow", true, 1, 1},
		} {
			buff.Deactivate(sim)
			target.Enable(sim)
			if c.afflicted {
				afflict(sim, priest, target)
			}
			grants = 0

			target.Die(sim, c.killShare)
			if grants != c.grants || buff.IsActive() != (c.grants > 0) {
				t.Errorf("%s granted Spirit Tap %d times and left it up %v, want %d", c.name, grants, buff.IsActive(), c.grants)
			}
		}
	})

	t.Run("a killing blow rolls the rank's chance and an afflicted death always grants", func(t *testing.T) {
		// Spirit Tap 1/5 and Vampiric Embrace in the Shadow tree.
		const deaths = 1000
		chance := spellData.SpiritTap.EffectAt(1).FractionAt(1)
		sim, priest, buff := newSim(t, "--00100000001", 1)
		target := sim.Encounter.AllTargets[0]

		for _, c := range []struct {
			name      string
			afflicted bool
			killShare float64
			want      float64
		}{
			{"a killing blow", false, 1, chance},
			{"an afflicted death", true, 0, 1},
		} {
			grants := 0
			for range deaths {
				buff.Deactivate(sim)
				target.Enable(sim)
				if c.afflicted {
					afflict(sim, priest, target)
				}
				target.Die(sim, c.killShare)
				if buff.IsActive() {
					grants++
				}
			}
			if got := float64(grants) / deaths; math.Abs(got-c.want) > c.want/2 {
				t.Errorf("%s granted Spirit Tap on %v of deaths, want about %v", c.name, got, c.want)
			}
		}
	})
}

// Vampiric Embrace heals each party member the spell's share of the priest's Shadow damage, and the priest that
// share raised by the second effect's percent. It hears Mind Blast and Touch of the Grave's drain alike (EV-0242).
func TestVampiricEmbraceHealsThePriestMoreThanTheParty(t *testing.T) {
	blastRank := spellData.MindBlast.Highest()
	for _, c := range []struct {
		name    string
		race    proto.Race
		spellID int32
	}{
		{"Mind Blast", proto.Race_RaceTroll, blastRank.ID},
		{"Touch of the Grave", proto.Race_RaceUndead, 1260198},
	} {
		t.Run(c.name, func(t *testing.T) {
			// Vampiric Embrace in the Shadow tree.
			sim, priest := newPartySim(t, c.race, "--00000000001", "Party Member")
			member := sim.Raid.Parties[0].Players[1].(*Priest)
			rank := spellData.VampiricEmbrace.Highest()
			heal := priest.GetSpell(core.ActionID{SpellID: 15290, Tag: c.spellID})
			shadow := priest.GetSpell(core.ActionID{SpellID: c.spellID})
			if priest.VampiricEmbrace == nil || heal == nil || shadow == nil {
				t.Fatalf("the priest has Vampiric Embrace %v, its heal %v and %s %d %v, want all three",
					priest.VampiricEmbrace, heal, c.name, c.spellID, shadow)
			}
			target := sim.Encounter.AllTargetUnits[0]
			for _, auras := range priest.VampiricEmbrace.RelatedAuraArrays {
				auras.Get(target).Activate(sim)
			}

			for range 10 {
				shadow.SkipCastAndApplyEffects(sim, target)
			}
			for end := sim.CurrentTime + time.Second; sim.CurrentTime < end && !sim.Step(); {
			}

			damage := shadow.SpellMetrics[target.UnitIndex].TotalDamage
			own, party := heal.SpellMetrics[priest.UnitIndex].TotalHealing, heal.SpellMetrics[member.UnitIndex].TotalHealing
			if want := damage * rank.EffectN(1).Percent(); party == 0 || math.Abs(party-want) > 1e-6*want {
				t.Errorf("the party member was healed %v from %v Shadow damage, want the row's share %v", party, damage, want)
			}
			if want := party * (1 + rank.EffectN(2).Percent()); math.Abs(own-want) > 1e-6*want {
				t.Errorf("the priest was healed %v where the party member got %v, want %v", own, party, want)
			}
		})
	}
}

// Early Demise reads the health of each Shadow Word: Death's own target.
func TestEarlyDemiseFollowsTheCastsTarget(t *testing.T) {
	encounter := core.MakeSingleTargetEncounter(0)
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Name:      "Early Demise",
			Race:      proto.Race_RaceTroll,
			Class:     proto.Class_ClassPriest,
			Equipment: &proto.EquipmentSpec{},
			// Early Demise 2/2 in the Shadow tree.
			TalentsString: "--000000000000002",
			Spec: &proto.Player_DpsPriest{
				DpsPriest: &proto.DpsPriest{
					Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}},
				},
			},
			Rotation: &proto.APLRotation{},
		}, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()

	priest := sim.Raid.Parties[0].Players[0].(*Priest)
	if priest.Talents.EarlyDemise != 2 {
		t.Fatalf("the build has Early Demise %d, want 2", priest.Talents.EarlyDemise)
	}
	rank := spellData.ShadowWordDeath.Highest()
	spell := priest.GetSpell(core.ActionID{SpellID: rank.ID})
	if spell == nil {
		t.Fatalf("the priest has no %s %d", rank.Name, rank.ID)
	}
	target := sim.Encounter.AllTargetUnits[0]
	base := spell.BonusCritPercent
	bonus := spellData.EarlyDemise.EffectAt(1).ValueAt(2)

	spell.SkipCastAndApplyEffects(sim, target)
	if got := spell.BonusCritPercent - base; math.Abs(got) > 1e-9 {
		t.Errorf("Shadow Word: Death at a target above 20%% has %v bonus crit, want 0", got)
	}
	for !target.IsExecutePhase20() && !sim.Step() {
	}
	spell.SkipCastAndApplyEffects(sim, target)
	if got := spell.BonusCritPercent - base; math.Abs(got-bonus) > 1e-9 {
		t.Errorf("Shadow Word: Death at a target below 20%% has %v bonus crit, want %v", got, bonus)
	}
}

// Tick partial resists in EV-0142.
func TestStarshardsTicksMeetTheTargetsFullResistance(t *testing.T) {
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 3600
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Name:      "Starshards",
			Race:      proto.Race_RaceNightElf,
			Class:     proto.Class_ClassPriest,
			Equipment: &proto.EquipmentSpec{},
			Spec: &proto.Player_DpsPriest{
				DpsPriest: &proto.DpsPriest{
					Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}},
				},
			},
			Rotation: &proto.APLRotation{},
		}, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()

	priest := sim.Raid.Parties[0].Players[0].(*Priest)
	target := sim.Encounter.AllTargetUnits[0]
	// An average resist of 300 / (300 + 8 * 60 + 19) leaves no unresisted step at the full share, and
	// about seven in ten unresisted at a tenth.
	target.AddStatDynamic(sim, stats.ArcaneResistance, 300)
	rank := StarshardsRankMap.Highest()
	starshards := priest.GetSpell(core.ActionID{SpellID: rank.ID})
	if starshards == nil {
		t.Fatalf("the priest has no %s %d", rank.Name, rank.ID)
	}
	tick := starshards.ActionID.String() + " tick "
	manaMetrics := priest.NewManaMetrics(starshards.ActionID)
	landed, unresisted := 0, 0
	sim.Log = func(message string, vals ...any) {
		line := fmt.Sprintf(message, vals...)
		if !strings.Contains(line, tick) {
			return
		}
		landed++
		if !strings.Contains(line, "% Resist)") {
			unresisted++
		}
	}

	for range 40 {
		priest.AddMana(sim, priest.MaxMana(), manaMetrics)
		if !starshards.Cast(sim, target) {
			t.Fatalf("Starshards did not cast at %v", sim.CurrentTime)
		}
		for end := sim.CurrentTime + 31*time.Second; sim.CurrentTime < end && !sim.Step(); {
		}
	}

	if landed < 100 || unresisted != 0 {
		t.Errorf("%d of %d Starshards ticks took no partial resist, want none of at least 100", unresisted, landed)
	}
}

// Charge use in EV-0149.
func TestPenanceHealsCritAndLeaveRevelationsCharge(t *testing.T) {
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 3600
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotMainHand+1)
	for slot := range items {
		items[slot] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: 1613, Enchant: 8217}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Name:          "Penance",
			Race:          proto.Race_RaceTroll,
			Class:         proto.Class_ClassPriest,
			Equipment:     &proto.EquipmentSpec{Items: items},
			TalentsString: "000000000000001",
			Spec: &proto.Player_DpsPriest{
				DpsPriest: &proto.DpsPriest{
					Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}},
				},
			},
			Rotation: &proto.APLRotation{},
		}, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()

	priest := sim.Raid.Parties[0].Players[0].(*Priest)
	healBolt := spellData.Penance.Highest().Refs()[1].ID
	channel := priest.GetSpell(core.ActionID{SpellID: healBolt, Tag: 1})
	bolt := priest.GetSpell(core.ActionID{SpellID: healBolt})
	buff := priest.GetAuraByID(core.ActionID{SpellID: 1323377})
	if !priest.Talents.Penance || channel == nil || bolt == nil || buff == nil {
		t.Fatalf("Penance %v, its heal %v and bolt %v, Revelation %v; want all", priest.Talents.Penance, channel, bolt, buff)
	}

	buff.Activate(sim)
	buff.SetStacks(sim, buff.MaxStacks)
	if !channel.Cast(sim, &priest.Unit) {
		t.Fatal("Penance's heal did not cast")
	}
	for end := sim.CurrentTime + 5*time.Second; sim.CurrentTime < end && !sim.Step(); {
	}
	hits, crits := int32(0), int32(0)
	for _, metrics := range bolt.SpellMetrics {
		hits += metrics.Hits
		crits += metrics.Crits
	}
	if hits != 0 || crits < 2 {
		t.Errorf("Penance's heals with Revelation up landed %d without a crit and %d crits, want every one of at least 2 to crit", hits, crits)
	}
	if !buff.IsActive() {
		t.Error("Penance's heals spent Revelation's charge")
	}
}

// Insight 8216 rolls on Touch of Weakness's strike and not on Shadowguard's (EV-0161).
func TestInsightHearsTouchOfWeaknessButNotShadowguard(t *testing.T) {
	const hits = 200
	procs := func(race proto.Race, strikeID int32) int {
		encounter := core.MakeSingleTargetEncounter(0)
		encounter.Duration = 3600
		items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotMainHand+1)
		for slot := range items {
			items[slot] = &proto.ItemSpec{}
		}
		items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: 1613, Enchant: 8216}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid: core.SinglePlayerRaidProto(&proto.Player{
				Name:      "Insight",
				Race:      race,
				Class:     proto.Class_ClassPriest,
				Equipment: &proto.EquipmentSpec{Items: items},
				Spec: &proto.Player_DpsPriest{
					DpsPriest: &proto.DpsPriest{Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}}},
				},
				Rotation: &proto.APLRotation{},
			}, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  encounter,
			SimOptions: &proto.SimOptions{RandomSeed: 1},
		}, simsignals.CreateSignals())
		sim.Reset()
		priest := sim.Raid.Parties[0].Players[0].(*Priest)
		priest.AutoAttacks.CancelAutoSwing(sim)
		target := sim.Encounter.AllTargetUnits[0]
		buff := priest.GetAuraByID(core.ActionID{SpellID: 1299796})
		trigger := priest.GetAura("Enchant Weapon - Insight")
		strike := priest.GetSpell(core.ActionID{SpellID: strikeID})
		if buff == nil || trigger == nil || trigger.Icd == nil || strike == nil {
			t.Fatalf("8216 registers no buff or trigger with a cooldown, or the %v priest no strike %d", race, strikeID)
		}
		n := 0
		for range hits {
			buff.Deactivate(sim)
			trigger.Icd.Reset()
			priest.OnSpellHitDealt(sim, strike, &core.SpellResult{Target: target, Outcome: core.OutcomeHit, Damage: 1})
			stepFor(t, sim, time.Second)
			if buff.IsActive() {
				n++
			}
		}
		return n
	}
	if procs(proto.Race_RaceUndead, spellData.TouchOfWeakness.Highest().Refs()[0].ID) == 0 {
		t.Errorf("%d Touch of Weakness strikes procced Insight none of the time, want some", hits)
	}
	if got := procs(proto.Race_RaceTroll, spellData.Shadowguard.Highest().Refs()[0].ID); got != 0 {
		t.Errorf("%d Shadowguard strikes procced Insight %d times, want none", hits, got)
	}
}

// Prayer of Mending's bounces heal through a proc of their own, which rolls Insight 8216 (EV-0161).
func TestInsightHearsPrayerOfMendingsBounces(t *testing.T) {
	const heals = 200
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 3600
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotMainHand+1)
	for slot := range items {
		items[slot] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotMainHand] = &proto.ItemSpec{Id: 1613, Enchant: 8216}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Name:          "Insight",
			Race:          proto.Race_RaceHuman,
			Class:         proto.Class_ClassPriest,
			Equipment:     &proto.EquipmentSpec{Items: items},
			TalentsString: "-00000000000000001",
			Spec: &proto.Player_DpsPriest{
				DpsPriest: &proto.DpsPriest{Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}}},
			},
			Rotation: &proto.APLRotation{},
		}, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	priest := sim.Raid.Parties[0].Players[0].(*Priest)
	priest.AutoAttacks.CancelAutoSwing(sim)
	buff := priest.GetAuraByID(core.ActionID{SpellID: 1299796})
	trigger := priest.GetAura("Enchant Weapon - Insight")
	rank := spellData.PrayerOfMending.Highest()
	cast := priest.GetSpell(core.ActionID{SpellID: rank.ID})
	bounce := priest.GetSpell(core.ActionID{SpellID: rank.ID, Tag: 1})
	if buff == nil || trigger == nil || trigger.Icd == nil || cast == nil || bounce == nil {
		t.Fatalf("8216 registers no buff or trigger with a cooldown, or Prayer of Mending %d no cast or bounce", rank.ID)
	}

	priest.AddMana(sim, priest.MaxMana(), priest.NewManaMetrics(core.ActionID{SpellID: 1}))
	if !cast.Cast(sim, &priest.Unit) {
		t.Fatal("Prayer of Mending did not cast")
	}
	stepFor(t, sim, 30*time.Second)
	if bounce.SpellMetrics[priest.UnitIndex].Hits == 0 {
		t.Fatal("Prayer of Mending's heals landed none through its bounce spell")
	}

	procs := 0
	for range heals {
		buff.Deactivate(sim)
		trigger.Icd.Reset()
		priest.OnHealDealt(sim, bounce, &core.SpellResult{Target: &priest.Unit, Outcome: core.OutcomeHit, Damage: 1})
		stepFor(t, sim, time.Second)
		if buff.IsActive() {
			procs++
		}
	}
	if procs == 0 {
		t.Errorf("%d Prayer of Mending bounces procced Insight none of the time, want some", heals)
	}
}

// Runs the sim for d, failing the test if the encounter ends first. An empty action at the end keeps the queue from
// running dry.
func stepFor(t *testing.T, sim *core.Simulation, d time.Duration) {
	t.Helper()
	end := sim.CurrentTime + d
	sim.AddPendingAction(core.NewDelayedAction(core.DelayedActionOptions{DoAt: end, OnAction: func(*core.Simulation) {}}))
	for sim.CurrentTime < end {
		if sim.Step() {
			t.Fatal("the encounter ended early")
		}
	}
}

// A party of the priest and the named members, each a Shadow priest with no gear.
func newPartySim(t *testing.T, race proto.Race, talents string, members ...string) (*core.Simulation, *Priest) {
	t.Helper()
	priestPlayer := func(name, talents string) *proto.Player {
		return &proto.Player{
			Name:          name,
			Race:          race,
			Class:         proto.Class_ClassPriest,
			Equipment:     &proto.EquipmentSpec{},
			TalentsString: talents,
			Spec: &proto.Player_DpsPriest{
				DpsPriest: &proto.DpsPriest{
					Options: &proto.DpsPriest_Options{ClassOptions: &proto.PriestOptions{}},
				},
			},
			Rotation: &proto.APLRotation{},
		}
	}
	players := []*proto.Player{priestPlayer("Priest", talents)}
	for _, name := range members {
		players = append(players, priestPlayer(name, ""))
	}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: &proto.Raid{Parties: []*proto.Party{{Players: players, Buffs: &proto.PartyBuffs{}}},
			Buffs: &proto.RaidBuffs{}, Debuffs: &proto.Debuffs{}},
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{RandomSeed: 1},
	}, simsignals.CreateSignals())
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].(*Priest)
}

// The Holy preset's talents: Twin Disciplines 5/5, Spiritual Healing and Prayer of Mending.
const holyTalents = "00520101133-33505003030121531"

// Twin Disciplines in EV-0242.
func TestPrayerOfMendingTakesTwinDisciplinesAndSpiritualHealing(t *testing.T) {
	_, priest := newPartySim(t, proto.Race_RaceDwarf, holyTalents)
	rank := spellData.PrayerOfMending.Highest()
	spell := priest.GetSpell(core.ActionID{SpellID: rank.ID, Tag: 1})
	if spell == nil || priest.Talents.TwinDisciplines == 0 || priest.Talents.SpiritualHealing == 0 {
		t.Fatalf("the build has %s %d %v, Twin Disciplines %d and Spiritual Healing %d, want the spell and some of each",
			rank.Name, rank.ID, spell, priest.Talents.TwinDisciplines, priest.Talents.SpiritualHealing)
	}

	twin := spellData.TwinDisciplines.EffectAt(1).FractionAt(priest.Talents.TwinDisciplines)
	spiritual := spellData.SpiritualHealing.EffectAt(1).FractionAt(priest.Talents.SpiritualHealing)
	if want := (1 + twin) * (1 + spiritual); math.Abs(spell.DirectDamageMultiplier-want) > 1e-9 {
		t.Errorf("Prayer of Mending heals at %v, want Twin Disciplines' %v and Spiritual Healing's %v, %v", spell.DirectDamageMultiplier, twin, spiritual, want)
	}
}

// Recast in EV-0242.
func TestPrayerOfMendingRecastEndsTheRunningChain(t *testing.T) {
	sim, priest := newPartySim(t, proto.Race_RaceDwarf, holyTalents, "First Member", "Second Member")
	rank := spellData.PrayerOfMending.Highest()
	spell := priest.GetSpell(core.ActionID{SpellID: rank.ID})
	bounce := priest.GetSpell(core.ActionID{SpellID: rank.ID, Tag: 1})
	if spell == nil || bounce == nil {
		t.Fatalf("the priest has no %s %d cast or bounce", rank.Name, rank.ID)
	}
	priest.PrayerOfMendingFirstHealDelay, priest.PrayerOfMendingDelay = 1, 3
	charges := int32(spellData.PrayerOfMendingTriggered.ByID(401877).MaxStack)
	heals := func() int32 {
		var n int32
		for _, metrics := range bounce.SpellMetrics {
			n += metrics.Hits + metrics.Crits
		}
		return n
	}
	runFor := func(d time.Duration) {
		for end := sim.CurrentTime + d; sim.CurrentTime < end && !sim.Step(); {
		}
	}

	spell.SkipCastAndApplyEffects(sim, &priest.Unit)
	runFor(2 * time.Second)
	if got := heals(); got != 1 {
		t.Fatalf("the first chain healed %d times in its first 2 s, want 1", got)
	}
	spell.SkipCastAndApplyEffects(sim, &priest.Unit)
	runFor(30 * time.Second)
	if got, want := heals(), 1+charges; got != want {
		t.Errorf("a recast after the first heal left %d heals in all, want the old chain's 1 and the new chain's %d", got, charges)
	}
}
