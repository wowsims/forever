import { ConnectedEncounterCard } from '@features/encounter/components/EncounterCard';
import { BulkEncounterRef } from '@generated/proto/ui';
import i18n from '@i18n/config';
import { usePlayer } from '@sim/context/SimHostContext';
import { useMemo } from 'react';

import { useBulkEncounters } from '../../hooks/useBulkEncounters';
import {
	bulkEncounterList,
	CURRENT_ENCOUNTER_REF,
	currentEncounterChecked,
	formatEncounterSummary,
	setBulkEncounterChecked,
} from '../../model/builds/encounters';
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
		testIds={{ list: 'bulk-encounters', row: 'bulk-encounter', current: 'bulk-encounter-current' }}
	/>
);

export const EncounterList = () => {
	const player = usePlayer();
	const { current, entries, checked } = useBulkEncounters();

	const rows = useMemo(() => {
		const list = bulkEncounterList(current, entries, checked).map((row): BulkCheckRow => ({
			ref: row.ref,
			name: row.name,
			summary: formatEncounterSummary(row.encounter),
			tooltip: <ConnectedEncounterCard name={row.name} source={row.ref.preset ? 'preset' : 'saved'} encounter={row.encounter} />,
			checked: row.checked,
			duplicate: false,
			disabledReason: row.duplicateOf === null ? undefined : t('duplicate', { encounter: row.duplicateOf }),
		}));
		return {
			presets: list.filter(row => row.ref.preset),
			myEncounters: list.filter(row => row.ref.myEncounter),
			saved: list.filter(row => !row.ref.preset && !row.ref.myEncounter),
		};
	}, [current, entries, checked]);

	const onCheckedChange = (ref: SavedRef, isChecked: boolean) =>
		setBulkEncounterChecked(
			player,
			BulkEncounterRef.create({ name: ref.name, preset: ref.preset, myEncounter: ref.myEncounter }),
			isChecked,
			entries.map(entry => entry.ref),
		);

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
