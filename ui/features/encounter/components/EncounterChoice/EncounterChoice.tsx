import { useOpenSettings } from '@features/hooks/useActivateTab';
import i18n from '@i18n/config';
import { Button } from '@ui-kit/Button';
import { ButtonGroup } from '@ui-kit/ButtonGroup';
import { ChoiceField, type ChoiceFieldProps, type ChoiceOption } from '@ui-kit/ChoiceField';
import { Field } from '@ui-kit/Field';
import { Icon } from '@ui-kit/Icon';

export interface EncounterChoiceProps<V> {
	/** The block's test id. The select's id is `${id}-pick` and the summary's `${id}-summary`. */
	id: string;
	label: string;
	labelTooltip: string;
	options: ReadonlyArray<ChoiceOption<V>>;
	value: V;
	/** Two values are the same pick. It defaults to `Object.is`. */
	equals?(a: V, b: V): boolean;
	/** The picked encounter's formatEncounterSummary. */
	summary: string;
	onChange(value: V): void;
	/** An option's hover card, the encounter picking it applies. */
	renderOptionTooltip?: ChoiceFieldProps<V>['renderOptionTooltip'];
	/** On the field. */
	className?: string;
}

// The summary is hint text under the select, which a field description would draw as a filled box like an input. The pencil
// beside the select opens the Settings tab, where the encounter is edited. The group overlaps the borders of two buttons
// only, so the pencil lays its own left border over the select's.
export const EncounterChoice = <V,>({
	id,
	label,
	labelTooltip,
	options,
	value,
	equals,
	summary,
	onChange,
	renderOptionTooltip,
	className,
}: EncounterChoiceProps<V>) => {
	const openSettings = useOpenSettings();
	return (
		<div className="grid gap-1" data-testid={id}>
			<Field.Root id={`${id}-pick`} className={className}>
				<Field.Label tooltip={labelTooltip}>{label}</Field.Label>
				<ButtonGroup className="flex w-full">
					<ChoiceField
						id={`${id}-pick`}
						className="min-w-0 flex-1"
						options={options}
						value={value}
						equals={equals}
						renderValue={({ label: picked }) => <span className="truncate">{picked}</span>}
						aria-describedby={`${id}-summary`}
						renderOptionTooltip={renderOptionTooltip}
						onChange={onChange}
					/>
					<Button
						variant="field"
						className="-ml-px aspect-square h-(--control-sm-height) shrink-0 justify-center px-0"
						aria-label={i18n.t('sidebar.encounter.edit')}
						data-testid={`${id}-edit`}
						onClick={openSettings}>
						<Icon name="pencil" />
					</Button>
				</ButtonGroup>
			</Field.Root>
			<p id={`${id}-summary`} className="mb-0 text-xs text-gray-400">
				{summary}
			</p>
		</div>
	);
};
