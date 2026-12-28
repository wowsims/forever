import { saveEnchantPreset, setEnchantPresetChecked } from '@features/enchant-presets/model/enchant_presets';
import { ItemSlot } from '@generated/proto/common';
import type { Player } from '@sim/player/player';
import { ReforgeSettings } from '@sim/settings/reforge_settings';
import { SimError } from '@sim/sim';
import { renderWithHost } from '@testing/react';
import { makeBulkPlayer } from '@testing/sim/bulk_player';
import { act, fireEvent } from '@testing-library/react';
import { toastManager } from '@ui-kit/Toast';
import { renderToStaticMarkup } from 'react-dom/server';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const trackPageView = vi.fn();
const reportSimError = vi.fn();
const runState = { isRunning: false, isAborting: false, abort: vi.fn() };

vi.mock('../../../../tracking/utils', () => ({ trackEvent: vi.fn(), trackPageView: (...args: unknown[]) => trackPageView(...args) }));
vi.mock('../../../../tracking/sentry', () => ({ reportSimError: (...args: unknown[]) => reportSimError(...args) }));
vi.mock('@sim/hooks/useSimRun', () => ({ useSimRun: () => runState }));
vi.mock('./ReforgeSettingsPanel', () => ({ ReforgeSettingsPanel: () => <div data-testid="settings-body" /> }));

const { ReforgePanel } = await import('./ReforgePanel');

let player: Player<any>;
let model: any;

const renderPanel = () => renderWithHost(<ReforgePanel model={model} />, { player, sim: player.sim });

beforeEach(() => {
	trackPageView.mockClear();
	player = makeBulkPlayer({ sim: { runs: { isRunning: () => false }, getLastUsedRngSeed: () => 7 }, getEnchants: () => [] });
	model = { settings: new ReforgeSettings(player, {}), softCapsConfigWithLimits: [], previousGear: null, optimizeReforges: vi.fn() };
});

describe('ReforgePanel', () => {
	it('disables the run button while the enchant presets are on and none is checked', async () => {
		model.settings.setUseEnchantPresets(true);
		saveEnchantPreset(player, { name: 'Raid', slots: [{ slot: ItemSlot.ItemSlotBack, effectIds: [849] }] });
		const { container } = renderPanel();
		const run = container.querySelector('button')!;

		expect(run.getAttribute('aria-disabled')).toBe('true');
		await act(async () => void fireEvent.click(run));
		expect(model.optimizeReforges).not.toHaveBeenCalled();

		act(() => setEnchantPresetChecked(player, 'Raid', true));

		expect(run.hasAttribute('aria-disabled')).toBe(false);
		expect(run.disabled).toBe(false);
	});

	it('reports a crash of the optimizer and shows a user error without its marker', async () => {
		const add = vi.spyOn(toastManager, 'add');
		const { container } = renderPanel();
		const crash = new SimError('[USER_ERROR] No caps fit');
		model.optimizeReforges.mockRejectedValueOnce(crash);
		await act(async () => void fireEvent.click(container.querySelector('button')!));

		expect(reportSimError).toHaveBeenCalledExactlyOnceWith(crash, 7);
		const shown = renderToStaticMarkup(<>{add.mock.calls.at(-1)![0].body}</>);
		expect(shown).toContain('No caps fit');
		expect(shown).not.toContain('USER_ERROR');

		model.optimizeReforges.mockRejectedValueOnce(new Error('aborted'));
		await act(async () => void fireEvent.click(container.querySelector('button')!));
		expect(reportSimError).toHaveBeenCalledOnce();
	});
});
