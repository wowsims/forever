import { EpMetric } from '@generated/proto/api';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { fn } from 'storybook/test';

import { EpFormulaStrip } from './EpFormulaStrip';

const { EpMetricDps: DPS, EpMetricTps: TPS, EpMetricDtps: DTPS, EpMetricTmi: TMI, EpMetricDeath: DEATH } = EpMetric;

const TANK_FORMULA = {
	terms: [
		{ metric: TPS, label: 'TPS EP', ratio: 1, blocked: false },
		{ metric: DTPS, label: 'DTPS EP', ratio: 1, blocked: false },
	],
	addable: [
		{ metric: DPS, label: 'DPS EP' },
		{ metric: TMI, label: 'TMI EP' },
		{ metric: DEATH, label: 'Death EP' },
	],
	onRatioChange: fn(),
	onAdd: fn(),
};

const meta = {
	title: 'Features/StatWeights/EpWeightsDialog/Components/EpFormulaStrip',
	component: EpFormulaStrip,
	tags: ['autodocs'],
	args: {
		formula: TANK_FORMULA,
		apply: { label: 'Apply to Current EP', disabled: false, note: 'widest ± 10.49 (1% Parry)', onClick: fn() },
	},
	argTypes: { formula: { control: false } },
} satisfies Meta<typeof EpFormulaStrip>;

export default meta;
type Story = StoryObj<typeof meta>;

/** A tank's default: TPS and DTPS count, and the other metrics can be added. */
export const Default: Story = {};

export const BeforeACalculation: Story = {
	args: { apply: { label: 'Apply to Current EP', disabled: true, note: 'Calculate the stat weights first.', onClick: fn() } },
};

/** A term without values is marked, and the reason takes the widest ± place. */
export const Blocked: Story = {
	args: {
		formula: { ...TANK_FORMULA, terms: [{ ...TANK_FORMULA.terms[0], blocked: true }, TANK_FORMULA.terms[1]] },
		apply: { label: 'Apply to Current EP', disabled: true, note: 'Strength does not move TPS enough to measure.', onClick: fn() },
	},
};

/** Every shown metric counts, so there is no metric to add. */
export const EveryMetricAdded: Story = {
	args: { formula: { ...TANK_FORMULA, addable: [] } },
};

/** A spec with one metric gets no formula, only the button. */
export const OneMetric: Story = {
	args: { formula: undefined, apply: { label: 'Apply DPS EP to Current EP', disabled: false, note: 'widest ± 0.10 (Agility)', onClick: fn() } },
};
