import i18n from '@i18n/config';
import { Icon } from '@ui-kit/Icon';
import { Spinner } from '@ui-kit/Spinner';
import { type Ref, useImperativeHandle, useState } from 'react';

import type { BulkProgressStepsHandle } from './BulkProgressSteps';

export interface DropsProgressStepsProps {
	/** 0-based step being run. The one before it is done. */
	running: number;
}

const STEPS = ['compare', 'combined'] as const;

// The two requests of a Drops run with Combined gain on, so the dialog says a second one follows the first.
export const DropsProgressSteps = ({ running }: DropsProgressStepsProps) => (
	<ol className="mb-0 grid list-none gap-1 p-0 text-left text-sm" data-testid="drops-progress-steps">
		{STEPS.map((step, index) => {
			const state = index < running ? 'done' : index === running ? 'running' : 'pending';
			return (
				<li
					key={step}
					className="flex items-center gap-2 data-[state=pending]:opacity-50"
					data-state={state}
					aria-current={state === 'running' ? 'step' : undefined}
					data-testid="drops-progress-step">
					<span className="flex w-4 shrink-0 justify-center">
						{state === 'done' && <Icon name="circle-check" className="text-success" title={i18n.t('common.progress.done')} />}
						{state === 'running' && <Spinner size="xs" tone="strong" label={i18n.t('common.progress.running')} />}
						{state === 'pending' && <span aria-hidden>{index + 1}</span>}
					</span>
					{i18n.t(`bulk_tab.progress.drops_steps.${step}`)}
				</li>
			);
		})}
	</ol>
);

/** Takes the running step through `ref`, as `HandleBulkProgressSteps` does. The combined request runs past the run's last step. */
export const HandleDropsProgressSteps = ({ ref }: { ref?: Ref<BulkProgressStepsHandle> }) => {
	const [running, setRunning] = useState(0);
	useImperativeHandle(ref, () => ({ setSteps: steps => setRunning(Math.min(steps.running, STEPS.length - 1)) }), []);
	return <DropsProgressSteps running={running} />;
};
