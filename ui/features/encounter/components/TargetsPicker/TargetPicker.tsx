import { ConnectedBooleanPicker } from '@features/inputs/components/ConnectedBooleanPicker';
import { ConnectedChoiceField } from '@features/inputs/components/ConnectedChoiceField';
import { ConnectedNumberField } from '@features/inputs/components/ConnectedTextField';
import { SpellSchool, Stat, Target as TargetProto } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateSpellSchool } from '@i18n/localization';
import { useDisplayMetrics } from '@sim/hooks/useDisplayMetrics';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import type { Encounter } from '@sim/raid/encounter';
import { subscribeEncounterField } from '@sim/state/subscriptions';
import { Field } from '@ui-kit/Field';
import { FieldGrid } from '@ui-kit/FieldGrid';
import clsx from 'clsx';
import { type ReactNode, useMemo } from 'react';

import { TargetInputsPicker } from './TargetInputsPicker';
import {
	aiConfig,
	bleedImmuneConfig,
	booleanConfigs,
	creatureFamilyConfig,
	levelConfig,
	mobTypeConfig,
	npcConfig,
	numberConfigs,
	spellSchoolConfig,
	statConfig,
	tankIndexConfig,
	type TargetFieldContext,
} from './utils/configs';

export interface TargetPickerViewProps {
	/** Who the target is: NPC preset, AI, mob type, creature family, level, tank and the target's own inputs. */
	identity: ReactNode;
	identityFlags: ReactNode;
	/** Health, armor and, in a threat sim, block value. */
	defenses: ReactNode;
	resistances: ReactNode;
	/** The fields only a threat sim reads; without them the other two groups share the width. */
	attacks?: ReactNode;
	attackFlags?: ReactNode;
}

const TargetPickerGroup = ({ title, children }: { title: string; children: ReactNode }) => (
	<section data-testid="target-picker-section" className="flex min-w-0 flex-col gap-2">
		<h4 className="border-b border-border-muted pb-1 text-2xs font-semibold tracking-wide text-muted uppercase">{title}</h4>
		{children}
	</section>
);

// The on/off settings get rows of their own, two to a row, so a checkbox never sits beside a field.
const TargetPickerFlags = ({ children }: { children: ReactNode }) => <div className="grid grid-cols-2 gap-2">{children}</div>;

export const TargetPickerView = ({ identity, identityFlags, defenses, resistances, attacks, attackFlags }: TargetPickerViewProps) => (
	<Field testId="target-picker-root" className={clsx('grid grid-cols-1 gap-4', attacks ? 'xl:grid-cols-3' : 'xl:grid-cols-2')}>
		<TargetPickerGroup title={i18n.t('settings_tab.encounter.target')}>
			<FieldGrid>{identity}</FieldGrid>
			<TargetPickerFlags>{identityFlags}</TargetPickerFlags>
		</TargetPickerGroup>
		<TargetPickerGroup title={i18n.t('settings_tab.encounter.groups.defenses')}>
			<FieldGrid>{defenses}</FieldGrid>
			<span className="text-2xs text-muted">{i18n.t('settings_tab.encounter.groups.resistances')}</span>
			<div className="grid grid-cols-5 gap-2">{resistances}</div>
		</TargetPickerGroup>
		{attacks && (
			<TargetPickerGroup title={i18n.t('settings_tab.encounter.groups.attacks')}>
				<FieldGrid>{attacks}</FieldGrid>
				<TargetPickerFlags>{attackFlags}</TargetPickerFlags>
			</TargetPickerGroup>
		)}
	</Field>
);

const RESISTANCE_SCHOOLS = [
	[Stat.StatArcaneResistance, SpellSchool.SpellSchoolArcane],
	[Stat.StatFireResistance, SpellSchool.SpellSchoolFire],
	[Stat.StatFrostResistance, SpellSchool.SpellSchoolFrost],
	[Stat.StatNatureResistance, SpellSchool.SpellSchoolNature],
	[Stat.StatShadowResistance, SpellSchool.SpellSchoolShadow],
] as const;

export interface TargetPickerProps {
	encounter: Encounter;
	targetIndex: number;
}

export const TargetPicker = ({ encounter, targetIndex }: TargetPickerProps) => {
	const { threat: showThreatMetrics } = useDisplayMetrics(encounter.sim);
	const context = useMemo(
		(): TargetFieldContext => ({
			encounter,
			targetIndex,
			getTarget: () => encounter.getTarget(targetIndex) || TargetProto.create(),
		}),
		[encounter, targetIndex],
	);

	const npc = useMemo(() => npcConfig(context), [context]);
	const ai = useMemo(() => aiConfig(context), [context]);
	const level = useMemo(() => levelConfig(context), [context]);
	const mobType = useMemo(() => mobTypeConfig(context), [context]);
	const targetMobType = useStoreSubscribe(subscribeEncounterField(encounter, 'targets'), () => context.getTarget().mobType);
	const creatureFamily = useMemo(() => creatureFamilyConfig(context, targetMobType), [context, targetMobType]);
	const tankIndex = useMemo(() => tankIndexConfig(context), [context]);
	const defenses = useMemo(
		() => [Stat.StatHealth, Stat.StatArmor, ...(showThreatMetrics ? [Stat.StatBlockValue] : [])].map(stat => statConfig(context, stat)),
		[context, showThreatMetrics],
	);
	const resistances = useMemo(() => RESISTANCE_SCHOOLS.map(([stat, school]) => statConfig(context, stat, translateSpellSchool(school))), [context]);
	const attackPower = useMemo(() => statConfig(context, Stat.StatAttackPower), [context]);
	const numbers = useMemo(() => numberConfigs(context), [context]);
	const booleans = useMemo(() => booleanConfigs(context), [context]);
	const bleedImmune = useMemo(() => bleedImmuneConfig(context), [context]);
	const spellSchool = useMemo(() => spellSchoolConfig(context), [context]);

	return (
		<TargetPickerView
			identity={
				<>
					<ConnectedChoiceField modObject={null} config={npc} />
					<ConnectedChoiceField modObject={null} config={ai} />
					<ConnectedChoiceField modObject={null} config={mobType} />
					<ConnectedChoiceField modObject={null} config={creatureFamily} />
					<ConnectedChoiceField modObject={null} config={level} />
					{showThreatMetrics && <ConnectedChoiceField modObject={null} config={tankIndex} />}
					<TargetInputsPicker encounter={encounter} targetIndex={targetIndex} />
				</>
			}
			identityFlags={<ConnectedBooleanPicker modObject={null} config={bleedImmune} />}
			defenses={defenses.map(config => (
				<ConnectedNumberField key={config.id} modObject={null} config={config} />
			))}
			resistances={resistances.map(config => (
				<ConnectedNumberField key={config.id} modObject={null} config={config} />
			))}
			attacks={
				showThreatMetrics && (
					<>
						{numbers.map(config => (
							<ConnectedNumberField key={config.id} modObject={null} config={config} />
						))}
						<ConnectedNumberField modObject={null} config={attackPower} />
						<ConnectedChoiceField modObject={null} config={spellSchool} />
					</>
				)
			}
			attackFlags={booleans.map(config => (
				<ConnectedBooleanPicker key={config.id} modObject={null} config={config} />
			))}
		/>
	);
};
