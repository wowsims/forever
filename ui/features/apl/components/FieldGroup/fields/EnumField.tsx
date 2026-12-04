import type { EnumTable } from '@features/apl/model/field_specs';
import { ConnectedChoiceField } from '@features/inputs/components/ConnectedChoiceField';
import type { InputConfig } from '@features/inputs/input';
import type { Player } from '@sim/player/player';
import { ActionId } from '@sim/proto/action_id';
import { useMemo } from 'react';

import { ActionIdIcon } from './ActionIdIcon';

export interface EnumFieldProps {
	player: Player<any>;
	config: InputConfig<Player<any>, number> & { id: string };
	table: EnumTable;
}

/** A field whose values are a fixed proto enum. The lists themselves are data, in `model/field_specs.ts`. */
export const EnumField = ({ player, config, table }: EnumFieldProps) => {
	const options = useMemo(
		() =>
			table.options.map(({ spellId, ...option }) =>
				spellId
					? {
							...option,
							label: (
								<>
									<ActionIdIcon actionId={ActionId.fromSpellId(spellId)} useBuffAura={false} />
									{option.label}
								</>
							),
						}
					: option,
			),
		[table],
	);
	return <ConnectedChoiceField<Player<any>, number> modObject={player} config={config} options={options} variant="link" placeholder={table.defaultLabel} />;
};
