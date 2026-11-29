import type { ProgressMetrics } from '@generated/proto/api';
import i18n from '@i18n/config';
import { useSimHost } from '@sim/context/SimHostContext';
import { useUiStore } from '@sim/hooks/useUiStore';
import { SimRunKind } from '@sim/state/sim_store';
import { Button } from '@ui-kit/Button';
import { ButtonGroup } from '@ui-kit/ButtonGroup';
import { Icon } from '@ui-kit/Icon';
import { Popover } from '@ui-kit/Popover';
import { SidebarActionButton, SidebarDisabledContext } from '@ui-kit/SidebarActionButton';
import { useContext, useRef, useState } from 'react';
import { flushSync } from 'react-dom';

import { trackEvent } from '../../../tracking/utils';
import { SimPrecisionPopover } from './SimPrecisionPopover';

export const SimulateAction = () => {
	const host = useSimHost();
	const runs = host.sim.runs;
	const [running, setRunning] = useState(false);
	const [stopping, setStopping] = useState(false);
	const sidebarDisabled = useContext(SidebarDisabledContext);
	const powerTools = useUiStore('showPowerTools');
	// Not `runs.isAborting`: that tracks the kind's run, which the facade clears as the run settles,
	// while this tracks whether *this click's* abort is still in flight. Substituting one for the
	// other leaves the button on Stop after the next run completes.
	const waitAbort = useRef(false);

	const abort = async () => {
		if (waitAbort.current) return;
		try {
			waitAbort.current = true;
			await runs.abort(SimRunKind.IndividualSim);
		} catch (error) {
			console.error('Error on sim abort!');
			console.error(error);
		} finally {
			waitAbort.current = false;
			setStopping(false);
			if (!runs.isRunning(SimRunKind.IndividualSim)) setRunning(false);
		}
	};

	const simulate = async () => {
		const { precisionMode, targetErrorPct, iterations } = host.sim.getRunPrecision();
		const target = precisionMode === 'target';
		trackEvent({
			action: 'sim',
			category: 'simulate',
			label: target ? 'simulate_target' : 'simulate',
			value: target ? targetErrorPct : iterations,
		});
		if (runs.isRunning(SimRunKind.IndividualSim)) return;
		setRunning(true);

		host.resultsViewer.addAbortButton(() => void abort());

		await host.runIndividualSim((progress: ProgressMetrics) => {
			if (progress.finalRaidResult?.error) {
				host.resultsViewer.hideAll();
				return;
			}
			host.resultsViewer.setProgress(progress);
		});

		host.resultsViewer.removeAbortButton();
		if (!waitAbort.current) setRunning(false);
	};

	return (
		<ButtonGroup className="flex w-full" testId="sim-simulate-group">
			{running ? (
				<SidebarActionButton
					testId="sim-stop-action"
					variant="cancel"
					disabled={stopping}
					onClick={() => {
						// Synchronous: the run action reads the button back in the click's own task.
						flushSync(() => setStopping(true));
						void abort();
					}}>
					<Icon name="xmark" style="base" />
					{stopping ? i18n.t('sidebar.results.stopping') : i18n.t('sidebar.results.stop')}
				</SidebarActionButton>
			) : (
				<SidebarActionButton testId="dps-action" onClick={() => void simulate()}>
					{i18n.t('sidebar.buttons.simulate')}
				</SidebarActionButton>
			)}
			{/* A power tool; without it a run takes the defaults (`Sim.getRunPrecision`). */}
			{powerTools && (
				<Popover
					side="right"
					align="start"
					backdrop
					triggerRender={<Button variant="primary" className="shrink-0" />}
					triggerTestId="sim-precision-settings"
					triggerProps={{ 'aria-label': i18n.t('sidebar.precision.settings'), disabled: running || sidebarDisabled }}
					trigger={<Icon name="gear" />}>
					<SimPrecisionPopover sim={host.sim} />
				</Popover>
			)}
		</ButtonGroup>
	);
};
