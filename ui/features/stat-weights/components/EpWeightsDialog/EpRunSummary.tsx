import i18n from '@i18n/config';
import { formatDurationSeconds, formatToNumber } from '@sim/utils/format';
import { Box } from '@ui-kit/Box';
import { Button } from '@ui-kit/Button';
import { Icon } from '@ui-kit/Icon';
import { Pill } from '@ui-kit/Pill';

export interface EpLastRun {
	/** The iterations it completed, 0 when no progress report named them. */
	iterations: number;
	seconds: number;
	target?: { ci: string; targeted: string[]; notTargeted: string[] };
	setupChanged: boolean;
}

export interface EpRunSummaryProps {
	lastRun?: EpLastRun;
	calculate: { label: string; disabled: boolean; onClick: () => void };
}

const runText = (key: string, values: Record<string, string> = {}) => i18n.t(`sidebar.buttons.stat_weights.modal.run.${key}`, values);

const runCost = ({ iterations, seconds }: EpLastRun) =>
	[iterations > 0 && runText('iterations', { iterations: formatToNumber(iterations) }), formatDurationSeconds(seconds)].filter(Boolean).join(' · ');

export const EpRunSummary = ({ lastRun, calculate }: EpRunSummaryProps) => {
	const fresh = lastRun && !lastRun.setupChanged;
	return (
		<Box className="mb-2 flex flex-wrap items-center gap-x-2 gap-y-1">
			{!lastRun && <span className="text-muted">{runText('none')}</span>}
			{lastRun?.setupChanged && (
				<>
					<Pill tone="warning" size="xs">
						{runText('setup_changed')}
					</Pill>
					<span className="text-muted">{runText('earlier_setup')}</span>
				</>
			)}
			{fresh && (
				<>
					<span>
						<strong>{runText('last_run')}</strong> <span className="text-muted">· {runCost(lastRun)}</span>
					</span>
					{lastRun.target && lastRun.target.targeted.length > 0 && (
						<Pill tone="positive" size="xs">
							{runText('targeted', { target: lastRun.target.ci, metric: lastRun.target.targeted.join(', ') })}
						</Pill>
					)}
					{lastRun.target && lastRun.target.notTargeted.length > 0 && (
						<Pill size="xs">{runText('not_targeted', { metric: lastRun.target.notTargeted.join(', ') })}</Pill>
					)}
				</>
			)}
			<Button
				data-testid="calc-weights"
				variant={fresh ? 'secondary' : 'primary'}
				className="ml-auto whitespace-nowrap"
				disabled={calculate.disabled}
				onClick={calculate.onClick}>
				<Icon name="calculator" />
				{fresh ? runText('calculate_again') : calculate.label}
			</Button>
		</Box>
	);
};
