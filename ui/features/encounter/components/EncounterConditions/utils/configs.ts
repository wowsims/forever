import type { BooleanPickerConfig, ChoiceFieldConfig, MultiComboBoxConfig } from '@features/inputs/configs';
import { AreaType, CreatureFamily, MobType, type Target } from '@generated/proto/common';
import { InstanceType } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { translateAreaType } from '@i18n/localization';
import { targetMobType } from '@sim/proto/target';
import { type Encounter, SEASONS, TIMES_OF_DAY } from '@sim/raid/encounter';

import { trackEvent } from '../../../../../tracking/utils';
import { modifyTargets, setMobType } from '../../../model/conditions';
import { creatureFamilyValues, mobTypeEnumValues } from '../../TargetsPicker/utils/configs';

// The zone list's headings, in the order the list shows them.
const ZONE_GROUPS = ['raids', 'dungeons', 'battlegrounds', 'zones'] as const;

const zoneGroup = (instanceType: InstanceType): (typeof ZONE_GROUPS)[number] => {
	switch (instanceType) {
		case InstanceType.InstanceTypeRaid:
			return 'raids';
		case InstanceType.InstanceTypeDungeon:
			return 'dungeons';
		case InstanceType.InstanceTypeBattleground:
		case InstanceType.InstanceTypeArena:
			return 'battlegrounds';
		default:
			return 'zones';
	}
};

export const zoneConfig = (encounter: Encounter): MultiComboBoxConfig<Encounter> => {
	const listed = encounter.sim.db.getAllZones().filter(zone => zone.areaTypes.length > 0);
	const byId = new Map(listed.map(zone => [zone.id, zone]));
	// An area lists right under the zone it lies in, when that zone lists under the same heading.
	const zones = listed
		.map(zone => {
			const group = zoneGroup(zone.instanceType);
			const parent = byId.get(zone.parentZoneId);
			const nested = parent !== undefined && zoneGroup(parent.instanceType) === group;
			return { zone, group, nested, top: nested ? parent : zone };
		})
		.sort(
			(a, b) =>
				ZONE_GROUPS.indexOf(a.group) - ZONE_GROUPS.indexOf(b.group) ||
				a.top.name.localeCompare(b.top.name) ||
				Number(a.nested) - Number(b.nested) ||
				a.zone.name.localeCompare(b.zone.name),
		);
	return {
		id: 'encounter-zone',
		label: i18n.t('settings_tab.encounter.zone.label'),
		labelTooltip: i18n.t('settings_tab.encounter.zone.tooltip'),
		emptyText: i18n.t('settings_tab.encounter.zone.empty'),
		openLabel: i18n.t('settings_tab.encounter.zone.open'),
		single: true,
		values: [
			{ name: i18n.t('common.custom'), value: 0 },
			...zones.map(({ zone, group, nested }) => ({
				name: zone.name,
				value: zone.id,
				group: i18n.t(`settings_tab.encounter.zone.groups.${group}`),
				nested,
			})),
		],
		storeField: 'encounter:*',
		getValue: (subject: Encounter) => [subject.getZoneId()],
		setValue: (subject: Encounter, [newValue]: Array<number>) => {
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

export const mobTypeConfig = (): ChoiceFieldConfig<Encounter> => ({
	id: 'encounter-mob-type',
	label: i18n.t('settings_tab.encounter.mob_type.label'),
	labelTooltip: i18n.t('settings_tab.encounter.mob_type.tooltip'),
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
	const family = sharedValue(targets, target => target.creatureFamily);
	const values = creatureFamilyValues(mobType === MIXED ? MobType.MobTypeUnknown : mobType, family === MIXED ? CreatureFamily.CreatureFamilyUnknown : family);
	return {
		id: 'encounter-creature-family',
		label: i18n.t('settings_tab.encounter.creature_family.label'),
		labelTooltip: i18n.t('settings_tab.encounter.creature_family.tooltip'),
		extraClassNames: ['w-full'],
		values,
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
		enableWhen: () => values.length > 1,
	};
};
