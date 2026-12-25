package dbc

import (
	"fmt"
	"maps"
	"slices"

	"github.com/wowsims/forever/sim/core"
	"github.com/wowsims/forever/sim/core/dbcenums"
	"github.com/wowsims/forever/sim/core/proto"
	"github.com/wowsims/forever/sim/core/spelldata"
	"github.com/wowsims/forever/sim/core/stats"
	"github.com/wowsims/forever/tools/database/overrides"
)

// Kept apart from the item's stats so the sim can apply them per encounter.
func addAreaStats(opts *proto.ScalingItemProperties, areaType proto.AreaType, bonus stats.Stats) {
	for _, existing := range opts.AreaStats {
		if existing.AreaType == areaType {
			existing.UnitStats = stats.FromUnitStatsProto(existing.UnitStats).Add(bonus).ToUnitStatsProto()
			return
		}
	}
	opts.AreaStats = append(opts.AreaStats, &proto.AreaStats{AreaType: areaType, UnitStats: bonus.ToUnitStatsProto()})
}

// What a folded equip spell grants in its bonus areas on top of the item's own stats. Each area's entry counts
// on its own, so a spell that names two would count twice where the encounter is in both.
func addAreaBonusStats(opts *proto.ScalingItemProperties, bonus core.AreaBonus, equipStats stats.Stats) {
	if len(bonus.Areas) != 1 {
		panic(fmt.Sprintf("an equip spell's area bonus names %v, and the area stats hold one area", bonus.Areas))
	}
	addAreaStats(opts, bonus.Areas[0], equipStats.Multiply(bonus.Multiplier-1))
}

// The equip spell's stats with the percents its pseudo stats state. A conditional entry holds the percents
// stats.FromPseudoStatsProto reads and nothing else, so any other pseudo stat stops the run.
func withPercentPseudoStats(itemID int32, spellID int, equipStats stats.Stats, pseudoStats []float64) stats.Stats {
	for pseudoStat, value := range pseudoStats {
		if value != 0 && !slices.ContainsFunc(stats.PercentPseudoStats, func(pair stats.PercentPseudoStat) bool { return int(pair.PseudoStat) == pseudoStat }) {
			panic(fmt.Sprintf("item %d: equip spell %d states %s in an area, and area stats hold only percents", itemID, spellID, proto.PseudoStat(pseudoStat)))
		}
	}
	return equipStats.Add(stats.FromPseudoStatsProto(pseudoStats))
}

func addEquipSpellMobTypeStats(opts *proto.ScalingItemProperties, spellID int) {
	for _, entry := range FoldedEquipSpellMobTypeStats(spellID) {
		addMobTypeStats(&opts.MobTypeStats, entry.MobTypes[0], stats.FromUnitStatsProto(entry.UnitStats), fmt.Sprintf("equip spell %d", spellID))
	}
}

// The stats an equip spell folds into its item's mob type stats, one entry per mob type in the order the spell
// states them. A spell that grants only stats against creature types folds them, and so does a spell whose stats
// fold into the item's own stats, not its area stats. Any other spell folds none.
func FoldedEquipSpellMobTypeStats(spellID int) []*proto.MobTypeStats {
	if !EquipSpellFolds(spellID) {
		return nil
	}
	if !GrantsOnlyVersusStats(spelldata.Find(int32(spellID))) {
		if _, _, area, ok := FoldedEquipSpellStats(spellID); !ok || area != proto.AreaType_AreaTypeUnknown {
			return nil
		}
	}
	var entries []*proto.MobTypeStats
	for _, effect := range spelldata.MustFind(int32(spellID)).Effects {
		versus := spelldata.VersusAura(effect.Aura)
		if len(versus.Stats) == 0 {
			continue
		}
		for _, mobType := range spelldata.MobTypes(effect.Misc) {
			addMobTypeStats(&entries, mobType, versus.Bonus(effect.Average()), fmt.Sprintf("equip spell %d", spellID))
		}
	}
	return entries
}

// Whether every effect of the spell is a stat against creature types.
func GrantsOnlyVersusStats(row *spelldata.Spell) bool {
	return len(row.Effects) > 0 && !slices.ContainsFunc(row.Effects, func(e spelldata.Effect) bool { return len(spelldata.VersusAura(e.Aura).Stats) == 0 })
}

// ItemEffect represents an item effect in the game.
type ItemEffect struct {
	ID                   int // Effect ID
	LegacySlotIndex      int // Legacy slot index
	TriggerType          int // Trigger type
	Charges              int // Number of charges
	CoolDownMSec         int // Cooldown in milliseconds
	CategoryCoolDownMSec int // Category cooldown in milliseconds
	SpellCategoryID      int // Spell category ID
	MaxCumulativeStacks  int // Max cumulative stacks
	SpellID              int // Spell ID
	ChrSpecializationID  int // Character specialization ID
	ParentItemID         int // Parent item ID
}

// ToMap returns a generic representation of the effect.
func (e *ItemEffect) ToMap() map[string]any {
	return map[string]any{
		"ID":                   e.ID,
		"LegacySlotIndex":      e.LegacySlotIndex,
		"TriggerType":          e.TriggerType,
		"Charges":              e.Charges,
		"CoolDownMSec":         e.CoolDownMSec,
		"CategoryCoolDownMSec": e.CategoryCoolDownMSec,
		"MaxCumulativeStacks":  e.MaxCumulativeStacks,
		"SpellCategoryID":      e.SpellCategoryID,
		"SpellID":              e.SpellID,
		"ChrSpecializationID":  e.ChrSpecializationID,
		"ParentItemID":         e.ParentItemID,
	}
}

func GetItemEffect(effectId int) ItemEffect {
	return dbcInstance.ItemEffects[effectId]
}

func makeBaseProto(e *ItemEffect, statsSpellID int) *proto.ItemEffect {
	sp := dbcInstance.Spells[e.SpellID]
	base := &proto.ItemEffect{
		BuffId:           int32(e.SpellID),
		BuffName:         fmt.Sprintf("%s (%d)", sp.NameLang, e.SpellID),
		EffectDurationMs: int32(sp.Duration),
		ScalingOptions:   make(map[int32]*proto.ScalingItemEffectProperties),
	}
	// override duration if stats spell defines its own
	if dur := dbcInstance.Spells[statsSpellID].Duration; dur > 0 {
		base.EffectDurationMs = int32(dur)
	}
	return base
}

// The ICD of a proc. Most spells carry it on the trigger's SpellAuraOptions, but a
// few leave that at zero and put it on the buff's spell category instead.
//
// Only a buff that is a *separate* spell from the trigger counts. Where the two are the same spell
// the recovery being read is that spell's own cast throttle rather than a gate on re-applying the
// buff.
func procIcdMs(trigger Spell, buff Spell) int32 {
	if trigger.ProcCategoryRecovery > 0 {
		return trigger.ProcCategoryRecovery
	}

	if buff.ID != trigger.ID {
		return buff.CategoryRecoveryTime
	}

	return 0
}

func assignTrigger(e *ItemEffect, statsSpellID int, pe *proto.ItemEffect) {
	spTop := dbcInstance.Spells[e.SpellID]
	statsSP := dbcInstance.Spells[statsSpellID]

	switch resolveTriggerType(e.TriggerType, e.SpellID) {
	case ITEM_SPELLTRIGGER_ON_USE:
		pe.Effect = &proto.ItemEffect_OnUse{OnUse: &proto.OnUseEffect{
			CooldownMs:         int32(e.CoolDownMSec),
			CategoryId:         int32(e.SpellCategoryID),
			CategoryCooldownMs: int32(e.CategoryCoolDownMSec),
		}}
	case ITEM_SPELLTRIGGER_CHANCE_ON_HIT:
		proc := &proto.ProcEffect{
			IcdMs: procIcdMs(spTop, statsSP),
		}
		// The column is the roll only where it is one: 0 means the game files state no rate at all and
		// 100 or more is its "fires on its own condition" sentinel.
		if ppm := overrides.WeaponProcPPM(int32(e.ParentItemID), int32(e.SpellID)); ppm > 0 {
			if spTop.ProcChance > 0 && spTop.ProcChance < 100 {
				panic(fmt.Sprintf("item %d's spell %d now states ProcChance %v, so its hand-supplied PPM is stale",
					e.ParentItemID, e.SpellID, spTop.ProcChance))
			}
			proc.ProcRate = &proto.ProcEffect_Ppm{Ppm: ppm}
		} else if spTop.ProcChance > 0 && spTop.ProcChance < 100 {
			proc.ProcRate = &proto.ProcEffect_ProcChance{
				ProcChance: float64(spTop.ProcChance) / 100,
			}
		}
		pe.BuffId = statsSP.ID
		pe.BuffName = fmt.Sprintf("%s (%d)", statsSP.NameLang, e.SpellID)
		pe.Effect = &proto.ItemEffect_Proc{Proc: proc}
	}

	// Stacks are a property of the buff aura, not of how it is triggered, so this sits outside
	// the switch. The count lives on whichever spell carries the aura.
	maxCumulativeStacks := max(statsSP.MaxCumulativeStacks, spTop.MaxCumulativeStacks)
	if maxCumulativeStacks > 0 {
		pe.MaxCumulativeStacks = maxCumulativeStacks
	}
}

// The stats an effect grants. A stacking effect grants nothing through the aura its trigger
// applies, since its stats live on the aura that accumulates, so no caller may read ScalingOptions
// directly to answer this question.
func EffectStats(effect *proto.ItemEffect) map[int32]float64 {
	if stats := effect.GetScalingOptions()[int32(0)].GetStats(); len(stats) > 0 {
		return stats
	}

	return effect.GetStackingAura().GetScalingOptions()[int32(0)].GetStats()
}

// On a stacking effect the aura the trigger applies grants nothing itself, so its scaling options
// resolve to an empty message. This drops the whole map then, so no empty entry ships per state. A no-op
// when anything did resolve.
func dropEmptyScalingOptions(pe *proto.ItemEffect) {
	for _, opt := range pe.ScalingOptions {
		if len(opt.GetStats()) > 0 {
			return
		}
	}

	pe.ScalingOptions = nil
}

func (e *ItemEffect) ToProto(itemLevel int) (*proto.ItemEffect, bool) {
	statsSpellID := resolveStatsSpell(e.SpellID)

	pe := makeBaseProto(e, statsSpellID)
	assignTrigger(e, statsSpellID, pe)

	pe.ScalingOptions[int32(0)] = buildItemEffectScalingProps(e.SpellID, itemLevel)

	// The stats may live on the accumulating aura rather than on the one the trigger applies.
	if stacking := buildStackingAura(e.SpellID, statsSpellID, itemLevel); stacking != nil {
		stacking.Aura.ScalingOptions[int32(0)] = buildItemEffectScalingProps(int(stacking.Aura.BuffId), itemLevel)
		applyStackingAura(pe, stacking)
	}

	dropEmptyScalingOptions(pe)

	if len(EffectStats(pe)) == 0 {
		return nil, false
	}

	return pe, true
}

func resolveStatsSpell(spellID int) int {
	return newChainWalker().resolveStatsSpell(spellID)
}

func (w *chainWalker) resolveStatsSpell(spellID int) int {
	effects := w.effects(spellID)
	for _, se := range effects {
		if se.GrantsStats() {
			return spellID
		}
	}

	// Otherwise follow the proc trigger down. A proc that deals its own damage names no spell below it,
	// so it is its own stats spell.
	for _, se := range effects {
		if se.IsProcTrigger() && se.CastsItsTrigger() {
			return w.resolveStatsSpell(se.EffectTriggerSpell)
		}
	}
	return spellID
}

func resolveTriggerType(topType, spellID int) int {
	if topType == ITEM_SPELLTRIGGER_ON_USE || topType == ITEM_SPELLTRIGGER_CHANCE_ON_HIT {
		return topType
	}

	// Carrying A_PROC_TRIGGER_SPELL is not on its own a proc. The game files also use that aura to
	// hang a permanent sub-aura off an equip effect, with no proc mask, no chance and no duration.
	sp := dbcInstance.Spells[spellID]
	statesAProc := slices.ContainsFunc(sp.ProcTypeMask, func(bits int) bool { return bits != 0 }) || sp.ProcChance != 0
	if !statesAProc {
		return topType
	}

	for _, se := range dbcInstance.SpellEffectsInOrder(spellID) {
		if se.IsProcTrigger() {
			return ITEM_SPELLTRIGGER_CHANCE_ON_HIT
		}
	}

	// A dummy proc the server scripts states no trigger aura. The one that fires the resource gain
	// its tooltip names is a proc all the same. Idol of Longevity's 28847 names 28848.
	if spelldata.Find(int32(spellID)).FiredSpell() != spelldata.Nil {
		return ITEM_SPELLTRIGGER_CHANCE_ON_HIT
	}

	return topType
}

func buildItemEffectScalingProps(spellID int, itemLevel int) *proto.ScalingItemEffectProperties {
	return &proto.ScalingItemEffectProperties{Stats: collectStats(spellID, itemLevel).ToProtoMap()}
}

func buildBaseStatScalingProps(spellID int, itemSpellID int) *proto.ScalingItemEffectProperties {
	var total stats.Stats

	// check if spell is procced by a SPELL_WITH_VALUE
	if effects := dbcInstance.SpellEffectsInOrder(itemSpellID); len(effects) > 0 {
		for _, se := range effects {
			if se.HitsAnEnemy() {
				continue
			}
			// Items can have "static" ItemEffects that don't have a duration, parsed into stats just as
			// ItemSparse data is.
			if addEquipEffectStat(&total, se, float64(se.EffectBasePoints)) {
				continue
			}

			if se.EffectAura == dbcenums.A_PROC_TRIGGER_SPELL_WITH_VALUE && spellID == se.EffectTriggerSpell {
				for idx := range total {
					if total[idx] == 0 {
						continue
					}

					total[idx] = float64(se.EffectBasePoints)
				}
			}
		}
	}

	return &proto.ScalingItemEffectProperties{Stats: total.ToProtoMap()}
}

func collectStats(spellID, itemLevel int) stats.Stats {
	var total stats.Stats
	newChainWalker().collectStats(spellID, itemLevel, &total)
	return total
}

func (w *chainWalker) collectStats(spellID, itemLevel int, total *stats.Stats) {
	sp := dbcInstance.Spells[spellID]
	for _, se := range w.effects(spellID) {
		if se.HitsAnEnemy() {
			continue
		}
		if s, resolved := se.ParseStatEffect(sp.ScalesWithItemLevel(), itemLevel); resolved {
			total.AddInplace(&s)
		} else if se.EffectAura == dbcenums.A_PROC_TRIGGER_SPELL {
			// Deliberately narrower than IsProcTrigger: descending through an
			// A_PROC_TRIGGER_SPELL_WITH_VALUE would collect the triggered spell's own amounts, past the
			// point where the caller can still override them with the value the trigger carries.
			w.collectStats(se.EffectTriggerSpell, itemLevel, total)
		}
	}
}

func ParseItemEffects(itemID, itemLevel int) []*proto.ItemEffect {
	raw := dbcInstance.ItemEffectsByParentID[itemID]
	out := make([]*proto.ItemEffect, 0, len(raw))
	for _, ie := range raw {
		if pe, ok := ie.ToProto(itemLevel); ok {
			out = append(out, pe)
		}
	}
	return out
}

func GetItemEffectSpellTooltip(itemID int, buffId int) (string, int) {
	raw := dbcInstance.ItemEffectsByParentID[itemID]
	var spellID int

	for _, effect := range raw {
		spellID = effect.SpellID
		if effect.SpellID == buffId {
			spellID = effect.SpellID
			break
		} else {
			triggerEffects := dbcInstance.SpellEffects[effect.SpellID]
			if len(triggerEffects) == 0 {
				continue
			}
			if spellEffect := GetSpellEffectRecursive(buffId, triggerEffects); spellEffect != nil {
				if spellEffect.EffectTriggerSpell == buffId {
					spellID = effect.SpellID
				}
				break
			}
		}
	}
	spell := dbcInstance.Spells[spellID]
	return spell.Description, spellID
}

func GetItemEffectForBuffID(itemID int, buffId int) *ItemEffect {
	raw := dbcInstance.ItemEffectsByParentID[itemID]
	var itemEffect *ItemEffect
	for _, effect := range raw {
		if effect.SpellID == buffId {
			itemEffect = &effect
			break
		} else {
			triggerEffects := dbcInstance.SpellEffects[effect.SpellID]
			if len(triggerEffects) == 0 {
				continue
			}
			if spellEffect := GetSpellEffectRecursive(buffId, triggerEffects); spellEffect != nil {
				if spellEffect.EffectTriggerSpell == buffId {
					return &effect
				}
				break
			}
		}
	}
	return itemEffect
}

// Walks the trigger chain below the given effects and returns the effect that triggers
// spellIDToMatch, or nil. Effects are visited in index order and a branch that does not contain
// the match does not abort the search of its siblings.
func GetSpellEffectRecursive(spellIDToMatch int, spellEffects map[int]SpellEffect) *SpellEffect {
	w := newChainWalker()

	indices := make([]int, 0, len(spellEffects))
	for idx := range spellEffects {
		indices = append(indices, idx)
	}
	slices.Sort(indices)

	for _, idx := range indices {
		spellEffect := spellEffects[idx]
		if spellEffect.EffectTriggerSpell == 0 {
			continue
		}

		if spellEffect.EffectTriggerSpell == spellIDToMatch {
			return &spellEffect
		}

		if match := w.findTriggerOf(spellIDToMatch, spellEffect.EffectTriggerSpell); match != nil {
			return match
		}
	}
	return nil
}

func (w *chainWalker) findTriggerOf(spellIDToMatch int, spellID int) *SpellEffect {
	for _, spellEffect := range w.effects(spellID) {
		if spellEffect.EffectTriggerSpell == 0 {
			continue
		}

		if spellEffect.EffectTriggerSpell == spellIDToMatch {
			return &spellEffect
		}

		if match := w.findTriggerOf(spellIDToMatch, spellEffect.EffectTriggerSpell); match != nil {
			return match
		}
	}
	return nil
}

// The stats and pseudo stats an equip spell folds into its item, with the area the spell requires, which
// keeps them apart in the item's area stats, or AreaTypeUnknown for the item's own stats. ok is false for a
// spell that stays an item effect and for one granting stats against creature types alone.
func FoldedEquipSpellStats(spellID int) (equipStats stats.Stats, pseudoStats []float64, area proto.AreaType, ok bool) {
	if !EquipSpellFolds(spellID) || GrantsOnlyVersusStats(spelldata.Find(int32(spellID))) {
		return stats.Stats{}, nil, proto.AreaType_AreaTypeUnknown, false
	}
	props := buildBaseStatScalingProps(resolveStatsSpell(spellID), spellID)
	equipStats = stats.FromProtoMap(props.Stats)
	pseudoStats = make([]float64, stats.PseudoStatsLen)
	addedStats, addedPseudoStats := AddEquipSpellStats(&equipStats, pseudoStats, spellID)
	if len(props.Stats) == 0 && !addedStats && !addedPseudoStats {
		return stats.Stats{}, nil, proto.AreaType_AreaTypeUnknown, false
	}
	return equipStats, pseudoStats, spelldata.AreaTypeOfGroup(dbcInstance.Spells[spellID].RequiredAreasID), true
}

// Parses a UIItem and loops through Scaling Options for that item.
func MergeItemEffectsForAllStates(parsed *proto.UIItem) []*proto.ItemEffect {
	var effects []*proto.ItemEffect
	pseudoStats := make([]float64, stats.PseudoStatsLen)

	itemEffects := dbcInstance.ItemEffectsByParentID[int(parsed.Id)]
	for idx := range itemEffects {
		baseEff := &itemEffects[idx]

		if baseEff.TriggerType == ITEM_SPELLTRIGGER_ON_EQUIP {
			addEquipSpellMobTypeStats(parsed.ScalingOptions[0], baseEff.SpellID)
			// An equip spell that grants only stats against creature types folds into the item's mob type
			// stats alone.
			if EquipSpellFolds(baseEff.SpellID) && GrantsOnlyVersusStats(spelldata.Find(int32(baseEff.SpellID))) {
				continue
			}
			if equipStats, equipPseudoStats, areaType, ok := FoldedEquipSpellStats(baseEff.SpellID); ok {
				if areaType != proto.AreaType_AreaTypeUnknown {
					addAreaStats(parsed.ScalingOptions[0], areaType, withPercentPseudoStats(parsed.Id, baseEff.SpellID, equipStats, equipPseudoStats))
					continue
				}
				for pseudoStat, value := range equipPseudoStats {
					pseudoStats[pseudoStat] += value
				}
				for stat, value := range equipStats.ToProtoMap() {
					parsed.ScalingOptions[0].Stats[stat] += value
				}
				if bonus, _ := spelldata.Find(int32(baseEff.SpellID)).AreaBonus(); len(bonus.Areas) > 0 {
					addAreaBonusStats(parsed.ScalingOptions[0], bonus, withPercentPseudoStats(parsed.Id, baseEff.SpellID, equipStats, equipPseudoStats))
				}
				continue
			}
		} else if baseEff.TriggerType != ITEM_SPELLTRIGGER_CHANCE_ON_HIT && baseEff.CoolDownMSec <= 0 {
			continue
		}

		statsSpellID := resolveStatsSpell(baseEff.SpellID)
		pe := makeBaseProto(baseEff, statsSpellID)
		assignTrigger(baseEff, statsSpellID, pe)

		// add scaling for each saved state
		for state, opt := range parsed.ScalingOptions {
			ilvl := int(opt.Ilvl)
			pe.ScalingOptions[state] = buildItemEffectScalingProps(baseEff.SpellID, ilvl)
		}

		// A container aura that accumulates a separate stat aura resolves its amounts at every
		// state too, and per stack rather than in total.
		if stacking := buildStackingAura(baseEff.SpellID, statsSpellID, int(parsed.ScalingOptions[0].Ilvl)); stacking != nil {
			for state, opt := range parsed.ScalingOptions {
				stacking.Aura.ScalingOptions[state] = buildItemEffectScalingProps(int(stacking.Aura.BuffId), int(opt.Ilvl))
			}
			applyStackingAura(pe, stacking)
		}

		dropEmptyScalingOptions(pe)

		effects = append(effects, pe)
	}

	parsed.PseudoStats = NullFloat(pseudoStats)
	return effects
}

// An equip spell that only restates weapon skills or creature type stats the item's own stats already
// state adds nothing in game: an item's tooltip shows such a bonus once (EV-0111). The stat gives the
// bonus and the spell leaves the item. A spell that does more stays, and so does one on an item whose
// stats state no such bonus, unless it raises weapon skills alone (foldEquipWeaponSkills).
func (d *DBC) dropRestatedItemStats() {
	for itemID, effects := range d.ItemEffectsByParentID {
		item := d.Items[itemID]
		stated := d.statedBonuses(&item)
		if len(stated) == 0 {
			continue
		}
		d.ItemEffectsByParentID[itemID] = slices.DeleteFunc(effects, func(effect ItemEffect) bool {
			return effect.TriggerType == ITEM_SPELLTRIGGER_ON_EQUIP && d.restatesOnly(itemID, effect.SpellID, stated)
		})
	}
}

// Weapon skill from gear adds per copy worn: two Bloody Claws of Attack give +2 Fist Weapons, to each hand
// holding a fist weapon. The sim counts an item's weapon skills once per copy and an equip aura once per
// item, so an equip spell that only raises weapon skills the item's stats do not state becomes the item's
// own weapon skill at the spell's base points (EV-0104), and leaves the item.
func (d *DBC) foldEquipWeaponSkills() {
	for itemID, effects := range d.ItemEffectsByParentID {
		item, ok := d.Items[itemID]
		if !ok {
			continue
		}
		stated := d.statedBonuses(&item)
		d.ItemEffectsByParentID[itemID] = slices.DeleteFunc(effects, func(effect ItemEffect) bool {
			if effect.TriggerType != ITEM_SPELLTRIGGER_ON_EQUIP {
				return false
			}
			skills := d.weaponSkillsOnly(effect.SpellID)
			for _, skill := range skills {
				if _, ok := stated[statedBonus{skill: skill.Skill}]; ok {
					return false
				}
			}
			item.EquipWeaponSkills = append(item.EquipWeaponSkills, skills...)
			return len(skills) > 0
		})
		d.Items[itemID] = item
	}
}

// The weapon skills the spell raises, in effect order, or nil unless every effect of it is A_MOD_SKILL on a
// weapon skill line.
func (d *DBC) weaponSkillsOnly(spellID int) []*proto.WeaponSkillValue {
	effects := d.SpellEffects[spellID]
	var skills []*proto.WeaponSkillValue
	for _, index := range slices.Sorted(maps.Keys(effects)) {
		effect := effects[index]
		if effect.EffectAura != dbcenums.A_MOD_SKILL || len(effect.EffectMiscValues) == 0 {
			return nil
		}
		skill, ok := spelldata.WeaponSkillOfLine(int32(effect.EffectMiscValues[0]))
		if !ok {
			return nil
		}
		skills = append(skills, &proto.WeaponSkillValue{Skill: skill, Value: int32(effect.EffectBasePoints)})
	}
	return skills
}

// A bonus item stats give outside the stat array: a weapon skill, or a stat against one mob type.
type statedBonus struct {
	skill   proto.WeaponSkill
	mobType proto.MobType
	stat    proto.Stat
}

// Each bonus the item's stats state, with its value at the item's own level.
func (d *DBC) statedBonuses(item *Item) map[statedBonus]float64 {
	stated := map[statedBonus]float64{}
	for i, stat := range item.BonusStat {
		if skill, ok := weaponSkillByBonusStat[stat]; ok {
			stated[statedBonus{skill: skill}] += d.scaledStat(item, i, item.ItemLevel)
		}
		if versus, ok := mobTypeStatByBonusStat[stat]; ok {
			for _, granted := range versus.stats {
				stated[statedBonus{mobType: versus.mobType, stat: granted}] += d.scaledStat(item, i, item.ItemLevel)
			}
		}
	}
	return stated
}

func (d *DBC) restatesOnly(itemID, spellID int, stated map[statedBonus]float64) bool {
	effects := d.SpellEffects[spellID]
	if len(effects) == 0 {
		return false
	}
	for _, effect := range effects {
		bonuses := restatedBonuses(effect)
		if bonuses == nil {
			return false
		}
		for _, bonus := range bonuses {
			if _, ok := stated[bonus]; !ok {
				return false
			}
		}
	}
	for _, effect := range effects {
		for _, bonus := range restatedBonuses(effect) {
			if stated[bonus] != effect.EffectBasePoints {
				// Keeping the spell would count the bonus twice, and dropping it would hide the change.
				panic(fmt.Sprintf("item %d states %+v as %v in its stats and as %v on equip spell %d", itemID, bonus, stated[bonus], effect.EffectBasePoints, spellID))
			}
		}
	}
	return true
}

// The weapon skill or the stats against creature types the effect raises, or nil for any other effect.
func restatedBonuses(effect SpellEffect) []statedBonus {
	if len(effect.EffectMiscValues) == 0 {
		return nil
	}
	misc := int32(effect.EffectMiscValues[0])
	if effect.EffectAura == dbcenums.A_MOD_SKILL {
		if skill, ok := spelldata.WeaponSkillOfLine(misc); ok {
			return []statedBonus{{skill: skill}}
		}
		return nil
	}
	var bonuses []statedBonus
	versus := spelldata.VersusAura(effect.EffectAura)
	for _, stat := range versus.Stats {
		for _, mobType := range spelldata.MobTypes(misc) {
			bonuses = append(bonuses, statedBonus{mobType: mobType, stat: proto.Stat(stat)})
		}
	}
	return bonuses
}
