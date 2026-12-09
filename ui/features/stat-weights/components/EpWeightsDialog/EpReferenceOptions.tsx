import { ConnectedChoiceField } from '@features/inputs/components/ConnectedChoiceField';
import type { Stat } from '@generated/proto/common';
import i18n from '@i18n/config';
import { usePlayer, useSpecConfig } from '@sim/context/SimHostContext';
import type { Player } from '@sim/player/player';
import { EP_REFERENCE_FIELDS, type EpReferenceGroup, epReferencePicks } from '@sim/settings/stat_weight_settings';
import { useMemo } from 'react';

import { type EpMetricInfo, epReferenceChoices, epReferences } from '../../model/ep_plan';
import { statName } from './utils';

export interface EpReferenceOptionsProps {
	metrics: readonly EpMetricInfo[];
}

const PICKERS: { group: EpReferenceGroup; id: string; labelKey: string }[] = [
	{ group: 'damage', id: 'ep-ref-stat-damage', labelKey: 'sidebar.buttons.stat_weights.modal.dps_tps_reference' },
	{ group: 'healing', id: 'ep-ref-stat-healing', labelKey: 'sidebar.buttons.stat_weights.modal.healing_reference' },
	{ group: 'mitigation', id: 'ep-ref-stat-threat', labelKey: 'sidebar.buttons.stat_weights.modal.mitigation_reference' },
];

export const EpReferenceOptions = ({ metrics }: EpReferenceOptionsProps) => {
	const player = usePlayer();
	const config = useSpecConfig();

	const pickers = useMemo(
		() =>
			PICKERS.filter(({ group }) => metrics.some(({ reference }) => reference === group)).map(({ group, id, labelKey }) => ({
				id,
				label: i18n.t(labelKey),
				values: epReferenceChoices(config, group).map(stat => ({ name: statName(stat), value: stat })),
				storeField: 'epRefStat' as const,
				getValue: (subject: Player<any>) => epReferences(config, epReferencePicks(subject))[group],
				setValue: (subject: Player<any>, value: Stat) => subject.setRefStat(EP_REFERENCE_FIELDS[group], value),
			})),
		[config, metrics],
	);

	return (
		<div data-testid="ep-reference-options" className="[&_.ui-field-label]:font-bold">
			<div className="ui-ep-weights-settings-grid">
				{pickers.map(picker => (
					<ConnectedChoiceField key={picker.id} modObject={player} config={picker} testId="ref-stat-select" />
				))}
			</div>
			<p className="mt-1 mb-0 text-muted">{i18n.t('sidebar.buttons.stat_weights.modal.reference_description')}</p>
		</div>
	);
};
