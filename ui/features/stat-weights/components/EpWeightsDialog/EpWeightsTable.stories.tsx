import { EpMetric, type StatWeightsResult } from '@generated/proto/api';
import i18n from '@i18n/config';
import type { DisplayMetrics } from '@sim/hooks/useDisplayMetrics';
import type { UnitStat } from '@sim/proto/stats';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { storyStatFilter } from '@testing/storybook/fixtures/stat-filters';
import { makeEpColumns, makeStatWeightsResult, STAT_WEIGHT_STATS, STORY_REFERENCE_PICK } from '@testing/storybook/fixtures/stat-weights';
import { Tooltip } from '@ui-kit/Tooltip';
import { expect, fn, within } from 'storybook/test';

import { shownEpMetrics } from '../../model/ep_plan';
import { epValueOf } from '../../model/ep_result';
import { EpWeightsTableView } from './EpWeightsTable';
import { StatWeightRowView } from './StatWeightRow';
import { StatsType } from './types';
import { EP_TOOLTIP_ID } from './utils';

const NAMES = ['Strength', 'Agility', 'Attack Power', 'Crit'];
const EP_RATIOS = [1, 0, 0, 0, 0, 0];
const DAMAGE: DisplayMetrics = { damage: true, healing: false, threat: false };
const ALL: DisplayMetrics = { damage: true, healing: true, threat: true };

const metricsOf = (stat: UnitStat, result: StatWeightsResult | null, displayMetrics: DisplayMetrics) =>
	shownEpMetrics(displayMetrics, true).map(({ metric }) => ({
		metric,
		value: result ? epValueOf(result, metric, stat) : undefined,
		epRatio: EP_RATIOS[metric],
	}));

const LOCKED = 'The DPS EPs are per point of Strength, so every run weighs it.';

const rows = (result: StatWeightsResult | null, displayMetrics: DisplayMetrics, showThreatMetrics: boolean, showUpdateColumn = true, showNewEp = false) =>
	STAT_WEIGHT_STATS.map((stat, index) => (
		<StatWeightRowView
			key={NAMES[index]}
			stat={stat}
			fullName={NAMES[index]}
			shortName={NAMES[index]}
			referenceTags={showUpdateColumn && index === 0 ? [{ text: 'DPS/TPS reference', pick: STORY_REFERENCE_PICK }] : undefined}
			metrics={showUpdateColumn ? metricsOf(stat, result, displayMetrics) : []}
			epDelta={0}
			newEp={showNewEp && result ? epValueOf(result, EpMetric.EpMetricDps, stat)!.ep * 1.1 : undefined}
			showNewEp={showNewEp}
			currentEp={result ? epValueOf(result, EpMetric.EpMetricDps, stat)!.ep : 0}
			onCurrentEpChange={fn()}
			include={showUpdateColumn ? { value: true, lockedReason: index === 0 ? LOCKED : undefined, onChange: fn() } : undefined}
			showThreatMetrics={showThreatMetrics}
			showUpdateColumn={showUpdateColumn}
		/>
	));

const meta = {
	title: 'Features/StatWeights/EpWeightsDialog/Components/EpWeightsTable',
	component: EpWeightsTableView,
	tags: ['autodocs'],
	args: {
		columns: makeEpColumns(DAMAGE),
		statsType: StatsType.Ep,
		showThreatMetrics: false,
		statAction: storyStatFilter('ep-stat-filter', i18n.t('stat_filters.triggers.ep')),
		children: rows(null, DAMAGE, false),
	},
	argTypes: {
		columns: { control: false },
		statAction: { control: false },
		children: { control: false },
		statsType: { control: 'select', options: [StatsType.Ep, StatsType.Weight] },
	},
	render: args => (
		<>
			<EpWeightsTableView {...args} />
			<Tooltip id={EP_TOOLTIP_ID} />
		</>
	),
} satisfies Meta<typeof EpWeightsTableView>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = { args: { columns: makeEpColumns(DAMAGE, null) } };

export const Calculated: Story = { args: { children: rows(makeStatWeightsResult(), DAMAGE, false) } };

export const Weights: Story = { args: { statsType: StatsType.Weight, children: rows(makeStatWeightsResult(), DAMAGE, false) } };

/** With threat metrics on every metric shows, and the inputs go compact to fit the columns. */
export const ThreatMetrics: Story = {
	args: { columns: makeEpColumns(ALL), showThreatMetrics: true, children: rows(makeStatWeightsResult(), ALL, true) },
};

/** With several metrics, New EP shows what Apply writes and how far it moves Current EP. */
export const NewEp: Story = {
	args: { columns: makeEpColumns(ALL), showThreatMetrics: true, showNewEp: true, children: rows(makeStatWeightsResult(), ALL, true, true, true) },
};

/** Scrolled inside a short dialog: the header, and the rule under it, stay put while the rows pass beneath. */
export const ScrolledUnderHeader: Story = {
	args: { columns: makeEpColumns(ALL), showThreatMetrics: true, children: rows(makeStatWeightsResult(), ALL, true) },
	decorators: [
		Story => (
			<div className="flex h-44 flex-col">
				<Story />
			</div>
		),
	],
	play: async ({ canvasElement }) => {
		const container = within(canvasElement).getByTestId('results-ep-table-container');
		container.scrollTop = 60;
		await expect(container.scrollTop).toBeGreaterThan(0);
	},
};

/** A gear planner computes nothing: only the editable Current EP column is left. */
export const GearPlanner: Story = {
	args: {
		columns: makeEpColumns({ damage: false, healing: false, threat: false }),
		showUpdateColumn: false,
		children: rows(null, DAMAGE, false, false),
	},
};
