import { ConnectedEncounterCard } from '@features/encounter/components/EncounterCard';
import { type EncounterSource, encounterSource, formatEncounterSummary } from '@features/encounter/model/encounter_list';
import i18n from '@i18n/config';
import { usePlayer } from '@sim/context/SimHostContext';
import { useMemo } from 'react';

import { useBulkEncounters } from '../../hooks/useBulkEncounters';
import { bulkEncounterList, CURRENT_ENCOUNTER_REF, currentEncounterChecked, setBulkEncounterChecked } from '../../model/builds/encounters';
import type { SavedRef } from '../../model/builds/saved_refs';
import { BulkCheckList, type BulkCheckListProps, type BulkCheckRow } from '../BulkCheckList';

export interface EncounterListViewProps {
	current: NonNullable<BulkCheckListProps['current']>;
	presets: readonly BulkCheckRow[];
	myEncounters: readonly BulkCheckRow[];
	saved: readonly BulkCheckRow[];
	onCheckedChange(ref: SavedRef, checked: boolean): void;
}

const t = (key: string, options: Record<string, unknown> = {}) => i18n.t(`bulk_tab.settings.encounters.${key}`, options);

export const EncounterListView = ({ current, presets, myEncounters, saved, onCheckedChange }: EncounterListViewProps) => (
	<BulkCheckList
		strings={{ presets: t('presets'), myEncounters: t('my_encounters'), saved: t('saved'), empty: t('empty') }}
		current={current}
		presets={presets}
		myEncounters={myEncounters}
		saved={saved}
		onCheckedChange={onCheckedChange}
		columns
		testIds={{ list: 'bulk-encounters', row: 'bulk-encounter', current: 'bulk-encounter-current' }}
	/>
);

export const EncounterList = () => {
	const player = usePlayer();
	const { current, entries, checked, liveHealing } = useBulkEncounters();

	const rows = useMemo(() => {
		const list = bulkEncounterList(current, entries, checked, liveHealing).map((row): BulkCheckRow => ({
			ref: row,
			name: row.name,
			summary: formatEncounterSummary(row.encounter),
			tooltip: <ConnectedEncounterCard name={row.name} preset={row.preset} myEncounter={row.myEncounter} encounter={row.encounter} />,
			checked: row.checked,
			duplicate: false,
			disabledReason: row.duplicateOf === null ? undefined : t('duplicate', { encounter: row.duplicateOf }),
		}));
		const from = (source: EncounterSource) => list.filter(row => encounterSource(row.ref) === source);
		return { presets: from('preset'), myEncounters: from('my_encounter'), saved: from('saved') };
	}, [current, entries, checked, liveHealing]);

	const onCheckedChange = (ref: SavedRef, isChecked: boolean) => setBulkEncounterChecked(player, ref, isChecked, entries);

	return (
		<EncounterListView
			current={{
				label: t('current'),
				summary: formatEncounterSummary(current),
				tooltip: <ConnectedEncounterCard name={t('current')} encounter={current} />,
				checked: currentEncounterChecked(checked),
				onCheckedChange: isChecked => onCheckedChange(CURRENT_ENCOUNTER_REF, isChecked),
			}}
			presets={rows.presets}
			myEncounters={rows.myEncounters}
			saved={rows.saved}
			onCheckedChange={onCheckedChange}
		/>
	);
};
