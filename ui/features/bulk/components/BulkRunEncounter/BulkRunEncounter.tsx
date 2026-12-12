import { ConnectedEncounterCard } from '@features/encounter/components/EncounterCard';
import { EncounterChoice, type EncounterChoiceProps } from '@features/encounter/components/EncounterChoice';
import { formatEncounterSummary } from '@features/encounter/model/encounter_list';
import type { BulkEncounterRef } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { usePlayer } from '@sim/context/SimHostContext';

import { useBulkEncounters } from '../../hooks/useBulkEncounters';
import { useBulkState } from '../../hooks/useBulkState';
import { bulkEncounterRef, CURRENT_ENCOUNTER_REF } from '../../model/builds/encounters';
import { sameRef } from '../../model/builds/saved_refs';
import { bulkRunEncounterEntry, setBulkRunEncounter } from '../../model/run_encounter';

export interface BulkRunEncounterViewProps {
	/** "Current encounter" (CURRENT_ENCOUNTER_REF) first, which the container prepends, then the spec's preset
	 * encounters and the saved ones, in Builds' Encounters column order. Rendered as given. Never empty. */
	options: ReadonlyArray<{ ref: BulkEncounterRef; name: string }>;
	/** CURRENT_ENCOUNTER_REF while the batch uses the Encounter tab. */
	picked: BulkEncounterRef;
	/** The picked encounter's formatEncounterSummary, or the Encounter tab's while Current is picked. */
	summary: string;
	onChange(ref: BulkEncounterRef): void;
	renderOptionTooltip?: EncounterChoiceProps<BulkEncounterRef>['renderOptionTooltip'];
}

const t = (key: string) => i18n.t(`bulk_tab.settings.run_encounter.${key}`);

export const BulkRunEncounterView = ({ options, picked, summary, onChange, renderOptionTooltip }: BulkRunEncounterViewProps) => (
	<EncounterChoice
		id="bulk-run-encounter"
		label={t('label')}
		labelTooltip={t('tooltip')}
		options={options.map(({ ref, name }) => ({ value: ref, label: name }))}
		value={picked}
		equals={sameRef}
		summary={summary}
		renderOptionTooltip={renderOptionTooltip}
		onChange={onChange}
	/>
);

export const BulkRunEncounter = () => {
	const player = usePlayer();
	const { current, entries } = useBulkEncounters();
	const ref = useBulkState(slice => slice.runEncounter);
	const picked = bulkRunEncounterEntry(entries, ref);

	const currentName = i18n.t('bulk_tab.settings.encounters.current');
	const options = [{ ref: CURRENT_ENCOUNTER_REF, name: currentName }, ...entries.map(entry => ({ ref: bulkEncounterRef(entry), name: entry.name }))];

	return (
		<BulkRunEncounterView
			options={options}
			picked={picked ? ref : CURRENT_ENCOUNTER_REF}
			summary={formatEncounterSummary(picked?.encounter ?? current)}
			onChange={newRef => setBulkRunEncounter(player, newRef)}
			renderOptionTooltip={({ value }) => {
				if (sameRef(value, CURRENT_ENCOUNTER_REF)) return <ConnectedEncounterCard name={currentName} encounter={current} />;
				const entry = bulkRunEncounterEntry(entries, value);
				return entry && <ConnectedEncounterCard {...entry} />;
			}}
		/>
	);
};
