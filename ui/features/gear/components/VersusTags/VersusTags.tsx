import { Pill } from '@ui-kit/Pill';

import { chipLabel, VERSUS_TONES, type VersusTag } from '../../model/versus_state';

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
			className="ui-versus-chip data-[state=off]:opacity-60"
			data-state={tag.state}
			testId="versus-tag">
			{chipLabel(tag)}
		</Pill>
	));
