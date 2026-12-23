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
	init = Promise.resolve();

	waitForInit() {
		return this.init;
	}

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

const mount = (sim: FakeSim, applyDefaults = vi.fn()) => {
	const host = { applyDefaults, player: { getPlayerSpec: () => ({ isHealingSpec: false }) } } as never;
	const rendered = renderWithHost(<SettingsDialog open onOpenChange={() => {}} host={host} />, { sim });
	return { ...rendered, applyDefaults };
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

	it('restores defaults once the sim has loaded, reports it and toasts', async () => {
		toasts.length = 0;
		trackEvent.mockClear();
		const sim = new FakeSim();
		let finishLoading = () => {};
		sim.init = new Promise(resolve => (finishLoading = resolve));
		const { applyDefaults } = mount(sim);
		const restore = screen.getByRole<HTMLButtonElement>('button', { name: 'info.options.restore_defaults.button' });

		fireEvent.click(restore);
		expect(applyDefaults).not.toHaveBeenCalled();

		await act(async () => finishLoading());
		fireEvent.click(restore);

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
