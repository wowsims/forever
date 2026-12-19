import i18n from '@i18n/config';

import { useEncounterChoice } from '../../hooks/useEncounterChoice';
import { CUSTOM_ENCOUNTER, encounterOptions, formatEncounterSummary, type PickableEncounter } from '../../model/encounter_list';
import { EncounterChoice, type EncounterChoiceProps } from '../EncounterChoice';

export interface SimEncounterPickerViewProps {
	/** The block's test id, which the select's and the summary's ids are built from. Two pickers on one page each take their own. */
	id?: string;
	/** The spec's preset encounters, then My encounters, then the saved ones. */
	entries: ReadonlyArray<Pick<PickableEncounter, 'name' | 'preset' | 'myEncounter'>>;
	/** The index in `entries` of the one the live encounter is, CUSTOM_ENCOUNTER, which lists Custom, or a value no entry has, which shows `shown`. */
	picked: number;
	/** The text the trigger shows in place of the picked entry's name, or with no entry picked: an edited or imported encounter's. */
	shown?: string;
	summary: string;
	onPick(index: number): void;
	renderOptionTooltip?: EncounterChoiceProps<number>['renderOptionTooltip'];
}

export const SimEncounterPickerView = ({ id = 'sim-encounter', entries, picked, shown, summary, onPick, renderOptionTooltip }: SimEncounterPickerViewProps) => (
	<EncounterChoice
		id={id}
		className="gap-0"
		label={i18n.t('sidebar.encounter.label')}
		labelTooltip={i18n.t('sidebar.encounter.tooltip')}
		options={encounterOptions(entries, picked === CUSTOM_ENCOUNTER)}
		value={picked}
		shown={shown}
		summary={summary}
		renderOptionTooltip={renderOptionTooltip}
		onChange={index => index !== CUSTOM_ENCOUNTER && onPick(index)}
	/>
);

export const SimEncounterPicker = ({ id }: Pick<SimEncounterPickerViewProps, 'id'>) => {
	const { current, encounters, value, shown, renderOptionTooltip, onPick } = useEncounterChoice();

	return (
		<SimEncounterPickerView
			id={id}
			entries={encounters}
			picked={value}
			shown={shown}
			summary={formatEncounterSummary(current)}
			onPick={onPick}
			renderOptionTooltip={renderOptionTooltip}
		/>
	);
};
