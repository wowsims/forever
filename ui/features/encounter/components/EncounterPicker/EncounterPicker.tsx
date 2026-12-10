import { ConnectedBooleanPicker } from '@features/inputs/components/ConnectedBooleanPicker';
import { ConnectedChoiceField } from '@features/inputs/components/ConnectedChoiceField';
import { ConnectedNumberField } from '@features/inputs/components/ConnectedTextField';
import i18n from '@i18n/config';
import { useSimHost } from '@sim/context/SimHostContext';
import { useDisplayMetrics } from '@sim/hooks/useDisplayMetrics';
import { useStoreField } from '@sim/hooks/useStoreField';
import { useStoreSubscribe } from '@sim/hooks/useStoreSubscribe';
import type { Encounter } from '@sim/raid/encounter';
import { Button } from '@ui-kit/Button';
import { FieldGrid } from '@ui-kit/FieldGrid';
import { FieldSection } from '@ui-kit/FieldSection';
import { type ReactNode, useMemo, useState } from 'react';

import { targetsSummaryText } from '../../model/encounter_card';
import { AdvancedEncounterModal } from '../AdvancedEncounterModal';
import { presetEncounterCard } from '../EncounterCard';
import { EncounterOptions } from '../EncounterOptions';
import { AreaTypesPicker } from './AreaTypesPicker';
import {
	areaChoiceConfigs,
	durationConfigs,
	executeConfigs,
	inWaterConfig,
	minBaseDamageConfig,
	numAlliesConfig,
	presetEncounterConfig,
	zoneConfig,
} from './utils/configs';

export interface EncounterPickerViewProps {
	duration: ReactNode;
	execute?: ReactNode;
	zone: ReactNode;
	areaTypes: ReactNode;
	/** The time of day and the season, then the water below them. */
	areaChoices: ReactNode;
	inWater: ReactNode;
	preset?: ReactNode;
	allies?: ReactNode;
	minBaseDamage?: ReactNode;
	targetInputs: ReactNode;
	onAdvancedClick: () => void;
}

export const EncounterPickerView = ({
	duration,
	execute,
	zone,
	areaTypes,
	areaChoices,
	inWater,
	preset,
	allies,
	minBaseDamage,
	targetInputs,
	onAdvancedClick,
}: EncounterPickerViewProps) => (
	<div className="flex flex-col gap-4" data-testid="encounter-picker-root">
		<FieldSection title={i18n.t('settings_tab.encounter.groups.timing')} testId="encounter-timing">
			<FieldGrid columns={2}>
				{duration}
				{execute}
			</FieldGrid>
		</FieldSection>
		<FieldSection title={i18n.t('settings_tab.encounter.groups.targets_zone')} testId="encounter-targets-zone">
			{preset}
			<FieldGrid columns={2}>
				{zone}
				{areaTypes}
				{areaChoices}
				{allies}
				{minBaseDamage}
			</FieldGrid>
			{inWater}
		</FieldSection>
		{targetInputs}
		<Button className="w-full" data-testid="advanced-button" onClick={onAdvancedClick}>
			{i18n.t('settings_tab.encounter.advanced')}
		</Button>
	</div>
);

export interface EncounterPickerProps {
	showExecuteProportion: boolean;
}

export const EncounterPicker = ({ showExecuteProportion }: EncounterPickerProps) => {
	const host = useSimHost();
	const encounter = host.sim.encounter;
	const player = host.player;
	const { damage: showDamage } = useDisplayMetrics(host.sim);

	const duration = useMemo(() => durationConfigs(), []);
	const execute = useMemo(() => (showExecuteProportion ? executeConfigs() : []), [showExecuteProportion]);
	const preset = useMemo(() => presetEncounterConfig(encounter), [encounter]);
	const allies = useMemo(() => numAlliesConfig(player), [player]);
	const minBaseDamage = useMemo(() => minBaseDamageConfig(), []);
	const presetCard = useMemo(() => presetEncounterCard(encounter), [encounter]);
	const zone = useMemo(() => zoneConfig(encounter), [encounter]);
	const areaChoices = useMemo(() => areaChoiceConfigs(), []);
	const inWater = useMemo(() => inWaterConfig(), []);

	const [advancedOpen, setAdvancedOpen] = useState(false);

	return (
		<>
			<EncounterPickerView
				duration={duration.map(config => (
					<ConnectedNumberField key={config.id} modObject={encounter} config={config} />
				))}
				execute={showExecuteProportion && execute.map(config => <ConnectedNumberField key={config.id} modObject={encounter} config={config} />)}
				zone={<ConnectedChoiceField modObject={encounter} config={zone} />}
				areaTypes={<AreaTypesPicker encounter={encounter} />}
				areaChoices={areaChoices.map(config => (
					<ConnectedChoiceField key={config.id} modObject={encounter} config={config} />
				))}
				inWater={<ConnectedBooleanPicker modObject={encounter} config={inWater} />}
				preset={
					showDamage && (
						<div className="flex w-full flex-col gap-1">
							<ConnectedChoiceField modObject={encounter} config={preset} renderOptionTooltip={presetCard} />
							<TargetsSummary encounter={encounter} />
						</div>
					)
				}
				allies={
					player.canEnableTargetDummies() &&
					!player.getPlayerSpec().isHealingSpec && <ConnectedNumberField modObject={host.sim.raid} config={allies} />
				}
				minBaseDamage={player.getPlayerSpec().isTankSpec && <ConnectedNumberField modObject={encounter} config={minBaseDamage} />}
				targetInputs={<EncounterOptions encounter={encounter} />}
				onAdvancedClick={() => setAdvancedOpen(true)}
			/>
			<AdvancedEncounterModal open={advancedOpen} onOpenChange={setAdvancedOpen} />
		</>
	);
};

const TargetsSummary = ({ encounter }: { encounter: Encounter }) => {
	const targets = useStoreSubscribe(useStoreField('encounter:targets')!, () => encounter.toProto().targets);
	return (
		<span className="text-xs text-muted" data-testid="encounter-targets-summary">
			{targetsSummaryText(targets)}
		</span>
	);
};
