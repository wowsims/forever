import { Icon } from '@ui-kit/Icon';
import { Menu, MenuItem } from '@ui-kit/Menu';
import type { ReactElement, ReactNode } from 'react';

import type { EpReferencePick } from './types';

export interface ReferenceMenuProps {
	pick: EpReferencePick;
	/** The button the menu opens from. */
	triggerRender: ReactElement;
	/** What the button shows. */
	trigger: ReactNode;
}

export const ReferenceMenu = ({ pick, triggerRender, trigger }: ReferenceMenuProps) => (
	<Menu surface="menu" align="end" triggerRender={triggerRender} triggerProps={{ 'data-testid': 'ref-stat-select' }} trigger={trigger}>
		<li role="none" className="px-2 py-1 text-xs text-muted">
			{pick.heading}
		</li>
		{pick.choices.map(({ stat, name }) => (
			<MenuItem
				key={stat}
				layout="block"
				role="menuitemradio"
				aria-checked={stat === pick.stat}
				data-checked={stat === pick.stat ? '' : undefined}
				onClick={() => pick.onPick(stat)}>
				{name}
				{stat === pick.stat && <Icon name="check" className="ml-2" />}
			</MenuItem>
		))}
	</Menu>
);
