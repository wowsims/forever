import { creatureFamilyValues, mobTypeEnumValues, setMobType } from '@features/encounter/model/conditions';
import type { BooleanPickerConfig, ChoiceFieldConfig, NumberFieldConfig } from '@features/inputs/configs';
import type { ListItemsConfig } from '@features/inputs/hooks/useListItems';
import { Class, EnemySide, InputType, SpellSchool, Stat, Target as TargetProto, TargetInput } from '@generated/proto/common';
import i18n from '@i18n/config';
import { getClassI18nKey } from '@i18n/entity_mapping';
import { tankIndexOptions, translateClass, translateEnemySide, translateSpellSchool, translateStat } from '@i18n/localization';
import { CREATURE_ARMOR_BY_CLASS } from '@sim/proto/sim_tables_auto_gen';
import { Encounter } from '@sim/raid/encounter';
import { subscribeEncounterField } from '@sim/state/subscriptions';
import { distinct, getEnumValues } from '@sim/utils/collections';

import { trackEvent } from '../../../../../tracking/utils';
import { plannerText } from '../../../utils/configs';

export type TargetSection = 'basics' | 'resistances' | 'melee';

export const ALL_TARGET_STATS: Array<{ stat: Stat; section: TargetSection; school?: SpellSchool }> = [
	{ stat: Stat.StatHealth, section: 'basics' },
	{ stat: Stat.StatArmor, section: 'basics' },
	{ stat: Stat.StatArcaneResistance, section: 'resistances', school: SpellSchool.SpellSchoolArcane },
	{ stat: Stat.StatFireResistance, section: 'resistances', school: SpellSchool.SpellSchoolFire },
	{ stat: Stat.StatFrostResistance, section: 'resistances', school: SpellSchool.SpellSchoolFrost },
	{ stat: Stat.StatNatureResistance, section: 'resistances', school: SpellSchool.SpellSchoolNature },
	{ stat: Stat.StatShadowResistance, section: 'resistances', school: SpellSchool.SpellSchoolShadow },
	{ stat: Stat.StatAttackPower, section: 'melee' },
	{ stat: Stat.StatBlockValue, section: 'melee' },
];

const spellSchoolValues = getEnumValues<SpellSchool>(SpellSchool).map(value => ({ name: translateSpellSchool(value), value }));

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

export const tankIndexConfig = (context: TargetFieldContext): ChoiceFieldConfig<null> => ({
	...fieldConfig<number>(context, { id: 'tanked-by', key: 'tanked_by', tracked: 'tank_index', field: 'tankIndex' }),
	values: tankIndexOptions(),
});

export const statConfig = ({ idPrefix, getTarget, modifyTarget }: TargetFieldContext, stat: Stat) =>
	({
		id: `${idPrefix}-picker-stats-${stat}`,
		label: translateStat(stat),
		getValue: () => getTarget().stats[stat],
		setValue: (_: null, newValue: number) => {
			modifyTarget(target => {
				target.stats[stat] = newValue;
			});
		},
	}) satisfies NumberFieldConfig<null>;

/** Its yards from the player as it appears. Blank is 0, which stands it beside the boss, or an add where its wave's distance puts it. */
export const standsAtConfig = (context: TargetFieldContext): NumberFieldConfig<null> => ({
	...fieldConfig<number>(context, { id: 'stands-at', key: 'stands_at', field: 'standsAt' }),
	float: true,
	positive: true,
	showZeroes: false,
});

/** The side of the player on which it stands that far off. */
export const sideConfig = ({ idPrefix, getTarget, modifyTarget }: TargetFieldContext): ChoiceFieldConfig<null> => ({
	id: targetId(idPrefix, 'side'),
	label: plannerText('fields.side'),
	labelTooltip: plannerText('tooltips.side'),
	values: getEnumValues<EnemySide>(EnemySide).map(value => ({ name: translateEnemySide(value), value })),
	getValue: () => getTarget().side,
	setValue: (_: null, newValue: number) => {
		trackEvent({ action: 'settings', category: 'targets', label: 'side', value: newValue });
		modifyTarget(target => {
			target.side = newValue;
		});
	},
});

type FieldOf<V> = { [K in keyof TargetProto]-?: TargetProto[K] extends V ? K : never }[keyof TargetProto];

interface TargetField<V> {
	id: string;
	/** Its label and tooltip in the locale. */
	key: string;
	/** What an edit is tracked as, when not by its key. */
	tracked?: string;
	field: FieldOf<V>;
}

const fieldConfig = <V extends number | boolean>(
	{ idPrefix, getTarget, modifyTarget }: TargetFieldContext,
	{ id, key, tracked = key, field }: TargetField<V>,
) => ({
	id: targetId(idPrefix, id),
	label: i18n.t(`settings_tab.encounter.${key}.label`),
	labelTooltip: i18n.t(`settings_tab.encounter.${key}.tooltip`),
	getValue: () => getTarget()[field] as unknown as V,
	setValue: (_: null, newValue: V) => {
		trackEvent({ action: 'settings', category: 'targets', label: tracked, value: newValue });
		modifyTarget(target => {
			(target[field] as unknown as V) = newValue;
		});
	},
});

const NUMBER_FIELDS: Array<TargetField<number> & { float?: boolean }> = [
	{ id: 'swing-speed', key: 'swing_speed', field: 'swingSpeed', float: true },
	{ id: 'min-base-damage', key: 'min_base_damage', field: 'minBaseDamage' },
	{ id: 'damage-spread', key: 'damage_spread', field: 'damageSpread', float: true },
];

export const numberConfigs = (context: TargetFieldContext): Array<NumberFieldConfig<null>> =>
	NUMBER_FIELDS.map(field => ({ ...fieldConfig(context, field), float: field.float }));

type BooleanField = TargetField<boolean> & { enabledBy?: FieldOf<boolean> };

const BOOLEAN_FIELDS: Array<BooleanField> = [
	{ id: 'dual-wield', key: 'dual_wield', field: 'dualWield' },
	{ id: 'dw-miss-penalty', key: 'dual_wield_penalty', field: 'dualWieldPenalty', enabledBy: 'dualWield' },
	{ id: 'parry-haste', key: 'parry_haste', field: 'parryHaste' },
	{ id: 'can-crush', key: 'can_crush', field: 'canCrush' },
];

const IDENTITY_FLAG_FIELDS: Array<BooleanField> = [
	{ id: 'bleed-immune', key: 'bleed_immune', field: 'bleedImmune' },
	{ id: 'mounted', key: 'mounted', field: 'mounted' },
];

const flagConfigs = (context: TargetFieldContext, fields: Array<BooleanField>): Array<BooleanPickerConfig<null>> =>
	fields.map(({ enabledBy, ...field }) => ({
		...fieldConfig(context, field),
		...(enabledBy ? { enableWhen: () => context.getTarget()[enabledBy] } : {}),
	}));

export const booleanConfigs = (context: TargetFieldContext) => flagConfigs(context, BOOLEAN_FIELDS);

export const identityFlagConfigs = (context: TargetFieldContext) => flagConfigs(context, IDENTITY_FLAG_FIELDS);

export const spellSchoolConfig = (context: TargetFieldContext): ChoiceFieldConfig<null> => ({
	...fieldConfig<number>(context, { id: 'spell-school', key: 'spell_school', field: 'spellSchool' }),
	values: spellSchoolValues,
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
