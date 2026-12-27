import { creatureFamilyValues, mobTypeEnumValues, setMobType } from '@features/encounter/model/conditions';
import type { BooleanPickerConfig, ChoiceFieldConfig, NumberFieldConfig } from '@features/inputs/configs';
import type { ListItemsConfig } from '@features/inputs/hooks/useListItems';
import { Class, InputType, SpellSchool, Stat, Target as TargetProto, TargetInput } from '@generated/proto/common';
import i18n from '@i18n/config';
import { getClassI18nKey } from '@i18n/entity_mapping';
import { tankIndexOptions, translateClass, translateSpellSchool, translateStat } from '@i18n/localization';
import { CREATURE_ARMOR_BY_CLASS } from '@sim/proto/sim_tables_auto_gen';
import { Encounter } from '@sim/raid/encounter';
import { subscribeEncounterField } from '@sim/state/subscriptions';
import { distinct } from '@sim/utils/collections';

import { trackEvent } from '../../../../../tracking/utils';
import { ENEMY_SIDES, plannerText } from '../../EncounterPlanner/utils/configs';

export type TargetSection = 'basics' | 'resistances' | 'melee';

export const ALL_TARGET_STATS: Array<{ stat: Stat; tooltip: string; section: TargetSection; school?: SpellSchool }> = [
	{ stat: Stat.StatHealth, tooltip: '', section: 'basics' },
	{ stat: Stat.StatArmor, tooltip: '', section: 'basics' },
	{ stat: Stat.StatArcaneResistance, tooltip: '', section: 'resistances', school: SpellSchool.SpellSchoolArcane },
	{ stat: Stat.StatFireResistance, tooltip: '', section: 'resistances', school: SpellSchool.SpellSchoolFire },
	{ stat: Stat.StatFrostResistance, tooltip: '', section: 'resistances', school: SpellSchool.SpellSchoolFrost },
	{ stat: Stat.StatNatureResistance, tooltip: '', section: 'resistances', school: SpellSchool.SpellSchoolNature },
	{ stat: Stat.StatShadowResistance, tooltip: '', section: 'resistances', school: SpellSchool.SpellSchoolShadow },
	{ stat: Stat.StatAttackPower, tooltip: '', section: 'melee' },
	{ stat: Stat.StatBlockValue, tooltip: '', section: 'melee' },
];

const spellSchoolValues = [
	SpellSchool.SpellSchoolPhysical,
	SpellSchool.SpellSchoolArcane,
	SpellSchool.SpellSchoolFire,
	SpellSchool.SpellSchoolFrost,
	SpellSchool.SpellSchoolHoly,
	SpellSchool.SpellSchoolNature,
	SpellSchool.SpellSchoolShadow,
].map(value => ({ name: translateSpellSchool(value), value }));

const targetId = (idPrefix: string, name: string) => `${idPrefix}-picker-${name}`;

/** What the field configs read and write: one target, wherever it lives. */
export interface TargetFieldContext {
	/** Starts every field id, so two pickers on a page never share one. */
	idPrefix: string;
	getTarget: () => TargetProto;
	modifyTarget: (edit: (target: TargetProto) => void) => void;
}

/** An encounter's target, which the NPC and preset fields also need the encounter for. */
export interface EncounterTargetFieldContext extends TargetFieldContext {
	encounter: Encounter;
	targetIndex: number;
}

export const encounterTargetContext = (encounter: Encounter, targetIndex: number, idPrefix: string): EncounterTargetFieldContext => ({
	encounter,
	targetIndex,
	idPrefix,
	getTarget: () => encounter.getTarget(targetIndex) || TargetProto.create(),
	modifyTarget: edit => encounter.modifyTarget(targetIndex, edit),
});

// The encounter's target list. The first target is never removed, so the list never runs empty.
export const targetsListConfig = (): ListItemsConfig<Encounter, TargetProto> => ({
	storeSubscribe: (subject: Encounter) => subscribeEncounterField(subject, 'targets'),
	getValue: (subject: Encounter) => subject.getTargets().slice(),
	setValue: (subject: Encounter, newValue: Array<TargetProto>) => {
		trackEvent({
			action: 'settings',
			category: 'encounter',
			label: newValue.length > subject.getTargets().length ? 'add-target' : 'remove-target',
		});
		subject.setTargets(newValue);
	},
	newItem: () => Encounter.defaultTargetProto(),
	minimumItems: 1,
});

export const npcConfig = ({ encounter, targetIndex, idPrefix, getTarget }: EncounterTargetFieldContext): ChoiceFieldConfig<null> => {
	const presetTargets = encounter.sim.db.getAllPresetTargets();
	return {
		id: targetId(idPrefix, 'npc'),
		label: i18n.t('settings_tab.encounter.npc.label'),
		labelTooltip: i18n.t('settings_tab.encounter.npc.tooltip'),
		values: [{ name: i18n.t('common.custom'), value: -1 }].concat(presetTargets.map((preset, index) => ({ name: preset.path, value: index }))),
		// A target keeps its NPC under a name of its own, as the planner's "Raid Target (2)", at a place of its own and with its inputs edited.
		getValue: () =>
			presetTargets.findIndex(({ target }) => {
				if (!target) return false;
				const { name, standsAt, side, targetInputs } = target;
				return TargetProto.equals({ ...getTarget(), name, standsAt, side, targetInputs }, target);
			}),
		setValue: (_: null, newValue: number) => {
			if (newValue === -1) return;
			const preset = presetTargets[newValue];
			trackEvent({ action: 'settings', category: 'targets', label: 'preset', value: preset.target?.name || preset.path });
			encounter.applyPresetTarget(preset, targetIndex);
		},
	};
};

export const presetTargetConfig = ({ encounter, idPrefix, getTarget, modifyTarget }: EncounterTargetFieldContext): ChoiceFieldConfig<null> => {
	const presetTargets = encounter.sim.db.getAllPresetTargets();
	const byNpcId = distinct(presetTargets, (a, b) => a.target?.id === b.target?.id);
	return {
		id: targetId(idPrefix, 'preset-target'),
		label: i18n.t('settings_tab.encounter.preset_target.label'),
		labelTooltip: i18n.t('settings_tab.encounter.preset_target.tooltip'),
		values: [{ name: i18n.t('common.none'), value: 0 }].concat(byNpcId.map(preset => ({ name: preset.path, value: preset.target!.id }))),
		getValue: () => getTarget().id,
		setValue: (_: null, newValue: number) => {
			modifyTarget(target => {
				target.id = newValue;
				// The sim picks the target's AI by id, and the AI reads its inputs by index.
				const inputs = byNpcId.find(preset => preset.target?.id === newValue)?.target?.targetInputs ?? [];
				target.targetInputs = inputs.map(input => TargetInput.clone(input));
				trackEvent({ action: 'settings', category: 'targets', label: 'preset_target', value: target.name });
			});
		},
	};
};

export const levelConfig = ({ idPrefix, getTarget, modifyTarget }: TargetFieldContext): ChoiceFieldConfig<null> => ({
	id: targetId(idPrefix, 'level'),
	label: i18n.t('settings_tab.encounter.level'),
	values: [63, 62, 61, 60].map(value => ({ name: String(value), value })),
	getValue: () => getTarget().level,
	setValue: (_: null, newValue: number) => {
		trackEvent({ action: 'settings', category: 'targets', label: 'level', value: newValue });
		modifyTarget(target => {
			target.level = newValue;
			setCreatureArmor(target);
		});
	},
});

const unitClassOf = (target: TargetProto) => (CREATURE_ARMOR_BY_CLASS[target.unitClass] ? target.unitClass : Class.ClassWarrior);

/** The armor a creature of the target's level and class has. */
const setCreatureArmor = (target: TargetProto) => {
	const armor = CREATURE_ARMOR_BY_CLASS[unitClassOf(target)]?.[target.level];
	if (armor !== undefined) target.stats[Stat.StatArmor] = armor;
};

const unitClassValues = Object.keys(CREATURE_ARMOR_BY_CLASS).map(key => {
	const value = Number(key) as Class;
	return { name: translateClass(getClassI18nKey(value)), value };
});

export const unitClassConfig = ({ idPrefix, getTarget, modifyTarget }: TargetFieldContext): ChoiceFieldConfig<null> => ({
	id: targetId(idPrefix, 'unit-class'),
	label: i18n.t('settings_tab.encounter.unit_class.label'),
	labelTooltip: i18n.t('settings_tab.encounter.unit_class.tooltip'),
	values: unitClassValues,
	getValue: () => unitClassOf(getTarget()),
	setValue: (_: null, newValue: number) => {
		trackEvent({ action: 'settings', category: 'targets', label: 'unit_class', value: newValue });
		modifyTarget(target => {
			// A warrior stays unset, so a preset target still reads as that preset.
			target.unitClass = newValue === Class.ClassWarrior ? Class.ClassUnknown : newValue;
			setCreatureArmor(target);
		});
	},
});

export const mobTypeConfig = ({ idPrefix, getTarget, modifyTarget }: TargetFieldContext): ChoiceFieldConfig<null> => ({
	id: targetId(idPrefix, 'mob-type'),
	label: i18n.t('settings_tab.encounter.mob_type.label'),
	labelTooltip: i18n.t('settings_tab.encounter.mob_type.tooltip'),
	values: mobTypeEnumValues,
	getValue: () => getTarget().mobType,
	setValue: (_: null, newValue: number) => {
		trackEvent({ action: 'settings', category: 'targets', label: 'mob_type', value: newValue });
		modifyTarget(target => setMobType(target, newValue));
	},
});

export const creatureFamilyConfig = (
	{ idPrefix, getTarget, modifyTarget }: TargetFieldContext,
	{ mobType, creatureFamily }: TargetProto,
): ChoiceFieldConfig<null> => {
	const values = creatureFamilyValues(mobType, creatureFamily);
	return {
		id: targetId(idPrefix, 'creature-family'),
		label: i18n.t('settings_tab.encounter.creature_family.label'),
		labelTooltip: i18n.t('settings_tab.encounter.creature_family.tooltip'),
		values,
		getValue: () => getTarget().creatureFamily,
		setValue: (_: null, newValue: number) => {
			trackEvent({ action: 'settings', category: 'targets', label: 'creature_family', value: newValue });
			modifyTarget(target => {
				target.creatureFamily = newValue;
			});
		},
		enableWhen: () => values.length > 1,
	};
};

export const tankIndexConfig = ({ idPrefix, getTarget, modifyTarget }: TargetFieldContext): ChoiceFieldConfig<null> => ({
	id: targetId(idPrefix, 'tanked-by'),
	label: i18n.t('settings_tab.encounter.tanked_by.label'),
	labelTooltip: i18n.t('settings_tab.encounter.tanked_by.tooltip'),
	values: tankIndexOptions(),
	getValue: () => getTarget().tankIndex,
	setValue: (_: null, newValue: number) => {
		trackEvent({ action: 'settings', category: 'targets', label: 'tank_index', value: newValue });
		modifyTarget(target => {
			target.tankIndex = newValue;
		});
	},
});

export const statConfig = ({ idPrefix, getTarget, modifyTarget }: TargetFieldContext, stat: Stat, tooltip: string) =>
	({
		id: `${idPrefix}-picker-stats-${stat}`,
		label: translateStat(stat),
		labelTooltip: tooltip,
		getValue: () => getTarget().stats[stat],
		setValue: (_: null, newValue: number) => {
			modifyTarget(target => {
				target.stats[stat] = newValue;
			});
		},
	}) satisfies NumberFieldConfig<null>;

/** Its yards from the player as it appears. Blank is 0, which stands it beside the boss, or an add where its wave's distance puts it. */
export const standsAtConfig = ({ idPrefix, getTarget, modifyTarget }: TargetFieldContext): NumberFieldConfig<null> => ({
	id: targetId(idPrefix, 'stands-at'),
	label: i18n.t('settings_tab.encounter.stands_at.label'),
	labelTooltip: i18n.t('settings_tab.encounter.stands_at.tooltip'),
	float: true,
	positive: true,
	showZeroes: false,
	getValue: () => getTarget().standsAt,
	setValue: (_: null, newValue: number) => {
		trackEvent({ action: 'settings', category: 'targets', label: 'stands_at', value: newValue });
		modifyTarget(target => {
			target.standsAt = newValue;
		});
	},
});

/** The side of the player on which it stands that far off. */
export const sideConfig = ({ idPrefix, getTarget, modifyTarget }: TargetFieldContext): ChoiceFieldConfig<null> => ({
	id: targetId(idPrefix, 'side'),
	label: plannerText('fields.side'),
	labelTooltip: plannerText('tooltips.side'),
	values: ENEMY_SIDES.map(([value, name]) => ({ name: plannerText(`sides.${name}`), value })),
	getValue: () => getTarget().side,
	setValue: (_: null, newValue: number) => {
		trackEvent({ action: 'settings', category: 'targets', label: 'side', value: newValue });
		modifyTarget(target => {
			target.side = newValue;
		});
	},
});

interface NumberField {
	name: string;
	key: string;
	label: string;
	float?: boolean;
	get: (target: TargetProto) => number;
	set: (target: TargetProto, value: number) => void;
}

const NUMBER_FIELDS: Array<NumberField> = [
	{
		name: 'swing-speed',
		key: 'swing_speed',
		label: 'swing_speed',
		float: true,
		get: target => target.swingSpeed,
		set: (target, value) => {
			target.swingSpeed = value;
		},
	},
	{
		name: 'min-base-damage',
		key: 'min_base_damage',
		label: 'min_base_damage',
		get: target => target.minBaseDamage,
		set: (target, value) => {
			target.minBaseDamage = value;
		},
	},
	{
		name: 'damage-spread',
		key: 'damage_spread',
		label: 'damage_spread',
		float: true,
		get: target => target.damageSpread,
		set: (target, value) => {
			target.damageSpread = value;
		},
	},
];

export const numberConfigs = ({ idPrefix, getTarget, modifyTarget }: TargetFieldContext): Array<NumberFieldConfig<null>> =>
	NUMBER_FIELDS.map(field => ({
		id: targetId(idPrefix, field.name),
		label: i18n.t(`settings_tab.encounter.${field.key}.label`),
		labelTooltip: i18n.t(`settings_tab.encounter.${field.key}.tooltip`),
		float: field.float,
		getValue: () => field.get(getTarget()),
		setValue: (_: null, newValue: number) => {
			trackEvent({ action: 'settings', category: 'targets', label: field.label, value: newValue });
			modifyTarget(target => field.set(target, newValue));
		},
	}));

interface BooleanField {
	name: string;
	key: string;
	label: string;
	get: (target: TargetProto) => boolean;
	set: (target: TargetProto, value: boolean) => void;
	enabledWhen?: (target: TargetProto) => boolean;
}

const BOOLEAN_FIELDS: Array<BooleanField> = [
	{
		name: 'dual-wield',
		key: 'dual_wield',
		label: 'dual_wield',
		get: target => target.dualWield,
		set: (target, value) => {
			target.dualWield = value;
		},
	},
	{
		name: 'dw-miss-penalty',
		key: 'dual_wield_penalty',
		label: 'dual_wield_penalty',
		get: target => target.dualWieldPenalty,
		set: (target, value) => {
			target.dualWieldPenalty = value;
		},
		enabledWhen: target => target.dualWield,
	},
	{
		name: 'parry-haste',
		key: 'parry_haste',
		label: 'parry_haste',
		get: target => target.parryHaste,
		set: (target, value) => {
			target.parryHaste = value;
		},
	},
	{
		name: 'can-crush',
		key: 'can_crush',
		label: 'can_crush',
		get: target => target.canCrush,
		set: (target, value) => {
			target.canCrush = value;
		},
	},
];

const booleanConfig = ({ idPrefix, getTarget, modifyTarget }: TargetFieldContext, field: BooleanField): BooleanPickerConfig<null> => ({
	id: targetId(idPrefix, field.name),
	label: i18n.t(`settings_tab.encounter.${field.key}.label`),
	labelTooltip: i18n.t(`settings_tab.encounter.${field.key}.tooltip`),
	layout: 'inline',
	reverse: true,
	getValue: () => field.get(getTarget()),
	setValue: (_: null, newValue: boolean) => {
		trackEvent({ action: 'settings', category: 'targets', label: field.label, value: newValue });
		modifyTarget(target => field.set(target, newValue));
	},
	...(field.enabledWhen ? { enableWhen: () => field.enabledWhen!(getTarget()) } : {}),
});

export const booleanConfigs = (context: TargetFieldContext): Array<BooleanPickerConfig<null>> => BOOLEAN_FIELDS.map(field => booleanConfig(context, field));

const IDENTITY_FLAG_FIELDS: Array<BooleanField> = [
	{
		name: 'bleed-immune',
		key: 'bleed_immune',
		label: 'bleed_immune',
		get: target => target.bleedImmune,
		set: (target, value) => {
			target.bleedImmune = value;
		},
	},
	{
		name: 'mounted',
		key: 'mounted',
		label: 'mounted',
		get: target => target.mounted,
		set: (target, value) => {
			target.mounted = value;
		},
	},
];

export const identityFlagConfigs = (context: TargetFieldContext): Array<BooleanPickerConfig<null>> =>
	IDENTITY_FLAG_FIELDS.map(field => booleanConfig(context, field));

export const spellSchoolConfig = ({ idPrefix, getTarget, modifyTarget }: TargetFieldContext): ChoiceFieldConfig<null> => ({
	id: targetId(idPrefix, 'spell-school'),
	label: i18n.t('settings_tab.encounter.spell_school.label'),
	labelTooltip: i18n.t('settings_tab.encounter.spell_school.tooltip'),
	values: spellSchoolValues,
	getValue: () => getTarget().spellSchool,
	setValue: (_: null, newValue: number) => {
		trackEvent({ action: 'settings', category: 'targets', label: 'spell_school', value: newValue });
		modifyTarget(target => {
			target.spellSchool = newValue;
		});
	},
});

export type TargetInputField =
	| { kind: 'number'; config: NumberFieldConfig<null> }
	| { kind: 'boolean'; config: BooleanPickerConfig<null> }
	| { kind: 'choice'; config: ChoiceFieldConfig<null> };

/** The fields of the inputs the target's preset declares, without those whose `shownBy` input is off. */
export const targetInputFields = ({ idPrefix, getTarget, modifyTarget }: TargetFieldContext): Array<TargetInputField> => {
	const inputs = getTarget().targetInputs;
	const isShown = ({ shownBy }: TargetInput) => !shownBy || inputs.some(other => other.label === shownBy && other.boolValue);
	return inputs.flatMap((input, index): Array<TargetInputField> => {
		if (!isShown(input)) return [];
		const frame = { id: targetId(idPrefix, `input-${index}`), label: input.label, labelTooltip: input.tooltip };
		const write = (value: number | boolean, edit: (input: TargetInput) => void) => {
			trackEvent({ action: 'settings', category: 'targets', label: input.label, value });
			modifyTarget(target => edit(target.targetInputs[index]));
		};
		switch (input.inputType) {
			case InputType.Number:
				return [
					{
						kind: 'number',
						config: {
							...frame,
							float: true,
							getValue: () => input.numberValue,
							setValue: (_: null, value: number) => write(value, input => (input.numberValue = value)),
						},
					},
				];
			case InputType.Bool:
				return [
					{
						kind: 'boolean',
						config: {
							...frame,
							getValue: () => input.boolValue,
							setValue: (_: null, value: boolean) => write(value, input => (input.boolValue = value)),
						},
					},
				];
			case InputType.Enum:
				return [
					{
						kind: 'choice',
						config: {
							...frame,
							values: input.enumOptions.map((name, value) => ({ name, value })),
							getValue: () => input.enumValue,
							setValue: (_: null, value: number) => write(value, input => (input.enumValue = value)),
						},
					},
				];
		}
	});
};
