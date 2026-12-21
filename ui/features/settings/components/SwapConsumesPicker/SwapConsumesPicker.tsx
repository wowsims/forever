import { ConnectedIconEnumPicker } from '@features/inputs/components/ConnectedIconEnumPicker';
import { usePlayer } from '@sim/context/SimHostContext';
import type { Player } from '@sim/player/player';
import { Database } from '@sim/proto/database';
import { IconRow } from '@ui-kit/IconRow';
import { useMemo } from 'react';

import { ConsumeRow } from '../ConsumesPicker/ConsumeRow';
import { type ConsumeConfig, consumeConfigs } from '../ConsumesPicker/utils';

const Pickers = ({ player, configs }: { player: Player<any>; configs: ReadonlyArray<ConsumeConfig> }) =>
	configs.map((config, i) => <ConnectedIconEnumPicker key={i} modObject={player} config={config} />);

export const SwapConsumesPicker = () => {
	const player = usePlayer() as Player<any>;
	const configs = useMemo(() => consumeConfigs(player, Database.getSync()), [player]);
	const imbues = [configs.swapMhImbue, configs.swapOhImbue];
	const weaponImbues = [configs.swapMhWeaponImbue, configs.swapOhWeaponImbue];

	return (
		<>
			<ConsumeRow name="imbue" configs={imbues}>
				<IconRow className="justify-end" data-testid="consumes-swap-imbue">
					<Pickers player={player} configs={imbues} />
				</IconRow>
			</ConsumeRow>
			<ConsumeRow name="weaponImbue" configs={weaponImbues}>
				<IconRow className="justify-end" data-testid="consumes-swap-weapon-imbue">
					<Pickers player={player} configs={weaponImbues} />
				</IconRow>
			</ConsumeRow>
		</>
	);
};
