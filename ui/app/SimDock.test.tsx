import { RESULTS_TAB_ID, TabActivationContext } from '@features/hooks/useActivateTab';
import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

import type { SimHostObject } from './individual_sim_ui';
import { SimDock } from './SimDock';

vi.mock('@features/results/components/SimulateAction', () => ({ SimulateAction: () => <button data-testid="dps-action" /> }));
vi.mock('@features/stat-weights/components/StatWeightsAction', () => ({ StatWeightsAction: () => <button data-testid="ep-weights-action" /> }));
vi.mock('./SidebarActions', () => ({ SidebarActions: () => <div data-testid="registry-actions" /> }));
vi.mock('./NoticeNativeSim', () => ({ NoticeNativeSim: () => null }));
vi.mock('./ReleaseInfo', () => ({ SpecReleaseInfo: () => <div data-testid="release-info" /> }));
vi.mock('./SimTabs', () => ({ SimTabsStrip: () => <div data-testid="sim-tabs" /> }));
vi.mock('./SimPresetsDialog', () => ({ SimPresetsDialog: () => null }));
vi.mock('@features/character-stats', () => ({ CharacterStats: () => <div data-testid="character-stats" /> }));
vi.mock('@sim/hooks/useSimStatus', () => ({ useSimStatus: () => ({ status: 'ready', error: null }) }));
vi.mock('@features/results/components/SimResultsPanel', () => ({
	SimResultsPanel: ({ onOpenBreakdown }: { onOpenBreakdown?: () => void }) => (
		<div data-testid="results-viewer">{onOpenBreakdown && <button data-testid="results-open-breakdown" onClick={onOpenBreakdown} />}</div>
	),
	SimResultReadout: () => <span data-testid="sim-result-readout" />,
	SimWarnings: () => <div data-testid="warning-zone" />,
}));

const host = { disabled: false, simDisabled: false, warnings: {} } as SimHostObject<any>;

const renderDock = (activateTab = vi.fn()) =>
	render(
		<TabActivationContext value={activateTab}>
			<SimDock host={host} sim={{} as never} spec={{} as never} simReady />
		</TabActivationContext>,
	);

const press = (element: Element) => {
	fireEvent.pointerDown(element);
	fireEvent.mouseDown(element);
	fireEvent.pointerUp(element);
	fireEvent.mouseUp(element);
	fireEvent.click(element);
};

describe('SimDock', () => {
	it('keeps the run actions and the tabs on the bar, and the rest of the sidebar in the sheet', () => {
		renderDock();
		expect(screen.getByTestId('sim-dock').contains(screen.getByTestId('dps-action'))).toBe(true);
		expect(screen.getByTestId('sim-dock').contains(screen.getByTestId('sim-tabs'))).toBe(true);
		expect(screen.queryByTestId('sim-dock-sheet')).toBeNull();

		fireEvent.click(screen.getByTestId('sim-dock-toggle'));

		const sheet = screen.getByTestId('sim-dock-sheet');
		for (const part of ['results-viewer', 'warning-zone', 'character-stats', 'release-info']) {
			expect(sheet.contains(screen.getByTestId(part))).toBe(true);
		}
		expect(screen.getAllByTestId('dps-action')).toHaveLength(1);
	});

	it('keeps the sheet open through a press on the bar, and closes it on a press elsewhere', () => {
		renderDock();
		fireEvent.click(screen.getByTestId('sim-dock-toggle'));

		const toggle = screen.getByTestId('sim-dock-toggle');
		press(screen.getByTestId('dps-action'));
		expect(toggle.getAttribute('aria-expanded')).toBe('true');

		press(screen.getByTestId('sim-tabs'));
		expect(toggle.getAttribute('aria-expanded')).toBe('false');
	});

	it('closes the sheet when its results link opens the Results tab', () => {
		const activateTab = vi.fn();
		renderDock(activateTab);
		fireEvent.click(screen.getByTestId('sim-dock-toggle'));

		fireEvent.click(screen.getByTestId('results-open-breakdown'));

		expect(activateTab).toHaveBeenCalledWith(RESULTS_TAB_ID);
		expect(screen.getByTestId('sim-dock-toggle').getAttribute('aria-expanded')).toBe('false');
	});
});
