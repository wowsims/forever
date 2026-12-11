import { PlayerStats } from '@generated/proto/api';
import { Target } from '@generated/proto/common';
import { UIZone } from '@generated/proto/ui';
import { SimHostProvider } from '@sim/context/SimHostContext';
import { Encounter } from '@sim/raid/encounter';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { VERSUS_AREA_TYPES, VERSUS_BONUSES, VERSUS_TARGETS } from '@testing/storybook/fixtures/character-stats';
import { makeStubHost } from '@testing/storybook/fixtures/models';
import { useState } from 'react';

import { EncounterConditions } from './EncounterConditions';

const ZONES = [UIZone.create({ id: 12, name: 'Elwynn Forest', areaTypes: VERSUS_AREA_TYPES })];

const makeHost = (targets: Array<Target>, stats: Partial<PlayerStats>) => {
	const host = makeStubHost({ playerSlice: { currentStats: PlayerStats.create(stats) } });
	Object.assign(host.sim, { db: { getAllZones: () => ZONES, getZone: (id: number) => ZONES.find(zone => zone.id === id) ?? null } });
	const encounter = new Encounter(host.sim);
	encounter.setTargets(targets);
	encounter.setZone(ZONES[0].id);
	return Object.assign(host, { sim: Object.assign(host.sim, { encounter }) });
};

const Conditions = ({ targets, stats }: { targets: Array<Target>; stats: Partial<PlayerStats> }) => {
	const [host] = useState(() => makeHost(targets, stats));
	return (
		<div className="max-w-90">
			<SimHostProvider host={host}>
				<EncounterConditions />
			</SimHostProvider>
		</div>
	);
};

const meta = {
	title: 'Features/Encounter/EncounterConditions',
	component: Conditions,
	args: { targets: [VERSUS_TARGETS[0]], stats: VERSUS_BONUSES },
	argTypes: { targets: { control: false }, stats: { control: false } },
} satisfies Meta<typeof Conditions>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {};

/** Targets of several types show Mixed, and the family field waits for one type. */
export const MixedTargets: Story = { args: { targets: VERSUS_TARGETS } };

/** A player whose gear depends on none of the settings has no counts. */
export const NoBonuses: Story = { args: { stats: {} } };
