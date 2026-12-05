import { LocaleHtml, Tooltip } from '@ui-kit/Tooltip';

import type { ChoiceFieldProps, ChoiceOption } from './types';

interface OptionTooltipProps<V> extends Pick<ChoiceFieldProps<V>, 'renderOptionTooltip'> {
	id: string;
	/** The rendered rows' options, in the order `data-option-index` counts them. */
	flat: ReadonlyArray<ChoiceOption<V>>;
}

export const OptionTooltip = <V,>({ id, flat, renderOptionTooltip }: OptionTooltipProps<V>) => {
	if (!renderOptionTooltip && !flat.some(option => option.tooltip !== undefined)) return null;
	return (
		<Tooltip
			id={id}
			maxWidth={renderOptionTooltip ? 'max-w-none' : 'max-w-tooltip-dropdown'}
			padded={!renderOptionTooltip}
			place={renderOptionTooltip ? 'right' : undefined}
			align="start"
			render={({ activeAnchor }) => {
				const index = activeAnchor?.getAttribute('data-option-index');
				const option = index == null ? undefined : flat[Number(index)];
				const content = activeAnchor?.getAttribute('data-tooltip-content');
				return (option && renderOptionTooltip?.(option)) ?? (content ? <LocaleHtml html={content} /> : null);
			}}
		/>
	);
};
