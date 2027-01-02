import i18n from '@i18n/config';
import { type ChoiceEntry, ChoiceField, type ChoiceFieldProps } from '@ui-kit/ChoiceField';

import { useEncounterChoice } from '../../hooks/useEncounterChoice';
import { targetsSummaryText } from '../../model/encounter_card';
import { encounterOptions } from '../../model/encounter_list';

export interface EncounterChoiceProps<V> {
	/** The block's test id. The select's id is `${id}-pick` and the summary's `${id}-summary`. */
	id: string;
	label: string;
	labelTooltip: string;
	options: ReadonlyArray<ChoiceEntry<V>>;
	value: V;
	/** Two values are the same pick. It defaults to `Object.is`. */
	equals?(a: V, b: V): boolean;
	/** The trigger's text in place of the picked option's label, or while no option matches `value`. */
	shown?: string;
	summary?: string;
	onChange(value: V): void;
	/** An option's hover card, the encounter picking it applies. */
	renderOptionTooltip?: ChoiceFieldProps<V>['renderOptionTooltip'];
	/** On the field. */
	className?: string;
}

// The summary is hint text under the select, which a field description would draw as a filled box like an input.
export const EncounterChoice = <V,>({
	id,
	label,
	labelTooltip,
	options,
	value,
	equals,
	shown,
	summary,
	onChange,
	renderOptionTooltip,
	className,
}: EncounterChoiceProps<V>) => (
	<div className="grid gap-1" data-testid={id}>
		<ChoiceField
			id={`${id}-pick`}
			className={className}
			label={label}
			labelTooltip={labelTooltip}
			options={options}
			value={value}
			equals={equals}
			placeholder={shown}
			renderValue={({ label: picked }) => <span className="truncate">{shown ?? picked}</span>}
			aria-describedby={summary === undefined ? undefined : `${id}-summary`}
			renderOptionTooltip={renderOptionTooltip}
			onChange={onChange}
		/>
		{summary !== undefined && (
			<p id={`${id}-summary`} className="mb-0 text-xs text-gray-400">
				{summary}
			</p>
		)}
	</div>
);

export interface ConnectedEncounterChoiceProps extends Pick<EncounterChoiceProps<number>, 'id' | 'className'> {
	showTargets?: boolean;
	onLoad?(): void;
}

// The Settings tab's and the planner's choice, which lists Custom as well.
export const ConnectedEncounterChoice = ({ id, className, showTargets = false, onLoad }: ConnectedEncounterChoiceProps) => {
	const { current, encounters, value, shown, renderOptionTooltip, onPick } = useEncounterChoice(onLoad);
	return (
		<EncounterChoice
			id={id}
			className={className}
			label={i18n.t('settings_tab.encounter.encounter_preset.label')}
			labelTooltip={i18n.t('settings_tab.encounter.encounter_preset.tooltip')}
			options={encounterOptions(encounters, true)}
			value={value}
			shown={shown}
			summary={showTargets ? targetsSummaryText(current.targets) : undefined}
			renderOptionTooltip={renderOptionTooltip}
			onChange={onPick}
		/>
	);
};
