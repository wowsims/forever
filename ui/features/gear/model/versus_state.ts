import { type VersusEffect, VersusEffectKind } from '@generated/proto/api';
import { type AreaType, CreatureFamily, MobType, type Stat, type Target, type UnitStats } from '@generated/proto/common';
import type { UIItem } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { translateAreaType, translateCreatureFamily, translateMobType, translateSpellSchool, translateStat } from '@i18n/localization';
import { signedStatAmount, unitStatAmounts } from '@sim/proto/stats';
import { targetMobType } from '@sim/proto/target';
import type { PillTone } from '@ui-kit/Pill';

/** `partial` when some targets match and others do not; an area is only ever `on` or `off`. */
export type VersusState = 'on' | 'partial' | 'off';

export const VERSUS_TONES: Record<VersusState, PillTone> = { on: 'positive', partial: 'warning', off: 'neutral' };

/** `aria-pressed` of a chip that toggles its condition. */
export const VERSUS_PRESSED: Record<VersusState, boolean | 'mixed'> = { on: true, partial: 'mixed', off: false };

export interface VersusMatch {
	state: VersusState;
	matched: number;
	total: number;
}

export interface VersusChip extends VersusMatch {
	kind: 'mobType' | 'family' | 'area' | 'zone';
	/** The `MobType`, `CreatureFamily`, `AreaType` or zone id, by `kind`. */
	value: number;
	/** The zone's name, which the database holds. */
	label?: string;
}

/** What a chip is about, without how the encounter matches it. */
export type VersusCondition = Pick<VersusChip, 'kind' | 'value' | 'label'>;

export const conditionName = ({ kind, value, label }: VersusCondition): string => {
	switch (kind) {
		case 'mobType':
			return translateMobType(value);
		case 'family':
			return translateCreatureFamily(value);
		case 'area':
			return translateAreaType(value);
		case 'zone':
			return label ?? String(value);
	}
};

/** What a click on the chip does: a partial match is completed, a full one is cleared. */
export const toggleHint = (condition: VersusCondition, state: VersusState): string =>
	i18n.t(`gear_tab.versus.${state === 'on' ? 'click_clear' : condition.kind === 'area' || condition.kind === 'zone' ? 'click_set' : 'click_set_targets'}`, {
		name: conditionName(condition),
	});

// Zero matched is `off` whatever the total, so an encounter with no targets reads as `off`.
const countMatch = (matched: number, total: number): VersusMatch => ({
	state: matched === 0 ? 'off' : matched === total ? 'on' : 'partial',
	matched,
	total,
});

/** A target of `MobTypeUnknown` with no family of a mob type never matches. */
export const mobTypeState = (mobType: MobType, targets: ReadonlyArray<Target>): VersusMatch =>
	countMatch(mobType === MobType.MobTypeUnknown ? 0 : targets.filter(target => targetMobType(target) === mobType).length, targets.length);

/** Matches on the target's family alone, as the sim does. A target of `CreatureFamilyUnknown` never matches. */
export const familyState = (family: CreatureFamily, targets: ReadonlyArray<Target>): VersusMatch =>
	countMatch(family === CreatureFamily.CreatureFamilyUnknown ? 0 : targets.filter(target => target.creatureFamily === family).length, targets.length);

export const areaState = (areaType: AreaType, areaTypes: ReadonlyArray<AreaType>): VersusMatch => countMatch(areaTypes.includes(areaType) ? 1 : 0, 1);

/** On while the encounter is in any of the zones: its own, or the one that holds it. */
export const zoneState = (zoneId: number, encounterZones: ReadonlyArray<number>): VersusMatch => countMatch(encounterZones.includes(zoneId) ? 1 : 0, 1);

export const namesVersus = (item: UIItem): boolean => item.mobTypes.length > 0 || item.creatureFamilies.length > 0 || item.areaTypes.length > 0;

export const itemVersusChips = (item: UIItem, targets: ReadonlyArray<Target>, areaTypes: ReadonlyArray<AreaType>): Array<VersusChip> => [
	...item.mobTypes.map(value => ({ kind: 'mobType' as const, value, ...mobTypeState(value, targets) })),
	...item.creatureFamilies.map(value => ({ kind: 'family' as const, value, ...familyState(value, targets) })),
	...item.areaTypes.map(value => ({ kind: 'area' as const, value, ...areaState(value, areaTypes) })),
];

export const chipLabel = (chip: VersusChip) => {
	const name = conditionName(chip);
	return chip.state === 'partial' ? i18n.t('gear_tab.versus.partial', { name, matched: chip.matched, total: chip.total }) : name;
};

/** The mob types, creature families or area types the effect names, by `kind`. An effect names no zone. */
export const versusEffectValues = (effect: VersusEffect, kind: VersusChip['kind']): ReadonlyArray<number> =>
	kind === 'mobType' ? effect.mobTypes : kind === 'family' ? effect.creatureFamilies : kind === 'area' ? effect.areaTypes : [];

const EFFECT_KEYS: Record<VersusEffectKind, string> = {
	[VersusEffectKind.VersusEffectKindDamage]: 'effect_damage',
	[VersusEffectKind.VersusEffectKindRestore]: 'effect_restore',
	[VersusEffectKind.VersusEffectKindProcChance]: 'effect_proc_chance',
	[VersusEffectKind.VersusEffectKindCritChance]: 'effect_crit_chance',
	[VersusEffectKind.VersusEffectKindProcOnly]: 'effect_proc_only',
	[VersusEffectKind.VersusEffectKindDuration]: 'effect_duration',
	[VersusEffectKind.VersusEffectKindEffect]: 'effect_amount',
	[VersusEffectKind.VersusEffectKindFlatHeal]: 'effect_flat_heal',
	[VersusEffectKind.VersusEffectKindHitsNeeded]: 'effect_hits_needed',
	[VersusEffectKind.VersusEffectKindStats]: 'effect_stats',
	[VersusEffectKind.VersusEffectKindSchoolDamage]: 'effect_school_damage',
};

/** A factor worded by its `sidebar.character_stats.versus` key, rounded to two decimals. */
export const versusFactorText = (key: string, multiplier: number, amount = 0): string =>
	i18n.t(`sidebar.character_stats.versus.${key}`, { factor: Number(multiplier.toFixed(2)), amount: Number(amount.toFixed(2)) });

/** Each stat as "+35 Spell Damage". */
export const versusStatLines = (stats: { [key: number]: number }): Array<string> =>
	Object.entries(stats).map(([key, amount]) => {
		const stat = Number(key) as Stat;
		return `${signedStatAmount(stat, amount)} ${translateStat(stat)}`;
	});

/** Each stat and percent as "+35 Spell Damage" or "+1% Crit". */
export const versusUnitStatLines = (unitStats: UnitStats | undefined): Array<string> =>
	unitStatAmounts(unitStats).map(({ name, amount }) => `${amount} ${name}`);

export const versusEffectFactor = (effect: VersusEffect): string => {
	if (effect.kind === VersusEffectKind.VersusEffectKindStats) {
		return i18n.t('sidebar.character_stats.versus.effect_stats', { stats: versusUnitStatLines(effect.unitStats).join(', ') });
	}
	if (effect.schoolDamage) {
		const { min, max, school } = effect.schoolDamage;
		return i18n.t('sidebar.character_stats.versus.effect_school_damage', {
			damage: min === max ? min : `${min}–${max}`,
			school: translateSpellSchool(school),
		});
	}
	return versusFactorText(EFFECT_KEYS[effect.kind], effect.multiplier, effect.amount);
};
