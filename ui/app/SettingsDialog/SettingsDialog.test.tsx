import { HealingModel } from '@generated/proto/common';
import { supportedLanguages } from '@i18n/locale_service';
import { createSimStore } from '@sim/state/sim_store';
import { renderWithHost } from '@testing/react';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';

import { SettingsDialog, SettingsDialogView, type SettingsDialogViewProps } from './SettingsDialog';

vi.mock('@i18n/config', () => ({ default: { t: (key: string) => key } }));

const toasts = vi.hoisted(() => [] as Array<{ variant: string; body: unknown }>);
vi.mock('@ui-kit/Toast', async importOriginal => ({
	...(await importOriginal<typeof import('@ui-kit/Toast')>()),
	toastManager: {
		add: (options: { variant: string; body: unknown }) => {
			toasts.push(options);
			return '';
		},
		close: () => {},
	},
}));
const trackEvent = vi.hoisted(() => vi.fn());
vi.mock('../../tracking/utils', () => ({ trackEvent }));

class FakeSim {
	readonly store = createSimStore();
	wasm = Promise.resolve(true);

	isWasm() {
		return this.wasm;
	}
	setFixedRngSeed(value: number) {
		this.store.setState(state => ({ sim: { ...state.sim, fixedRngSeed: value } }));
	}
	recordLastUsedRngSeed(value: number) {
		this.store.setState(state => ({
			sim: { ...state.sim, lastUsedRngSeed: value, lastUsedRngSeedVersion: state.sim.lastUsedRngSeedVersion + 1 },
		}));
	}
	setLanguage(value: string) {
		this.store.setState(state => ({ ui: { ...state.ui, language: value } }));
	}
	getShowThreatMetrics() {
		return this.store.getState().ui.showThreatMetrics;
	}
	setShowThreatMetrics(value: boolean) {
		this.store.setState(state => ({ ui: { ...state.ui, showThreatMetrics: value } }));
	}
	getShowHealingModel() {
		return this.store.getState().ui.showHealingModel;
	}
	setShowHealingModel(value: boolean) {
		this.store.setState(state => ({ ui: { ...state.ui, showHealingModel: value } }));
	}
	setShowExperimental(value: boolean) {
		this.store.setState(state => ({ ui: { ...state.ui, showExperimental: value } }));
	}
	setShowPowerTools(value: boolean) {
		this.store.setState(state => ({ ui: { ...state.ui, showPowerTools: value } }));
	}
	setShowQuickSwap(value: boolean) {
		this.store.setState(state => ({ ui: { ...state.ui, showQuickSwap: value } }));
	}
	setStaticTooltips(value: boolean) {
		this.store.setState(state => ({ ui: { ...state.ui, staticTooltips: value } }));
	}
	setWasmConcurrency(value: number) {
		this.store.setState(state => ({ ui: { ...state.ui, wasmConcurrency: value } }));
	}
}

const mount = (sim: FakeSim, applyDefaults = vi.fn(), spec = { isHealingSpec: false, isTankSpec: false }) => {
	const player = { getPlayerSpec: () => spec, fillHealingModel: vi.fn(), setHealingModel: vi.fn() };
	const host = { applyDefaults, player } as never;
	const rendered = renderWithHost(<SettingsDialog open onOpenChange={() => {}} host={host} />, { sim });
	return { ...rendered, applyDefaults, player };
};

const byId = (id: string) => document.getElementById(id) as HTMLElement;
const concurrencyRow = () => screen.getByTestId('use-concurrency-container');

describe('SettingsDialog', () => {
	it('keeps the concurrency row mounted and hides it with the attribute when the sim is not wasm', async () => {
		const sim = new FakeSim();
		sim.wasm = Promise.resolve(false);
		mount(sim);

		expect(concurrencyRow().hidden).toBe(false);
		await waitFor(() => expect(concurrencyRow().hidden).toBe(true));
		expect(concurrencyRow().isConnected).toBe(true);
	});

	it('writes a toggle through to the sim', () => {
		const sim = new FakeSim();
		mount(sim);

		act(() => {
			fireEvent.click(byId('simui-show-threat-metrics'));
		});
		expect(sim.getShowThreatMetrics()).toBe(true);
	});

	it('turns static tooltips on when dynamic ones are turned off', () => {
		const sim = new FakeSim();
		mount(sim);

		act(() => {
			fireEvent.click(byId('simui-dynamic-tooltips'));
		});
		expect(sim.store.getState().ui.staticTooltips).toBe(true);
	});

	// A model the page stops showing must heal no one, and one it starts showing must heal at the boss's defaults.
	it('fills the healing model when it is shown and empties it when it is hidden', () => {
		const sim = new FakeSim();
		const { player } = mount(sim);

		act(() => {
			fireEvent.click(byId('simui-show-healing-model'));
		});
		expect(sim.getShowHealingModel()).toBe(true);
		expect(player.fillHealingModel).toHaveBeenCalledTimes(1);

		act(() => {
			fireEvent.click(byId('simui-show-healing-model'));
		});
		expect(sim.getShowHealingModel()).toBe(false);
		expect(player.setHealingModel).toHaveBeenCalledWith(HealingModel.create());
	});

	it('offers the healing model only on a page that is neither a tank nor a healer', () => {
		const offered = (spec: { isHealingSpec: boolean; isTankSpec: boolean }) => {
			const { unmount } = mount(new FakeSim(), vi.fn(), spec);
			const row = screen.queryByTestId('show-healing-model-picker');
			unmount();
			return row !== null;
		};

		expect(offered({ isHealingSpec: false, isTankSpec: false })).toBe(true);
		expect(offered({ isHealingSpec: false, isTankSpec: true })).toBe(false);
		expect(offered({ isHealingSpec: true, isTankSpec: false })).toBe(false);
	});

	it('follows the last used rng seed', async () => {
		const sim = new FakeSim();
		mount(sim);

		const lastUsedRngSeedText = () => screen.getByText('info.options.fixed_rng_seed.last_used').parentElement!.textContent;
		expect(lastUsedRngSeedText()).toContain('0');
		act(() => {
			sim.recordLastUsedRngSeed(1234);
		});
		await waitFor(() => expect(lastUsedRngSeedText()).toContain('1234'));
	});

	it('restores defaults, reports it and toasts', () => {
		toasts.length = 0;
		trackEvent.mockClear();
		const { applyDefaults } = mount(new FakeSim());

		act(() => {
			fireEvent.click(screen.getByRole('button', { name: 'info.options.restore_defaults.button' }));
		});

		expect(applyDefaults).toHaveBeenCalledTimes(1);
		expect(trackEvent).toHaveBeenCalledWith({ action: 'settings', category: 'restore-defaults', label: 'restore' });
		expect(toasts).toEqual([{ variant: 'success', body: 'info.options.restore_defaults.success_message' }]);
	});
});

const props = (overrides: Partial<SettingsDialogViewProps> = {}): SettingsDialogViewProps => ({
	open: true,
	onOpenChange: vi.fn(),
	fixedRngSeed: 0,
	onFixedRngSeedChange: vi.fn(),
	lastUsedRngSeed: 0,
	language: 'en',
	onLanguageChange: vi.fn(),
	showThreatMetrics: false,
	onShowThreatMetricsChange: vi.fn(),
	dynamicTooltips: true,
	onDynamicTooltipsChange: vi.fn(),
	showHealingModel: false,
	onShowHealingModelChange: vi.fn(),
	showHealingModelRow: false,
	showDamageMetrics: false,
	onShowDamageMetricsChange: vi.fn(),
	showDamageMetricsRow: false,
	showExperimental: false,
	onShowExperimentalChange: vi.fn(),
	showPowerTools: false,
	onShowPowerToolsChange: vi.fn(),
	showQuickSwap: true,
	onShowQuickSwapChange: vi.fn(),
	wasmConcurrency: 0,
	onWasmConcurrencyChange: vi.fn(),
	showConcurrency: true,
	maxWorkers: 4,
	firefox: false,
	onApplyDefaults: vi.fn(),
	...overrides,
});

describe('SettingsDialogView', () => {
	it('offers Off and two up to the maximum worker count', async () => {
		render(<SettingsDialogView {...props({ maxWorkers: 4 })} />);

		await userEvent.click(byId('simui-concurrent-workers-picker'));
		expect(screen.getAllByRole('option').map(option => option.textContent)).toEqual(['info.options.use_multiple_cpu_cores.off', '2', '3', '4']);
	});

	it('selects English for a language it does not know', () => {
		render(<SettingsDialogView {...props({ language: '' })} />);

		expect(byId('simui-language-picker').textContent).toBe(supportedLanguages.en);
	});
});
