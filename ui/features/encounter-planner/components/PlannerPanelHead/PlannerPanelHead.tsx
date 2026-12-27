import i18n from '@i18n/config';
import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';

import type { PlannerSelection } from '../../model/lanes';
import { eventLabelKey } from '../../model/lanes';
import { plannerText } from '../EncounterPlanner/utils/configs';
import { kindVars } from '../PlannerEventBar/utils';

export interface PlannerPanelHeadProps {
	kind: PlannerSelection['kind'];
	name: string;
	/** Shows Remove. */
	onRemove?: () => void;
}

/** What the panel edits: its kind over its name, in the colour it has on the timeline. */
export const PlannerPanelHead = ({ kind, name, onRemove }: PlannerPanelHeadProps) => (
	<div className="flex shrink-0 items-center gap-2 border-l-4 border-(--bar) bg-(--bar)/20 px-2 py-2" style={kindVars(kind)}>
		<div className="flex min-w-0 flex-1 flex-col">
			<span className="text-xs text-foreground-disabled">{i18n.t(kind === 'target' ? 'settings_tab.encounter.target' : eventLabelKey(kind))}</span>
			<span className="truncate text-base leading-tight font-bold text-white">{name}</span>
		</div>
		{onRemove && (
			<Button variant="link-danger" size="sm" onClick={onRemove}>
				{plannerText('panel.remove')}
				<Icon name="xmark" />
			</Button>
		)}
	</div>
);
