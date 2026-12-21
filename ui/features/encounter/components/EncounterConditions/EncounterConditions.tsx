import { areaState, familyState, mobTypeState, zoneState } from '@features/gear/model/versus_state';
import { ConnectedBooleanPicker } from '@features/inputs/components/ConnectedBooleanPicker';
import { ConnectedChoiceField } from '@features/inputs/components/ConnectedChoiceField';
import { ConnectedMultiComboBox } from '@features/inputs/components/ConnectedMultiComboBox';
import { AreaType } from '@generated/proto/common';
import i18n from '@i18n/config';
import { useSim } from '@sim/context/SimHostContext';
import { usePlayerStore } from '@sim/hooks/usePlayerStore';
import { encounterAreaTypes, isTerrain, SEASONS, TIMES_OF_DAY } from '@sim/raid/encounter';
import { FieldGrid } from '@ui-kit/FieldGrid';
import { FieldSection } from '@ui-kit/FieldSection';
import { Pill } from '@ui-kit/Pill';
import { Tooltip, tooltipAnchorProps } from '@ui-kit/Tooltip';
import clsx from 'clsx';
import { type ReactNode, useId, useMemo } from 'react';
import { useStore } from 'zustand';
import { useShallow } from 'zustand/react/shallow';

import { type ConditionBonus, conditionBonuses, zoneConsumables } from '../../model/condition_bonuses';
import { AreaTypesPicker } from './AreaTypesPicker';
import { areaChoiceConfigs, creatureFamilyConfig, inWaterConfig, mobTypeConfig, zoneConfig } from './utils/configs';

interface CountedFieldProps {
	/** The player's bonuses that depend on the field. */
	bonuses: ReadonlyArray<ConditionBonus & { active: boolean }>;
	/** After the checkbox's label in place of the corner above the control. */
	inline?: boolean;
	children: ReactNode;
}

const CountedField = ({ bonuses, inline = false, children }: CountedFieldProps) => {
	const tooltipId = useId();
	const count = new Set(bonuses.map(bonus => bonus.source)).size;
	const active = new Set(bonuses.filter(bonus => bonus.active).map(bonus => bonus.source)).size;
	const text = i18n.t('settings_tab.encounter.condition_bonuses', { count, active });

	return (
		<div className={clsx('relative w-full min-w-0', inline && 'flex items-center gap-2')} data-testid="encounter-condition">
			{children}
			{count > 0 && (
				<>
					<Pill
						tone={active > 0 ? 'positive' : 'warning'}
						size="xs"
						rounded="xs"
						tabIndex={0}
						className={clsx('focus-visible:focus-ring', !inline && 'absolute top-0 right-0 leading-tight')}
						testId="condition-bonus-count"
						{...tooltipAnchorProps(tooltipId)}>
						<span aria-hidden>{count}</span>
						<span className="sr-only">{text}</span>
					</Pill>
					<Tooltip id={tooltipId} content={text} />
				</>
			)}
		</div>
	);
};

export const EncounterConditions = () => {
	const sim = useSim();
	const encounter = sim.encounter;
	const targets = useStore(sim.store, state => state.encounter.targets);
	const areaTypes = useStore(
		sim.store,
		useShallow(state => encounterAreaTypes(state.encounter)),
	);
	const zoneId = useStore(sim.store, state => state.encounter.zoneId);
	const currentStats = usePlayerStore('currentStats');
	const gear = usePlayerStore('gear');
	const consumes = usePlayerStore('consumables');
	const bonuses = useMemo(
		() =>
			conditionBonuses(currentStats, gear, zoneConsumables(consumes, sim.db)).map(bonus => {
				const { kind, value } = bonus;
				const { state } =
					kind === 'mobType'
						? mobTypeState(value, targets)
						: kind === 'family'
							? familyState(value, targets)
							: kind === 'zone'
								? zoneState(value, [zoneId])
								: areaState(value, areaTypes);
				return { ...bonus, active: state !== 'off' };
			}),
		[currentStats, gear, consumes, sim.db, targets, areaTypes, zoneId],
	);

	const zone = useMemo(() => zoneConfig(encounter), [encounter]);
	const mobType = useMemo(() => mobTypeConfig(), []);
	const creatureFamily = useMemo(() => creatureFamilyConfig(targets), [targets]);
	const [timeOfDay, season] = useMemo(() => areaChoiceConfigs(), []);
	const inWater = useMemo(() => inWaterConfig(), []);

	const inAreas = (matches: (areaType: AreaType) => boolean) => bonuses.filter(({ kind, value }) => kind === 'area' && matches(value));
	const mixed = i18n.t('settings_tab.encounter.mixed');

	return (
		<FieldSection title={i18n.t('settings_tab.encounter.groups.conditions')} testId="encounter-conditions">
			<FieldGrid columns={2}>
				{/* First, since a zone fills in the areas beside it. */}
				<CountedField bonuses={bonuses.filter(({ kind }) => kind === 'zone')}>
					<ConnectedMultiComboBox modObject={encounter} config={zone} className="w-full min-w-0 flex-col items-stretch" testId="encounter-zone" />
				</CountedField>
				<CountedField bonuses={inAreas(isTerrain)}>
					<AreaTypesPicker encounter={encounter} />
				</CountedField>
				<CountedField bonuses={bonuses.filter(({ kind }) => kind === 'mobType')}>
					<ConnectedChoiceField modObject={encounter} config={mobType} placeholder={mixed} />
				</CountedField>
				<CountedField bonuses={bonuses.filter(({ kind }) => kind === 'family')}>
					{/* The key remounts the field: a select whose options change while mounted writes its first value back. */}
					<ConnectedChoiceField
						key={creatureFamily.values!.map(({ value }) => value).join()}
						modObject={encounter}
						config={creatureFamily}
						placeholder={mixed}
					/>
				</CountedField>
				<CountedField bonuses={inAreas(areaType => TIMES_OF_DAY.includes(areaType))}>
					<ConnectedChoiceField modObject={encounter} config={timeOfDay} />
				</CountedField>
				<CountedField bonuses={inAreas(areaType => SEASONS.includes(areaType))}>
					<ConnectedChoiceField modObject={encounter} config={season} />
				</CountedField>
			</FieldGrid>
			<CountedField bonuses={inAreas(areaType => areaType === AreaType.AreaTypeWater)} inline>
				<ConnectedBooleanPicker modObject={encounter} config={inWater} />
			</CountedField>
		</FieldSection>
	);
};
