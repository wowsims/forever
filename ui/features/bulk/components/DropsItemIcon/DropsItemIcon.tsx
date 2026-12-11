import type { UIItem } from '@generated/proto/ui';
import { useActionId } from '@sim/hooks/useActionId';
import { ActionId } from '@sim/proto/action_id';
import { baseIlvl } from '@sim/proto/items';
import { wowheadIconUrl } from '@sim/proto/wowhead';
import { ItemCellIcon, type ItemCellIconProps } from '@ui-kit/ItemCell';
import { WowheadIcon, type WowheadIconProps } from '@ui-kit/WowheadIcon';
import clsx from 'clsx';
import type { ReactNode } from 'react';

export interface DropsItemIconProps extends Pick<WowheadIconProps, 'navigate' | 'tabIndex'> {
	id: number;
	/** The database's item. Undefined leaves out the item level. */
	item: UIItem | undefined;
	/** The random suffix the tooltip shows. */
	randomSuffixId?: number;
	/** The link's accessible name. */
	name: string;
	size?: ItemCellIconProps['size'];
	/** On the link. */
	className?: string;
	testId?: string;
	/** Laid over the icon, such as an equip button. */
	children?: ReactNode;
}

/**
 * An item's framed icon with its item level, linked to its wowhead page, whose tooltip it shows. `navigate={false}` keeps
 * the tooltip and cancels the click. An item the database names no icon for takes the one wowhead's tooltip gives. An
 * item whose icon fails to load keeps its tile.
 */
export const DropsItemIcon = ({ id, item, randomSuffixId, name, size, className, testId, navigate, tabIndex, children }: DropsItemIconProps) => {
	const fetched = useActionId(item?.icon ? undefined : ActionId.fromItemId(id));
	return (
		<ItemCellIcon ilvl={item && baseIlvl(item)} size={size}>
			<WowheadIcon
				className={clsx('size-full bg-surface', className)}
				testId={testId}
				href={ActionId.makeItemUrl(id, randomSuffixId)}
				icon={false}
				navigate={navigate}
				tabIndex={tabIndex}
				label={name}
				iconUrl={item?.icon ? wowheadIconUrl(item.icon, 'medium') : fetched.iconUrl || undefined}
			/>
			{children}
		</ItemCellIcon>
	);
};
