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
import { EncounterConditions } from '../EncounterConditions';
import { EncounterOptions } from '../EncounterOptions';
import { durationConfigs, executeConfigs, minBaseDamageConfig, numAlliesConfig, presetEncounterConfig } from './utils/configs';

export interface EncounterPickerViewProps {
	duration: ReactNode;
	execute?: ReactNode;
	preset?: ReactNode;
	allies?: ReactNode;
	minBaseDamage?: ReactNode;
	conditions: ReactNode;
	targetInputs: ReactNode;
	onAdvancedClick: () => void;
}

export const EncounterPickerView = ({
	duration,
	execute,
	preset,
	allies,
	minBaseDamage,
	conditions,
	targetInputs,
	onAdvancedClick,
}: EncounterPickerViewProps) => (
	// Wide enough, the timing and the targets sit beside the conditions.
	<div className="grid gap-x-8 gap-y-4 xl:grid-cols-2" data-testid="encounter-picker-root">
		<div className="flex min-w-0 flex-col gap-4">
			<FieldSection title={i18n.t('settings_tab.encounter.groups.timing')} testId="encounter-timing">
				<FieldGrid columns={2}>
					{duration}
					{execute}
				</FieldGrid>
			</FieldSection>
			{(preset || allies || minBaseDamage) && (
				<FieldSection title={i18n.t('settings_tab.encounter.groups.targets')} testId="encounter-targets">
					{preset}
					{(allies || minBaseDamage) && (
						<FieldGrid columns={2}>
							{allies}
							{minBaseDamage}
						</FieldGrid>
					)}
				</FieldSection>
			)}
			{targetInputs}
			<div>
				<Button variant="outline-secondary" size="sm" data-testid="advanced-button" onClick={onAdvancedClick}>
					{i18n.t('settings_tab.encounter.advanced')}
				</Button>
			</div>
		</div>
		<div className="flex min-w-0 flex-col gap-4">{conditions}</div>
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
	const allies = useMemo(() => numAlliesConfig(), []);
	const showAllies = useStoreSubscribe(useStoreField('itemSwap')!, () => player.shouldEnableTargetDummies());
	const minBaseDamage = useMemo(() => minBaseDamageConfig(), []);
	const presetCard = useMemo(() => presetEncounterCard(encounter), [encounter]);

	const [advancedOpen, setAdvancedOpen] = useState(false);

	return (
		<>
			<EncounterPickerView
				duration={duration.map(config => (
					<ConnectedNumberField key={config.id} modObject={encounter} config={config} />
				))}
				execute={showExecuteProportion && execute.map(config => <ConnectedNumberField key={config.id} modObject={encounter} config={config} />)}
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
					!player.getPlayerSpec().isHealingSpec &&
					showAllies && <ConnectedNumberField modObject={host.sim.raid} config={allies} />
				}
				minBaseDamage={player.getPlayerSpec().isTankSpec && <ConnectedNumberField modObject={encounter} config={minBaseDamage} />}
				conditions={<EncounterConditions />}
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
