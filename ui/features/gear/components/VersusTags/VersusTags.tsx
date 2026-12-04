import { Pill } from '@ui-kit/Pill';
import clsx from 'clsx';

import { chipLabel, chipName, VERSUS_TONES, type VersusChip, type VersusMatch } from '../../model/versus_state';

/** A chip an item names, with how the encounter's targets match it, or no match where there is no encounter. */
export type VersusTag = Pick<VersusChip, 'kind' | 'value'> & Partial<VersusMatch>;

export interface VersusTagsProps {
	tags: ReadonlyArray<VersusTag>;
}

/** The chips without tooltips of their own, for inside another tooltip: one no target matches fades and is struck. */
export const VersusTags = ({ tags }: VersusTagsProps) =>
	tags.map(tag => (
		<Pill
			key={`${tag.kind}-${tag.value}`}
			tone={tag.state ? VERSUS_TONES[tag.state] : 'neutral'}
			size="xs"
			rounded="xs"
			className={clsx('ui-versus-chip', tag.state === 'off' && 'opacity-60')}
			data-state={tag.state}
			testId="versus-tag">
			{tag.state ? chipLabel(tag as VersusChip) : chipName(tag)}
		</Pill>
	));
