import { ItemCell, ItemCellIcon } from '@ui-kit/ItemCell';

import { wowheadIconUrl } from './gear';

// A result row's item cell with its slot name under it, as BulkResultRow draws one.
export const bulkResultItemCell = (icon: string, name: string, ilvl: number, slot: string) => (
	<div key={name} className="flex w-16 flex-col items-center gap-1">
		<ItemCell
			className="ui-bulk-result-item ui-bulk-item-cell mb-0 p-0 [&_.ui-item-picker-labels-container]:hidden"
			icon={
				<ItemCellIcon ilvl={ilvl}>
					<a className="ui-item-picker-icon" style={{ backgroundImage: `url('${wowheadIconUrl(icon)}')` }} />
				</ItemCellIcon>
			}
			name={name}
		/>
		<span className="max-w-full truncate text-xs text-muted">{slot}</span>
	</div>
);
