import i18n from '@i18n/config';
import { useSimHost } from '@sim/context/SimHostContext';

import { usePickableEncounters } from '../../hooks/usePickableEncounters';
import { encounterContent, formatEncounterSummary } from '../../model/encounter_list';
import { EncounterChoice } from '../EncounterChoice';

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
	<EncounterChoice
		id="sim-encounter"
		className="gap-0"
		label={i18n.t('sidebar.encounter.label')}
		labelTooltip={i18n.t('sidebar.encounter.tooltip')}
		options={[
			...(picked === CUSTOM ? [{ value: CUSTOM, label: i18n.t('common.custom') }] : []),
			...names.map((name, index) => ({ value: index, label: name })),
		]}
		value={picked}
		summary={summary}
		onChange={index => index !== CUSTOM && onPick(index)}
	/>
);

export const SimEncounterPicker = () => {
	const { sim } = useSimHost();
	const { current, encounters } = usePickableEncounters();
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
