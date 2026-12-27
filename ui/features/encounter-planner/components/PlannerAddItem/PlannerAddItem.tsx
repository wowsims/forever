import { MenuItem } from '@ui-kit/Menu';

import type { PlannerSelection } from '../../model/lanes';
import { kindVars } from '../PlannerEventBar/utils';

export interface PlannerAddItemProps {
	kind: PlannerSelection['kind'];
	label: string;
	onClick: () => void;
}

/** An entry of an add menu: what it adds, after a square in the colour that has on the timeline. */
export const PlannerAddItem = ({ kind, label, onClick }: PlannerAddItemProps) => (
	<MenuItem layout="row" className="gap-2" onClick={onClick}>
		<span aria-hidden="true" className="size-2 shrink-0 bg-(--bar)" style={kindVars(kind)} />
		{label}
	</MenuItem>
);
