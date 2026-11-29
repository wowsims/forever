import { Encounter } from '@generated/proto/common';
import i18n from '@i18n/config';
import { useSimHost, useSpecPresets } from '@sim/context/SimHostContext';
import { ChoiceField } from '@ui-kit/ChoiceField';
import { useMemo } from 'react';
import { useStore } from 'zustand';

import { useSavedEncounter } from '../../hooks/useSavedEncounter';
import { encounterContent, formatEncounterSummary, pickableEncounters } from '../../model/encounter_list';

const CUSTOM = -1;

export interface SimEncounterPickerViewProps {
	/** The spec's preset encounters, then the saved ones. */
	names: readonly string[];
	/** The index in `names` of the first encounter the live one equals; -1 when none does, which shows Custom. */
	picked: number;
	summary: string;
	onPick(index: number): void;
}

export const SimEncounterPickerView = ({ names, picked, summary, onPick }: SimEncounterPickerViewProps) => (
	<div className="grid gap-1" data-testid="sim-encounter">
		<ChoiceField
			id="sim-encounter-pick"
			className="gap-0"
			label={i18n.t('sidebar.encounter.label')}
			labelTooltip={i18n.t('sidebar.encounter.tooltip')}
			options={[
				...(picked === CUSTOM ? [{ value: CUSTOM, label: i18n.t('common.custom') }] : []),
				...names.map((name, index) => ({ value: index, label: name })),
			]}
			value={picked}
			renderValue={({ label }) => <span className="truncate">{label}</span>}
			aria-describedby="sim-encounter-summary"
			onChange={index => index !== CUSTOM && onPick(index)}
		/>
		<p id="sim-encounter-summary" className="mb-0 text-xs text-gray-400">
			{summary}
		</p>
	</div>
);

export const SimEncounterPicker = () => {
	const { sim } = useSimHost();
	const presets = useSpecPresets();
	const { entries: saved } = useSavedEncounter();
	const live = useStore(sim.store, state => state.encounter);

	const encounters = useMemo(() => pickableEncounters(presets.encounters, saved), [presets, saved]);
	const current = useMemo(() => Encounter.create(live), [live]);
	const liveContent = encounterContent(current);

	return (
		<SimEncounterPickerView
			names={encounters.map(({ name }) => name)}
			picked={encounters.findIndex(({ encounter }) => encounterContent(encounter) === liveContent)}
			summary={formatEncounterSummary(current)}
			onPick={index => sim.encounter.fromProto(encounters[index].encounter)}
		/>
	);
};
