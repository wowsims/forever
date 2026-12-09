import type { EpMetric } from '@generated/proto/api';
import i18n from '@i18n/config';
import { Box } from '@ui-kit/Box';
import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';
import { Menu, MenuItem } from '@ui-kit/Menu';
import { Pill } from '@ui-kit/Pill';
import { NumberField } from '@ui-kit/TextField';
import { Fragment } from 'react';

import type { ApplyEpAction } from './types';
import { modalText } from './utils';

export interface EpFormulaTerm {
	metric: EpMetric;
	label: string;
	ratio: number;
	blocked: boolean;
}

export interface EpFormula {
	terms: EpFormulaTerm[];
	addable: Array<{ metric: EpMetric; label: string }>;
	onRatioChange: (metric: EpMetric, ratio: number) => void;
	onAdd: (metric: EpMetric) => void;
}

export interface EpFormulaStripProps {
	/** Absent for a spec with one metric: there is nothing to combine. */
	formula?: EpFormula;
	apply: ApplyEpAction;
}

// A ratio field reports only on blur or Enter, so a term stays while its ratio is typed through 0.
export const EpFormulaStrip = ({ formula, apply }: EpFormulaStripProps) => (
	<Box className="mb-2 flex flex-wrap items-center gap-x-2 gap-y-1">
		{formula && (
			<>
				<strong>{i18n.t('sidebar.buttons.stat_weights.modal.new_ep.label')}</strong>
				<span>=</span>
				{formula.terms.map(({ metric, label, ratio, blocked }, index) => (
					<Fragment key={metric}>
						{index > 0 && <span>+</span>}
						<span className="inline-flex items-center gap-1">
							<NumberField
								id={`ep-ratio-${metric}`}
								float
								value={ratio}
								onChange={value => formula.onRatioChange(metric, value)}
								inputClassName="ui-ep-weights-input-align-right"
							/>
							<span>×</span>
							<label htmlFor={`ep-ratio-${metric}`} className="whitespace-nowrap" data-blocked={blocked ? '' : undefined}>
								{blocked ? (
									<Pill tone="negative" size="xs">
										{label}
									</Pill>
								) : (
									label
								)}
							</label>
						</span>
					</Fragment>
				))}
				{formula.addable.length > 0 && (
					<Menu
						surface="menu"
						align="start"
						triggerRender={<Button variant="outline-secondary" size="xs" />}
						trigger={
							<>
								<Icon name="plus" />
								{modalText('formula.add_metric')}
								<Icon name="chevron-down" />
							</>
						}>
						{formula.addable.map(({ metric, label }) => (
							<MenuItem key={metric} layout="block" onClick={() => formula.onAdd(metric)}>
								{label}
							</MenuItem>
						))}
					</Menu>
				)}
			</>
		)}
		<span className="ml-auto inline-flex flex-wrap items-center justify-end gap-2">
			{apply.note && <span className="text-muted">{apply.note}</span>}
			<Button data-testid="compute-ep" className="whitespace-nowrap" disabled={apply.disabled} onClick={apply.onClick}>
				<Icon name="calculator" />
				{apply.label}
			</Button>
		</span>
	</Box>
);
