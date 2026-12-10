import type { BooleanPickerConfig, ChoiceFieldConfig } from '@features/inputs/configs';
import { AreaType, CreatureFamily, Target } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateAreaType, translateCreatureFamily } from '@i18n/localization';
import { targetMobType } from '@sim/proto/target';
import { type Encounter, SEASONS, TIMES_OF_DAY } from '@sim/raid/encounter';
import { distinct } from '@sim/utils/collections';

import { trackEvent } from '../../../../../tracking/utils';
import { creatureFamiliesOf, mobTypeEnumValues, setMobType } from '../../TargetsPicker/utils/configs';

export const zoneConfig = (encounter: Encounter): ChoiceFieldConfig<Encounter> => {
	const zones = encounter.sim.db
		.getAllZones()
		.filter(zone => zone.areaTypes.length > 0)
		.sort((a, b) => a.name.localeCompare(b.name));
	return {
		id: 'encounter-zone',
		label: i18n.t('settings_tab.encounter.zone.label'),
		labelTooltip: i18n.t('settings_tab.encounter.zone.tooltip'),
		extraClassNames: ['w-full'],
		values: [{ name: i18n.t('common.custom'), value: 0 }, ...zones.map(zone => ({ name: zone.name, value: zone.id }))],
		storeField: 'encounter:*',
		getValue: (subject: Encounter) => subject.getZoneId(),
		setValue: (subject: Encounter, newValue: number) => {
			trackEvent({ action: 'settings', category: 'area', label: 'zone', value: newValue });
			subject.setZone(newValue);
		},
	};
};

interface AreaChoice {
	id: string;
	key: 'time_of_day' | 'season';
	areaTypes: ReadonlyArray<AreaType>;
	get: (encounter: Encounter) => AreaType;
	set: (encounter: Encounter, value: AreaType) => void;
}

const areaChoice = (spec: AreaChoice): ChoiceFieldConfig<Encounter> => ({
	id: spec.id,
	label: i18n.t(`settings_tab.encounter.${spec.key}.label`),
	labelTooltip: i18n.t(`settings_tab.encounter.${spec.key}.tooltip`),
	extraClassNames: ['w-full'],
	values: [
		{ name: i18n.t('settings_tab.encounter.not_set'), value: AreaType.AreaTypeUnknown },
		...spec.areaTypes.map(areaType => ({ name: translateAreaType(areaType), value: areaType })),
	],
	storeField: 'encounter:*',
	getValue: spec.get,
	setValue: (subject: Encounter, newValue: number) => {
		trackEvent({ action: 'settings', category: 'area', label: spec.key, value: newValue });
		spec.set(subject, newValue);
	},
});

export const areaChoiceConfigs = (): Array<ChoiceFieldConfig<Encounter>> =>
	(
		[
			{ id: 'encounter-time-of-day', key: 'time_of_day', areaTypes: TIMES_OF_DAY, get: e => e.getTimeOfDay(), set: (e, v) => e.setTimeOfDay(v) },
			{ id: 'encounter-season', key: 'season', areaTypes: SEASONS, get: e => e.getSeason(), set: (e, v) => e.setSeason(v) },
		] satisfies Array<AreaChoice>
	).map(areaChoice);

export const inWaterConfig = (): BooleanPickerConfig<Encounter> => ({
	id: 'encounter-in-water',
	label: i18n.t('settings_tab.encounter.in_water.label'),
	labelTooltip: i18n.t('settings_tab.encounter.in_water.tooltip'),
	layout: 'inline',
	size: 'xs',
	reverse: true,
	storeField: 'encounter:*',
	getValue: (subject: Encounter) => subject.getInWater(),
	setValue: (subject: Encounter, newValue: boolean) => {
		trackEvent({ action: 'settings', category: 'area', label: 'in_water', value: newValue });
		subject.setInWater(newValue);
	},
});

/** Matches no option, so the field shows its placeholder. */
const MIXED = -1;

const sharedValue = (targets: ReadonlyArray<Target>, read: (target: Target) => number): number => {
	const values = new Set(targets.map(read));
	return values.size === 1 ? [...values][0] : MIXED;
};

const modifyTargets = (encounter: Encounter, modify: (target: Target) => void) =>
	encounter.setTargets(
		encounter.getTargets().map(target => {
			const clone = Target.clone(target);
			modify(clone);
			return clone;
		}),
	);

export const mobTypeConfig = (): ChoiceFieldConfig<Encounter> => ({
	id: 'encounter-mob-type',
	label: i18n.t('settings_tab.encounter.mob_type.label'),
	labelTooltip: i18n.t('settings_tab.encounter.mob_type.all_targets_tooltip'),
	extraClassNames: ['w-full'],
	values: mobTypeEnumValues,
	storeField: 'encounter:targets',
	getValue: (subject: Encounter) => sharedValue(subject.getTargets(), targetMobType),
	setValue: (subject: Encounter, newValue: number) => {
		trackEvent({ action: 'settings', category: 'targets', label: 'mob_type', value: newValue });
		modifyTargets(subject, target => setMobType(target, newValue));
	},
});

/** Offers the families of the mob type every target shares, and the family they share when that type does not hold it. */
export const creatureFamilyConfig = (targets: ReadonlyArray<Target>): ChoiceFieldConfig<Encounter> => {
	const mobType = sharedValue(targets, targetMobType);
	const families = mobType === MIXED ? [] : creatureFamiliesOf(mobType);
	const family = sharedValue(targets, target => target.creatureFamily);
	return {
		id: 'encounter-creature-family',
		label: i18n.t('settings_tab.encounter.creature_family.label'),
		labelTooltip: i18n.t('settings_tab.encounter.creature_family.all_targets_tooltip'),
		extraClassNames: ['w-full'],
		values: distinct([CreatureFamily.CreatureFamilyUnknown, ...families, ...(family === MIXED ? [] : [family])]).map(value => ({
			name: translateCreatureFamily(value),
			value,
		})),
		storeField: 'encounter:targets',
		getValue: (subject: Encounter) => sharedValue(subject.getTargets(), target => target.creatureFamily),
		setValue: (subject: Encounter, newValue: number) => {
			trackEvent({ action: 'settings', category: 'targets', label: 'creature_family', value: newValue });
			modifyTargets(subject, target => {
				// A target without a mob type reads as the one its family implies.
				target.mobType = targetMobType(target);
				target.creatureFamily = newValue;
			});
		},
		enableWhen: () => families.length > 0,
	};
};
