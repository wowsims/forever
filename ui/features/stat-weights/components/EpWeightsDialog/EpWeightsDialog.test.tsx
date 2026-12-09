// The store, the worker and the saved-data manager are stubbed. Every source the view reads is
// driven directly.
import { EpMetric, EpPlan, EpPlanMetric, ErrorOutcomeType, ProgressMetrics, type StatWeightsCalcRequest, StatWeightsResult } from '@generated/proto/api';
import { Class, ItemSlot, PseudoStat, Spec, Stat } from '@generated/proto/common';
import { DatabaseFilters } from '@generated/proto/ui';
import { SimHostProvider } from '@sim/context/SimHostContext';
import { WeaponSkillGroup } from '@sim/player/weapon_skill_groups';
import { Stats, UnitStat } from '@sim/proto/stats';
import type { PrecisionSettings } from '@sim/settings/precision';
import { SimRuns } from '@sim/sim_runs';
import { createSimStore, patchKeyed, patchSlice, PLAYER_FIELDS, seedKeyed, type SimStore, zeroVersions } from '@sim/state/sim_store';
import { formatDurationSeconds } from '@sim/utils/format';
import { makeStatWeightsResult } from '@testing/storybook/fixtures/stat-weights';
import { act, fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { PortalContainerContext } from '@ui-kit/hooks/usePortalContainer';
import { useState } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { EpWeightsDialog } from './EpWeightsDialog';

const source = vi.hoisted(() => {
	const listeners = new Map<string, Set<() => void>>();
	// One identity per key, like the real module: `useStoreSubscribe` resubscribes on every
	// source identity change, so a fake handing out a fresh function per call renders forever.
	const sources = new Map<string, ((onChange: () => void) => () => void) & { key: string }>();
	return {
		listeners,
		subscribe: (key: string) => {
			let existing = sources.get(key);
			if (!existing) {
				existing = Object.assign(
					(onChange: () => void) => {
						const set = listeners.get(key) ?? new Set<() => void>();
						listeners.set(key, set);
						set.add(onChange);
						return () => set.delete(onChange);
					},
					{ key },
				);
				sources.set(key, existing);
			}
			return existing;
		},
		notify: (key: string) => listeners.get(key)?.forEach(listener => listener()),
		count: () => [...listeners.values()].reduce((total, set) => total + set.size, 0),
	};
});

// The run flags live in the real store, so this one delegates instead of using the fake source:
// `useSimRun` reads them back through `useSyncExternalStore` and needs a notification that fires.
const runsStore = vi.hoisted(() => ({ store: null as { subscribe: (onChange: () => void) => () => void } | null }));

vi.mock('@sim/state/subscriptions', () => {
	const combined = new Map<string, (onChange: () => void) => () => void>();
	const runs = (onChange: () => void) => runsStore.store!.subscribe(onChange);
	return {
		// `useDisplayMetrics` folds its three ui fields into one source. The real `subscribeAll` collapses
		// same-store selectors into one, which a mock cannot, so it fans out and unsubscribes each.
		subscribeAll: (subs: Array<((onChange: () => void) => () => void) & { key?: string }>) => {
			const key = subs.map(sub => sub.key ?? '?').join('|');
			let existing = combined.get(key);
			if (!existing) {
				existing = (onChange: () => void) => {
					const unsubs = subs.map(sub => sub(onChange));
					return () => unsubs.forEach(unsub => unsub());
				};
				combined.set(key, existing);
			}
			return existing;
		},
		subscribePlayerField: (_player: unknown, field: string) => source.subscribe(`player:${field}`),
		subscribeUiField: (_sim: unknown, field: string) => source.subscribe(`ui:${field}`),
		subscribeSimField: (_sim: unknown, field: string) => source.subscribe(`sim:${field}`),
		subscribeStatWeightsChange: () => source.subscribe('statWeights'),
		subscribePlayerStatWeightsField: () => source.subscribe('statWeights'),
		subscribeRunState: () => runs,
	};
});

// Real stat names, because the vitest i18n stub answers with the enum key and the id-sanitising
// defect is about the spaces a real name has.
const STAT_NAMES: Partial<Record<Stat, string>> = {
	[Stat.StatStrength]: 'Strength',
	[Stat.StatAgility]: 'Agility',
	[Stat.StatCritRating]: 'Crit',
	[Stat.StatSpellDamage]: 'Spell Damage',
	[Stat.StatArmor]: 'Armor',
};
vi.mock('@i18n/localization', () => ({
	translateStat: (stat: Stat) => STAT_NAMES[stat] ?? `Stat ${stat}`,
	translatePseudoStat: (pseudoStat: PseudoStat) => (pseudoStat === PseudoStat.PseudoStatSpellHitPercent ? 'Spell Hit Percent' : `Pseudo ${pseudoStat}`),
}));

vi.mock('../SavedEpWeights', () => ({ SavedEpWeights: () => null }));

// The vitest i18n stub has no resources, so `t` answers with the key and never interpolates. This keeps the
// key and shows the interpolation beside it.
vi.mock('@i18n/config', () => ({
	default: {
		t: (key: string, options: Record<string, unknown> = {}) => {
			const { refStatName, time, error, target, unit, reference, metric, ci, stat } = options;
			const shown = [refStatName, time, error, target, unit, reference, metric, ci, stat].filter(Boolean).join(' ');
			return shown ? `${key}[${shown}]` : key;
		},
	},
}));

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
vi.mock('../../../../tracking/utils', () => ({ trackEvent }));

const { EpMetricDps: DPS, EpMetricHps: HPS, EpMetricTps: TPS, EpMetricDtps: DTPS, EpMetricTmi: TMI, EpMetricDeath: DEATH } = EpMetric;
const STRENGTH = UnitStat.fromStat(Stat.StatStrength);
const AGILITY = UnitStat.fromStat(Stat.StatAgility);
const STAMINA = UnitStat.fromStat(Stat.StatStamina);
const CRIT = UnitStat.fromStat(Stat.StatCritRating);
const ARMOR = UnitStat.fromStat(Stat.StatArmor);

type OnProgress = (metrics: ProgressMetrics) => void;

class FakePlayer {
	storeKey = 0;
	readonly sim: { store: SimStore };
	epRatios = [1, 0, 0, 0, 0, 0];
	readonly refStats: { dpsRefStat?: Stat; healRefStat?: Stat; tankRefStat?: Stat } = {};
	readonly playerClass = { classID: Class.ClassWarrior };
	playerSpec = { isHealingSpec: true };
	computeStatWeights = vi.fn<(plan: EpPlan, onProgress: OnProgress, iterations?: number) => Promise<StatWeightsResult>>(async plan => simulate(plan));
	weaponSlots: ItemSlot[] = [];

	constructor(store: SimStore) {
		this.sim = { store };
		seedKeyed(store, 'players', this.storeKey, { epWeights: new Stats(), v: zeroVersions(PLAYER_FIELDS) } as never);
	}

	get epWeights(): Stats {
		return this.sim.store.getState().players[this.storeKey].epWeights;
	}
	set epWeights(next: Stats) {
		patchKeyed(this.sim.store, 'players', this.storeKey, { epWeights: next }, ['epWeights']);
	}

	getClass() {
		return Class.ClassWarrior;
	}
	getSpec() {
		return Spec.SpecUnknown;
	}
	getEpWeights() {
		return this.epWeights;
	}
	setEpWeights(weights: Stats) {
		this.epWeights = weights;
	}
	getEpRatios() {
		return this.epRatios.slice();
	}
	setEpRatios(ratios: number[]) {
		this.epRatios = ratios;
		source.notify('player:epRatios');
	}
	holdsWeaponIn(slot: ItemSlot) {
		return this.weaponSlots.includes(slot);
	}
	getRefStat(kind: 'dpsRefStat' | 'healRefStat' | 'tankRefStat') {
		return this.refStats[kind];
	}
	setRefStat(kind: 'dpsRefStat' | 'healRefStat' | 'tankRefStat', stat: Stat | undefined) {
		this.refStats[kind] = stat;
		source.notify('player:epRefStat');
	}
}

class FakeSettings {
	excludedStats: Stat[] = [];
	excludedPseudoStats: PseudoStat[] = [];
	precision: PrecisionSettings = { precisionMode: 'iterations', iterations: 0, target: 0.01, maxIterationMultiplier: 0 };

	setPrecision(patch: Partial<PrecisionSettings>) {
		this.precision = { ...this.precision, ...patch };
		source.notify('statWeights');
	}
	setStatExcluded(stat: UnitStat, exclude: boolean) {
		const list = stat.isStat() ? this.excludedStats : this.excludedPseudoStats;
		const value = stat.isStat() ? stat.getStat() : stat.getPseudoStat();
		const at = list.indexOf(value as never);
		if (exclude && at === -1) list.push(value as never);
		if (!exclude && at !== -1) list.splice(at, 1);
		source.notify('statWeights');
	}
}

const rootElem = document.createElement('div');
rootElem.className = 'sim-ui';

let player: FakePlayer;
let settings: FakeSettings;
let host: any;
let abortType: ReturnType<typeof vi.fn>;

// What the fake sim measures: a stat's weight in every metric, unless the stat has an entry of its own for the metric.
let weights: Array<[stat: UnitStat, weight: number, metric?: EpMetric]>;
let droppedMetrics: EpMetric[];

const weightOf = (stat: UnitStat, metric: EpMetric) => {
	const ofStat = weights.filter(([weighed]) => weighed.equals(stat));
	return (ofStat.find(entry => entry[2] === metric) ?? ofStat.find(entry => entry[2] === undefined))?.[1] ?? 0;
};
const simulate = (plan: EpPlan) => makeStatWeightsResult({ plan, weightOf, droppedMetrics });

const recompute = async ({ plan }: StatWeightsCalcRequest, references: EpPlanMetric[]) => {
	const metrics = plan!.metrics.map(entry => {
		const reference = references.find(({ metric }) => metric === entry.metric)!.reference;
		return { ...entry, reference, targeted: entry.targeted && reference === entry.reference };
	});
	return { ...simulate({ ...plan!, metrics }), measurement: { ...simulate(plan!).measurement! } };
};

const setup = () => {
	source.listeners.clear();
	toasts.length = 0;
	weights = [
		[STRENGTH, 2],
		[AGILITY, 1],
	];
	droppedMetrics = [];
	const store = createSimStore();
	patchSlice(store, 'ui', { showPowerTools: true });
	player = new FakePlayer(store);
	settings = new FakeSettings();
	abortType = vi.fn().mockResolvedValue(undefined);
	runsStore.store = store;
	const runs = new SimRuns(store, { abortType: abortType as unknown as (mask: number) => Promise<void> });
	host = {
		rootElem,
		player,
		getStorageKey: (keyPart: string) => `test${keyPart}`,
		sim: {
			showThreatMetrics: false,
			getShowThreatMetrics() {
				return this.showThreatMetrics;
			},
			// `useDisplayMetrics` reads all three through one subscription.
			getShowDamageMetrics: () => true,
			getShowHealingMetrics: () => true,
			raid: { getPlayer: () => undefined },
			recomputeStatWeights: vi.fn(recompute),
			getFilters: () => DatabaseFilters.clone(store.getState().sim.filters),
			setFilters: (filters: DatabaseFilters) => patchSlice(store, 'sim', { filters: DatabaseFilters.clone(filters) }),
			store,
			runs,
			signalManager: { abortType },
		},
		individualConfig: {
			epStats: [Stat.StatStrength, Stat.StatAgility, Stat.StatCritRating],
			epPseudoStats: [PseudoStat.PseudoStatSpellHitPercent],
			epReferenceStat: Stat.StatStrength,
			defaults: { epWeights: new Stats().withStat(Stat.StatAgility, 7) },
		},
	};
};

// `SimApp` owns the open state. The harness stands in for it, and records what the dialog asks for.
const openChanges: boolean[] = [];
const DialogHarness = () => {
	const [open, setOpen] = useState(true);
	return (
		<>
			<button type="button" data-testid="toggle-open" onClick={() => setOpen(!open)} />
			<EpWeightsDialog
				open={open}
				onOpenChange={next => {
					openChanges.push(next);
					setOpen(next);
				}}
				settings={settings as never}
			/>
		</>
	);
};

const renderDialog = () => {
	document.body.appendChild(rootElem);
	openChanges.length = 0;
	return render(
		<PortalContainerContext value={rootElem}>
			<SimHostProvider host={host}>
				<DialogHarness />
			</SimHostProvider>
		</PortalContainerContext>,
	);
};

const click = (element: Element) =>
	act(async () => {
		fireEvent.click(element);
	});

const popup = () => rootElem.querySelector('[data-testid="ep-weights-menu"]')!;
const table = () => popup().querySelector('[data-testid="results-ep-table"]')!;
const pickOption = async (id: string, index: number) => {
	await userEvent.click(popup().querySelector<HTMLElement>(`#${id}`)!);
	await userEvent.click(screen.getAllByRole('option')[index]);
};
const rowFor = (name: string) => [...table().querySelectorAll('tbody tr')].find(row => row.firstElementChild?.textContent === name)!;
const includeToggle = (name: string) => rowFor(name).querySelector<HTMLInputElement>('[data-testid="swcalc-include-toggle"] input')!;
const clickInclude = (name: string) => click(rowFor(name).querySelector('[data-testid="swcalc-include-toggle"] [data-testid="boolean-picker-input"]')!);
const epValue = (name: string) => rowFor(name).querySelector('[data-column-type="ep"] [data-testid="results-avg"]')!;
const savedEps = (...stats: UnitStat[]) => stats.map(stat => player.epWeights.getUnitStat(stat));
const calculate = () => popup().querySelector<HTMLButtonElement>('[data-testid="calc-weights"]')!;
const updateEp = () => table().querySelector('[data-testid="ep-ratios"] [data-testid="compute-ep"]')!;
const header = (column: string) =>
	[...table().querySelectorAll('thead tr:first-child th')].find(
		th => th.querySelector('span')?.textContent === `sidebar.buttons.stat_weights.modal.${column}.label`,
	)!;
const copyButton = (column: string) => header(column).querySelector('[data-testid="col-action"]')!;
const notice = (column: string) => header(column).querySelector('[data-testid="col-notice"]')?.getAttribute('aria-label');
const tooltip = (element: Element) => element.getAttribute('data-tooltip-content');
// A button that keeps its tooltip while disabled stays focusable, so it has no `disabled` attribute.
const isDisabled = (button: Element) => button.hasAttribute('data-disabled');
const problem = (key: string, ...names: string[]) =>
	`sidebar.buttons.stat_weights.modal.problems.${key}${names.length ? `[${names.map(name => METRIC_NAMES[name] ?? name).join(' ')}]` : ''}`;
const METRIC_NAMES: Record<string, string> = Object.fromEntries(
	['dps', 'hps', 'tps', 'dtps', 'tmi', 'cod'].map(key => [key.toUpperCase(), `sidebar.results.metrics.${key}.label`]),
);
const sentPlan = () => player.computeStatWeights.mock.calls[0][0];
const showMetric = (metric: 'Damage' | 'Healing' | 'Threat', shown: boolean) =>
	act(async () => {
		if (metric === 'Threat') host.sim.showThreatMetrics = shown;
		else host.sim[`getShow${metric}Metrics`] = () => shown;
		source.notify(`ui:show${metric}Metrics`);
	});

const statFilterTrigger = () => popup().querySelector<HTMLElement>('[data-testid="ep-stat-filter-button"]')!;
const openStatFilter = () => click(statFilterTrigger());
const statFilterBox = (stat: UnitStat) => rootElem.querySelector<HTMLElement>(`#ep-stat-filter-${stat.getKey()}`)!;
const precisionText = (key: string) => `common.precision.${key}`;

describe('EpWeightsDialog', () => {
	beforeEach(setup);

	// A gear planner gets no Calculate button, no computed columns, no Update column and no reference picker.
	it('gives a gear planner only the editable Current EP column', () => {
		host.simDisabled = true;
		host.sim.showThreatMetrics = true;
		renderDialog();

		expect(popup().querySelector('[data-testid="calc-weights"]')).toBeNull();
		expect(popup().querySelector('[data-testid="ep-reference-options"]')).toBeNull();
		const headers = [...table().querySelectorAll('thead tr:first-child th')];
		expect(headers.map(th => th.textContent)).toEqual([
			'sidebar.buttons.stat_weights.modal.column_headers.stat',
			'sidebar.buttons.stat_weights.modal.current_ep.label',
		]);
		expect(table().querySelectorAll('thead tr').length).toBe(1);
		expect(rowFor('Agility').querySelector('[data-testid="swcalc-include-toggle"]')).toBeNull();
		expect(rowFor('Agility').querySelector('[data-testid="current-ep"] input')).not.toBeNull();
		expect(popup().textContent).toContain('sidebar.buttons.stat_weights.modal.percent_weights_description');
		expect(popup().textContent).not.toContain('sidebar.buttons.stat_weights.modal.simulated_step_description');
	});

	it('shows the spec stats, and a stat ticked in the stat filter without an include toggle', async () => {
		renderDialog();
		const names = () => [...table().querySelectorAll('tbody tr')].map(row => row.firstElementChild!.textContent);
		expect(names()).toEqual(['Strength', 'Agility', '1% Crit', '1% Spell Hit']);

		await openStatFilter();
		await click(statFilterBox(STAMINA));

		const unweighted = STAMINA.getFullName(Class.ClassWarrior);
		expect(names()).toEqual(['Strength', 'Agility', unweighted, '1% Crit', '1% Spell Hit']);
		expect(includeToggle(unweighted)).toBeNull();
		expect(includeToggle('Strength')).not.toBeNull();
	});

	it('drops the row of a spec stat hidden in the stat filter, and still weights that stat', async () => {
		renderDialog();

		await openStatFilter();
		await click(statFilterBox(AGILITY));
		expect(rowFor('Agility')).toBeUndefined();

		await click(calculate());
		expect(sentPlan().stats).toEqual([Stat.StatStrength, Stat.StatAgility, Stat.StatCritRating]);
	});

	it("shows and weights a hand's weapon skill where a spec showing melee weapon skill weights that hand's weapon DPS and the hand holds a weapon", async () => {
		const mainHandSkill = UnitStat.fromPseudoStat(PseudoStat.PseudoStatMainHandWeaponSkill);
		const offHandSkill = UnitStat.fromPseudoStat(PseudoStat.PseudoStatOffHandWeaponSkill);
		host.individualConfig.epPseudoStats = [PseudoStat.PseudoStatMainHandDps, PseudoStat.PseudoStatOffHandDps];
		host.individualConfig.displayWeaponSkillGroups = [WeaponSkillGroup.Melee];
		player.weaponSlots = [ItemSlot.ItemSlotMainHand];
		player.epWeights = new Stats().withPseudoStat(PseudoStat.PseudoStatOffHandWeaponSkill, 9);
		weights.push([mainHandSkill, 10]);
		renderDialog();

		expect(rowFor(mainHandSkill.getWeightName(Class.ClassWarrior))).toBeDefined();
		expect(rowFor(offHandSkill.getWeightName(Class.ClassWarrior))).toBeUndefined();
		await click(calculate());
		expect(sentPlan().pseudoStats).toEqual([PseudoStat.PseudoStatMainHandDps, PseudoStat.PseudoStatOffHandDps, PseudoStat.PseudoStatMainHandWeaponSkill]);

		await click(copyButton('dps_ep'));
		expect(savedEps(mainHandSkill, offHandSkill)).toEqual([5, 9]);
	});

	it('switches the table between EP and weight columns, and keeps that and the stat filter in step across a close and reopen', async () => {
		const { getByTestId } = renderDialog();
		const select = () => popup().querySelector<HTMLElement>('#ep-type-select')!;
		expect(table().getAttribute('data-stats-type')).toBe('ep');
		await pickOption('ep-type-select', 1);
		expect(table().getAttribute('data-stats-type')).toBe('weight');
		await openStatFilter();
		await click(statFilterBox(STAMINA));

		await click(getByTestId('toggle-open'));
		expect(rootElem.querySelector('[data-testid="ep-weights-menu"]')).toBeNull();
		await click(getByTestId('toggle-open'));

		expect(table().getAttribute('data-stats-type')).toBe('weight');
		expect(select().textContent).toBe('sidebar.buttons.stat_weights.modal.weights');
		expect(rowFor(STAMINA.getFullName(Class.ClassWarrior))).toBeTruthy();
	});

	it('gives every EP-ratio picker a unique id, and writes each ratio at its own index', () => {
		host.sim.showThreatMetrics = true;
		renderDialog();
		const ids = [...table().querySelectorAll('[data-testid="ep-ratios"] input')].map(input => input.id);
		expect(ids).toHaveLength(12);
		expect(new Set(ids).size).toBe(12);
		expect(ids.slice(0, 2)).toEqual(['ep-ratio-weight-0', 'ep-ratio-ep-0']);

		const input = table().querySelector<HTMLInputElement>('#ep-ratio-ep-2')!;
		act(() => {
			input.value = '0.5';
			fireEvent.change(input);
		});
		expect(player.epRatios).toEqual([1, 0, 0.5, 0, 0, 0]);
	});

	it('sanitises the include-toggle id, and disables the toggle on the reference stat', () => {
		renderDialog();
		expect(includeToggle('1% Spell Hit').id).toBe('sw-stat-toggle-1%spellhit');
		expect(rowFor('1% Crit').querySelector('[data-testid="current-ep"] input')!.id).toBe('ep-weight-stat-crit');

		expect(includeToggle('Strength').disabled).toBe(true);
		expect(includeToggle('Agility').disabled).toBe(false);
	});

	it('carries the stat enum on each reference option, writes it, and follows it in the column tooltip', async () => {
		renderDialog();
		// The options run Strength, Agility, Crit.
		await userEvent.click(popup().querySelector<HTMLElement>('#ep-ref-stat-damage')!);
		expect(screen.getAllByRole('option').map(option => option.getAttribute('aria-selected'))).toEqual(['true', 'false', 'false']);
		await userEvent.keyboard('{Escape}');

		const label = () => tooltip(header('dps_ep').querySelector('span')!);
		expect(label()).toContain('Strength');

		await pickOption('ep-ref-stat-damage', 1);
		expect(player.getRefStat('dpsRefStat')).toBe(Stat.StatAgility);
		expect(label()).toContain('Agility');
		expect(label()).not.toContain('Strength');
	});

	it('restores the default EPs, leaving excluded stats alone', async () => {
		host.sim.showThreatMetrics = true;
		host.individualConfig.defaults.epWeights = new Stats().withStat(Stat.StatAgility, 7).withStat(Stat.StatStrength, 11);
		renderDialog();
		act(() => {
			player.setEpWeights(new Stats().withStat(Stat.StatAgility, 3));
			settings.setStatExcluded(AGILITY, true);
		});

		await click(copyButton('current_ep'));

		expect(savedEps(STRENGTH, AGILITY)).toEqual([11, 3]);
	});

	it('disables Update EP and every copy button before a calculation, each with the reason, and leaves Restore Default EP alone', async () => {
		player.epWeights = new Stats().withStat(Stat.StatAgility, 3);
		renderDialog();

		for (const button of [updateEp(), copyButton('dps_weight'), copyButton('dps_ep'), copyButton('hps_ep')]) {
			expect([isDisabled(button), tooltip(button)]).toEqual([true, problem('not_calculated')]);
			await click(button);
		}
		expect(savedEps(STRENGTH, AGILITY)).toEqual([0, 3]);
		expect(isDisabled(copyButton('current_ep'))).toBe(false);
		expect(notice('dps_ep')).toBeUndefined();
	});

	it('folds the ratios into the current EP weights on Update EP, per stats type', async () => {
		renderDialog();
		await click(calculate());
		act(() => player.setEpWeights(new Stats().withStat(Stat.StatStrength, 5)));

		await click(updateEp());
		expect(savedEps(STRENGTH, AGILITY)).toEqual([1, 0.5]);

		await pickOption('ep-type-select', 1);
		await click(updateEp());
		expect(savedEps(STRENGTH, AGILITY)).toEqual([2, 1]);
	});

	it('names the widest ± Update EP writes, as the table shows it', async () => {
		weights.push([CRIT, 0.4]);
		renderDialog();
		await click(calculate());
		const widest = (ci: string, stat: string) => `sidebar.buttons.stat_weights.modal.tooltips.compute_weighted_ep_widest[${ci} ${stat}]`;

		// Crit's EP of 0.2 per point is 2.8 per 1%, and each ± is 5% of its value.
		expect(tooltip(updateEp())).toBe(widest('0.14', '1% Crit'));

		await clickInclude('1% Crit');
		expect(tooltip(updateEp())).toBe(widest('0.05', 'Strength'));
	});

	it('keeps the saved EP of a stat the run did not weigh on Update EP and copy', async () => {
		player.epWeights = new Stats().withUnitStat(STAMINA, 6);
		renderDialog();
		await click(calculate());

		await click(updateEp());
		expect(savedEps(STRENGTH, STAMINA)).toEqual([1, 6]);
		await click(copyButton('dps_weight'));
		expect(savedEps(STRENGTH, STAMINA)).toEqual([2, 6]);
	});

	it('keeps the saved EP of a weighed stat without a row on Update EP and copy', async () => {
		const armorNoMods = UnitStat.fromStat(Stat.StatArmorNoMods);
		weights.push([armorNoMods, 4]);
		player.computeStatWeights.mockImplementation(async plan => simulate({ ...plan, stats: [...plan.stats, Stat.StatArmorNoMods] }));
		player.epWeights = new Stats().withUnitStat(armorNoMods, 6);
		renderDialog();
		await click(calculate());

		await click(updateEp());
		expect(savedEps(STRENGTH, armorNoMods)).toEqual([1, 6]);
		await click(copyButton('dps_weight'));
		expect(savedEps(STRENGTH, armorNoMods)).toEqual([2, 6]);
	});

	describe('calculating', () => {
		const holdRun = () => {
			const run = {} as { report: (metrics: Parameters<typeof ProgressMetrics.create>[0]) => void; finish: () => void };
			player.computeStatWeights.mockImplementation(
				(plan, onProgress) =>
					new Promise(resolve => {
						run.report = metrics => onProgress(ProgressMetrics.create(metrics));
						run.finish = () => resolve(simulate(plan));
					}),
			);
			return run;
		};
		const progressDialog = () => rootElem.querySelector('[data-testid="progress-tracker-dialog"]')!;

		it('runs, shows progress, and fills the table, greying the columns whose EP ratio is zero', async () => {
			const run = holdRun();
			renderDialog();

			await click(calculate());
			expect(trackEvent).toHaveBeenCalledWith({ action: 'sim', category: 'stat_weights', label: 'calculate' });
			expect(player.computeStatWeights).toHaveBeenCalledWith(
				EpPlan.create({
					stats: [Stat.StatStrength, Stat.StatAgility, Stat.StatCritRating],
					pseudoStats: [PseudoStat.PseudoStatSpellHitPercent],
					metrics: [
						{ metric: DPS, reference: Stat.StatStrength },
						{ metric: HPS, reference: Stat.StatStrength },
					],
				}),
				expect.any(Function),
				undefined,
			);

			const progress = progressDialog();
			expect(progress.hasAttribute('hidden')).toBe(false);
			expect(popup().hasAttribute('hidden')).toBe(false);
			// Read off the *outer* popup: Base UI counts the dialogs nested inside it, and it only counts
			// this one because the progress dialog is rendered among the EP dialog's own children. A
			// sibling would leave it at 0 and make the inner backdrop an outside press on the outer.
			expect((popup() as HTMLElement).style.getPropertyValue('--nested-dialogs')).toBe('1');

			act(() => run.report({ completedSims: 2, totalSims: 8, completedIterations: 250, totalIterations: 1000 }));
			expect(progress.querySelector('[data-testid="progress-tracker-modal-progress-text"]')!.textContent).toBe('250/1000');
			expect(progress.querySelector('[data-testid="progress-tracker-modal-progress-title"]')).toBeNull();

			await act(async () => run.finish());

			expect(progressDialog()).toBeNull();
			const strength = rowFor('Strength');
			expect(strength.querySelector('[data-column-type="weight"] [data-testid="results-avg"]')!.textContent).toBe('2.00');
			expect(epValue('Strength').textContent).toBe('1.00');
			expect(epValue('Agility').textContent).toBe('0.50');

			const cells = [...strength.querySelectorAll('[data-testid="stdev-cell"]')];
			expect(cells[0].hasAttribute('data-unused')).toBe(false);
			expect(cells[2].hasAttribute('data-unused')).toBe(true);
		});

		it('reads out a Target ± run’s widest EP ± against the target under the bar, the target alone before a ±, with the bar on the iterations and a row per stat the run names', async () => {
			const run = holdRun();
			renderDialog();
			await click(calculate());
			const progress = progressDialog();
			const readout = () => progress.querySelector('[data-testid="progress-tracker-modal-progress-text"]')!.textContent;

			const statRows = () =>
				[...progress.querySelectorAll('[data-testid="ep-stat-progress-row"]')].map(row => [
					row.querySelector('td')!.textContent,
					row.getAttribute('data-state'),
				]);
			const open = [Stat.StatStrength, Stat.StatAgility].map(unitStat => ({ unitStat, progress: 0, done: false }));
			const names = [STRENGTH, AGILITY].map(stat => stat.getWeightName(player.getClass()));

			act(() => run.report({ completedSims: 0, totalSims: 8, completedIterations: 300, totalIterations: 0, precisionTarget: 0.05, weightStats: open }));
			expect(readout()).toBe('sidebar.precision.running_unit_target[0.05 sidebar.buttons.stat_weights.modal.ep]');
			expect(statRows()).toEqual(names.map(name => [name, 'running']));

			act(() =>
				run.report({
					completedSims: 2,
					totalSims: 8,
					completedIterations: 1000,
					totalIterations: 4000,
					precisionError: 0.1234,
					precisionTarget: 0.05,
					weightStats: [
						{ unitStat: Stat.StatStrength, progress: 1, done: true },
						{ unitStat: Stat.StatAgility, progress: 0.4, done: false },
					],
				}),
			);
			expect(readout()).toBe('sidebar.precision.running_unit[0.123 0.05 sidebar.buttons.stat_weights.modal.ep]');
			expect(progress.querySelector('[role="progressbar"]')!.getAttribute('aria-valuenow')).toBe('0.25');
			expect(statRows()).toEqual([
				[names[0], 'done'],
				[names[1], 'running'],
			]);

			act(() => run.report({ finalWeightResult: simulate(sentPlan()) }));
			expect(readout()).toBe('sidebar.precision.running_unit[0.123 0.05 sidebar.buttons.stat_weights.modal.ep]');

			await act(async () => run.finish());
		});

		it('lists each metric that leaves the target while the run goes on, with the reference that cannot be measured', async () => {
			const run = holdRun();
			player.refStats.healRefStat = Stat.StatAgility;
			renderDialog();
			await click(calculate());
			const weightStats = [{ unitStat: Stat.StatStrength, progress: 0.1, done: false }];
			const dropped = () => [...progressDialog().querySelectorAll('[data-testid="ep-dropped-metric"]')].map(line => line.textContent);

			act(() => run.report({ weightStats }));
			expect(dropped()).toEqual([]);
			act(() => run.report({ weightStats, weightDroppedMetrics: [HPS] }));
			expect(dropped()).toEqual([`sidebar.buttons.stat_weights.modal.progress.metric_dropped[Agility ${METRIC_NAMES.HPS}]`]);

			await act(async () => run.finish());
		});

		it('shows the time left beside the elapsed time once an iteration is done, and raises it when Target ± plans more', async () => {
			const run = holdRun();
			renderDialog();
			vi.useFakeTimers();
			try {
				await click(calculate());
				const elapsedLine = () => rootElem.querySelector('[data-testid="time-elapsed"]')!.parentElement!.textContent;
				const shown = (elapsed: number, left?: number) =>
					`common.elapsed_time: ${formatDurationSeconds(elapsed)}${left === undefined ? '' : ` · common.time_left[${formatDurationSeconds(left)}]`}`;

				act(() => run.report({ completedSims: 0, totalSims: 8, completedIterations: 0, totalIterations: 1000 }));
				act(() => vi.advanceTimersByTime(1000));
				expect(elapsedLine()).toBe(shown(1));

				// 3 s for 250 of 1000 iterations: 9 s for the other 750.
				act(() => vi.advanceTimersByTime(1000));
				act(() => run.report({ completedSims: 2, totalSims: 8, completedIterations: 250, totalIterations: 1000 }));
				act(() => vi.advanceTimersByTime(1000));
				expect(elapsedLine()).toBe(shown(3, 9));

				// A higher projection brings the total to 4000: 28 s left at that rate, which the shown time climbs toward.
				act(() => run.report({ completedSims: 8, totalSims: 14, completedIterations: 500, totalIterations: 4000 }));
				act(() => vi.advanceTimersByTime(1000));
				expect(elapsedLine()).toBe(shown(4, 14));

				await act(async () => run.finish());
				expect(progressDialog()).toBeNull();
			} finally {
				vi.useRealTimers();
			}
		});

		it('marks the EP cell against the current weight with a live colour utility, and not at all when they match', async () => {
			renderDialog();
			act(() => player.setEpWeights(new Stats().withStat(Stat.StatAgility, 0.5)));

			await click(calculate());

			expect(epValue('Strength').getAttribute('data-sign')).toBe('positive');
			expect([...epValue('Strength').classList]).toEqual(['text-success']);
			expect(epValue('Agility').getAttribute('data-sign')).toBeNull();
			expect([...epValue('Agility').classList]).toEqual([]);

			act(() => player.setEpWeights(new Stats().withStat(Stat.StatAgility, 9)));
			expect(epValue('Agility').getAttribute('data-sign')).toBe('negative');
			expect([...epValue('Agility').classList]).toEqual(['text-danger']);
		});

		it('leaves a stat excluded from the calculation out of the run, and shows N/A for it', async () => {
			renderDialog();
			act(() => settings.setStatExcluded(AGILITY, true));

			await click(calculate());
			expect(sentPlan().stats).toEqual([Stat.StatStrength, Stat.StatCritRating]);
			expect(epValue('Agility').hasAttribute('data-notapplicable')).toBe(true);
		});

		it('shows N/A for a stat unticked after the run and writes it no EP, and shows its value again once ticked', async () => {
			player.epWeights = new Stats().withStat(Stat.StatAgility, 3);
			renderDialog();
			await click(calculate());

			await clickInclude('Agility');
			expect(settings.excludedStats).toEqual([Stat.StatAgility]);
			expect(epValue('Agility').hasAttribute('data-notapplicable')).toBe(true);
			await click(updateEp());
			expect(savedEps(STRENGTH, AGILITY)).toEqual([1, 3]);
			await click(copyButton('dps_weight'));
			expect(savedEps(STRENGTH, AGILITY)).toEqual([2, 3]);

			await clickInclude('Agility');
			expect(epValue('Agility').textContent).toBe('0.50');
		});

		it('aborts through the progress dialog and leaves the EP dialog open', async () => {
			holdRun();
			renderDialog();
			await click(calculate());
			abortType.mockClear();

			await click(rootElem.querySelector('button[data-testid="progress-tracker-modal-cancel-btn"]')!);

			expect(abortType).toHaveBeenCalledTimes(1);
			expect(openChanges).toEqual([]);
			expect(popup().hasAttribute('hidden')).toBe(false);
		});

		it('stays usable after the pre-run abort rejects', async () => {
			abortType.mockRejectedValueOnce(new Error('worker gone'));
			renderDialog();

			await click(calculate());
			expect(player.computeStatWeights).not.toHaveBeenCalled();
			expect(calculate().disabled).toBe(false);

			await click(calculate());
			expect(player.computeStatWeights).toHaveBeenCalledTimes(1);
		});

		it('aborts the run in flight when the dialog is closed', async () => {
			const run = holdRun();
			renderDialog();

			await click(calculate());
			expect(calculate().disabled).toBe(true);
			// The pre-run abort has already fired. This counts only the one the close triggers.
			abortType.mockClear();

			await click(popup().querySelector('button[data-testid="sim-dialog-close"]')!);
			expect(abortType).toHaveBeenCalledTimes(1);

			await act(async () => run.finish());
		});

		it('reports a thrown run, then an aborted one, and closes afterwards without aborting', async () => {
			player.computeStatWeights.mockRejectedValueOnce(new Error('sim exploded'));
			renderDialog();

			await click(calculate());
			expect(toasts).toEqual([{ variant: 'error', body: 'sim exploded' }]);
			expect(calculate().disabled).toBe(false);
			expect(progressDialog()).toBeNull();

			player.computeStatWeights.mockResolvedValue(StatWeightsResult.create({ error: { type: ErrorOutcomeType.ErrorOutcomeAborted } }));
			await click(calculate());
			expect(toasts).toEqual([
				{ variant: 'error', body: 'sim exploded' },
				{ variant: 'info', body: 'sidebar.buttons.stat_weights.modal.notifications.cancelled' },
			]);
			expect(epValue('Strength').hasAttribute('data-notapplicable')).toBe(true);

			abortType.mockClear();
			await click(popup().querySelector('button[data-testid="sim-dialog-close"]')!);
			expect(openChanges).toEqual([false]);
			expect(abortType).not.toHaveBeenCalled();
		});

		it('holds the shown DPS, HPS and TPS to the target ± and no other metric, each against its chosen reference stat, with no iteration count', async () => {
			player.refStats.dpsRefStat = Stat.StatAgility;
			player.refStats.healRefStat = Stat.StatIntellect;
			host.sim.showThreatMetrics = true;
			settings.precision = { precisionMode: 'target', iterations: 4000, target: 0.02, maxIterationMultiplier: 4 };
			renderDialog();

			await click(calculate());
			expect(player.computeStatWeights).toHaveBeenCalledWith(
				EpPlan.create({
					stats: [Stat.StatStrength, Stat.StatAgility, Stat.StatCritRating, Stat.StatIntellect, Stat.StatArmor],
					pseudoStats: [PseudoStat.PseudoStatSpellHitPercent],
					metrics: [
						{ metric: DPS, reference: Stat.StatAgility, targeted: true },
						{ metric: HPS, reference: Stat.StatIntellect, targeted: true },
						{ metric: TPS, reference: Stat.StatAgility, targeted: true },
						{ metric: DTPS, reference: Stat.StatArmor },
						{ metric: TMI, reference: Stat.StatArmor },
						{ metric: DEATH, reference: Stat.StatArmor },
					],
					target: { epCi: 0.02, maxIterationMultiplier: 4 },
				}),
				expect.any(Function),
				undefined,
			);
		});

		it('runs the saved iteration count in iterations mode', async () => {
			settings.precision = { precisionMode: 'iterations', iterations: 4000, target: 0.02, maxIterationMultiplier: 4 };
			renderDialog();

			await click(calculate());
			const [plan, , iterations] = player.computeStatWeights.mock.calls[0];
			expect([plan.target, iterations]).toEqual([undefined, 4000]);
		});

		it('weighs and shows the spec DPS reference stat when the player picked none', async () => {
			host.individualConfig.dpsRefStat = Stat.StatAgility;
			renderDialog();

			await userEvent.click(popup().querySelector<HTMLElement>('#ep-ref-stat-damage')!);
			expect(screen.getAllByRole('option').map(option => option.getAttribute('aria-selected'))).toEqual(['false', 'true', 'false']);
			await userEvent.keyboard('{Escape}');

			await click(calculate());
			expect(sentPlan().metrics[0]).toMatchObject({ metric: DPS, reference: Stat.StatAgility });
		});

		it('counts a DPS reference stat excluded before as included: its toggle is on and locked, the run weighs it, its row shows it, and Update EP and copy write it', async () => {
			host.individualConfig.dpsRefStat = Stat.StatAgility;
			settings.excludedStats = [Stat.StatAgility, Stat.StatCritRating];
			renderDialog();

			const toggle = includeToggle('Agility');
			expect([toggle.checked, toggle.disabled]).toEqual([true, true]);
			await click(calculate());
			expect(sentPlan().stats).toEqual([Stat.StatStrength, Stat.StatAgility]);
			expect(epValue('Agility').textContent).toBe('1.00');

			await click(updateEp());
			expect(savedEps(AGILITY)).toEqual([1]);
			act(() => player.setEpWeights(new Stats().withStat(Stat.StatAgility, 3)));
			await click(copyButton('dps_ep'));
			expect(savedEps(AGILITY)).toEqual([1]);
			expect(settings.excludedStats).toEqual([Stat.StatAgility, Stat.StatCritRating]);
		});

		it('counts the mitigation reference stat excluded before as included while threat shows, and the run weighs it', async () => {
			player.refStats.tankRefStat = Stat.StatAgility;
			settings.excludedStats = [Stat.StatAgility];
			host.sim.showThreatMetrics = true;
			renderDialog();

			const toggle = includeToggle('Agility');
			expect([toggle.checked, toggle.disabled]).toEqual([true, true]);
			await click(calculate());
			expect(sentPlan().stats).toContain(Stat.StatAgility);
		});

		it('leaves a hidden metric’s saved EP ratio out of Update EP and the EP colouring, and keeps it saved', async () => {
			weights.push([STRENGTH, 1, HPS], [AGILITY, 5, HPS]);
			player.epRatios = [1, 1, 0, 0, 0, 0];
			host.sim.showThreatMetrics = true;
			renderDialog();
			await click(calculate());
			await showMetric('Healing', false);

			act(() => player.setEpWeights(new Stats().withStat(Stat.StatAgility, 0.5)));
			expect(epValue('Agility').getAttribute('data-sign')).toBeNull();

			await click(updateEp());
			expect(savedEps(STRENGTH, AGILITY)).toEqual([1, 0.5]);
			await pickOption('ep-type-select', 1);
			await click(updateEp());
			expect(savedEps(STRENGTH, AGILITY)).toEqual([2, 1]);
			expect(player.epRatios).toEqual([1, 1, 0, 0, 0, 0]);
		});

		it('runs a healer showing only healing against the HPS reference, and neither locks nor adds the DPS reference stat', async () => {
			host.sim.getShowDamageMetrics = () => false;
			host.individualConfig.dpsRefStat = Stat.StatSpellDamage;
			settings.excludedStats = [Stat.StatAgility];
			renderDialog();

			expect(rowFor('Spell Damage')).toBeUndefined();
			await click(calculate());
			expect(sentPlan().stats).toEqual([Stat.StatStrength, Stat.StatCritRating]);
			expect(sentPlan().metrics).toEqual([{ metric: HPS, reference: Stat.StatStrength, targeted: false }]);

			act(() => player.setRefStat('dpsRefStat', Stat.StatAgility));
			const toggle = includeToggle('Agility');
			expect([toggle.checked, toggle.disabled]).toEqual([false, false]);
		});

		it('gives a healer showing damage a row for the Spell Damage DPS reference outside its spec stats, weighs it, and keeps it an excludable row and a choice after another pick', async () => {
			host.individualConfig.dpsRefStat = Stat.StatSpellDamage;
			renderDialog();

			const dpsChoices = async () => {
				await userEvent.click(popup().querySelector<HTMLElement>('#ep-ref-stat-damage')!);
				const options = screen.getAllByRole('option').map(option => [option.textContent, option.getAttribute('aria-selected')]);
				await userEvent.keyboard('{Escape}');
				return options;
			};
			expect(await dpsChoices()).toContainEqual(['Spell Damage', 'true']);

			const toggle = includeToggle('Spell Damage');
			expect([toggle.checked, toggle.disabled]).toEqual([true, true]);
			await click(calculate());
			expect(sentPlan().stats).toEqual([Stat.StatStrength, Stat.StatAgility, Stat.StatCritRating, Stat.StatSpellDamage]);
			expect(sentPlan().metrics.map(({ reference }) => reference)).toEqual([Stat.StatSpellDamage, Stat.StatStrength]);
			expect(host.individualConfig.epStats).toEqual([Stat.StatStrength, Stat.StatAgility, Stat.StatCritRating]);

			await pickOption('ep-ref-stat-damage', 1);
			expect(player.getRefStat('dpsRefStat')).toBe(Stat.StatAgility);
			expect(await dpsChoices()).toContainEqual(['Spell Damage', 'false']);
			expect([includeToggle('Spell Damage').checked, includeToggle('Spell Damage').disabled]).toEqual([true, false]);
			await clickInclude('Spell Damage');
			expect(settings.excludedStats).toEqual([Stat.StatSpellDamage]);
			expect(includeToggle('Spell Damage').checked).toBe(false);
		});

		it('still updates from a healer’s healing-only run after damage shows, whose columns read N/A and ask for a new calculation', async () => {
			player.epRatios = [0, 1, 0, 0, 0, 0];
			host.sim.getShowDamageMetrics = () => false;
			host.individualConfig.dpsRefStat = Stat.StatSpellDamage;
			renderDialog();
			await click(calculate());
			await showMetric('Damage', true);

			const reason = problem('metric_not_weighed', 'DPS');
			expect(epValue('Agility').hasAttribute('data-notapplicable')).toBe(true);
			expect(epValue('Spell Damage').hasAttribute('data-notapplicable')).toBe(true);
			expect([notice('dps_ep'), notice('hps_ep')]).toEqual([reason, undefined]);
			expect([isDisabled(copyButton('dps_ep')), tooltip(copyButton('dps_ep'))]).toEqual([true, reason]);

			act(() => player.setEpWeights(new Stats().withStat(Stat.StatStrength, 5)));
			await click(updateEp());
			expect(savedEps(STRENGTH, AGILITY)).toEqual([1, 0.5]);

			act(() => player.setEpRatios([1, 1, 0, 0, 0, 0]));
			expect([isDisabled(updateEp()), tooltip(updateEp())]).toEqual([true, reason]);
		});

		it('disables Calculate with no metric shown', () => {
			host.sim.getShowDamageMetrics = () => false;
			host.sim.getShowHealingMetrics = () => false;
			renderDialog();

			expect(calculate().disabled).toBe(true);
		});

		it('shows the DPS/TPS reference picker while threat shows without damage, and offers each picker the spec stats and the spec’s own reference', async () => {
			host.sim.getShowDamageMetrics = () => false;
			host.sim.showThreatMetrics = true;
			host.individualConfig.dpsRefStat = Stat.StatSpellDamage;
			renderDialog();

			const choices = async (id: string) => {
				await userEvent.click(popup().querySelector<HTMLElement>(`#${id}`)!);
				const names = screen.getAllByRole('option').map(option => option.textContent);
				await userEvent.keyboard('{Escape}');
				return names;
			};
			expect(await choices('ep-ref-stat-damage')).toEqual(['Strength', 'Agility', 'Crit', 'Spell Damage']);
			expect(await choices('ep-ref-stat-healing')).toEqual(['Strength', 'Agility', 'Crit']);
			expect(await choices('ep-ref-stat-threat')).toEqual(['Strength', 'Agility', 'Crit', 'Armor']);
		});

		it('leaves healing out of the run, the columns and the reference stats for a spec that does not heal', async () => {
			player.playerSpec = { isHealingSpec: false };
			host.sim.showThreatMetrics = true;
			renderDialog();

			await click(calculate());
			expect(sentPlan().metrics.map(({ metric }) => metric)).toEqual([DPS, TPS, DTPS, TMI, DEATH]);
			expect(header('dps_ep')).toBeDefined();
			expect(header('hps_ep')).toBeUndefined();
			expect(popup().querySelector('#ep-ref-stat-healing')).toBeNull();
			expect(popup().querySelector('#ep-ref-stat-damage')).not.toBeNull();
		});

		it('hides the precision block without power tools and runs to the default target, whatever is saved', async () => {
			patchSlice(host.sim.store, 'ui', { showPowerTools: false });
			settings.precision = { precisionMode: 'iterations', iterations: 4000, target: 0.02, maxIterationMultiplier: 4 };
			renderDialog();

			expect(popup().querySelector('#ep-precision-iterations, #ep-precision-target')).toBeNull();
			await click(calculate());

			const [plan, , iterations] = player.computeStatWeights.mock.calls[0];
			expect([plan.target, iterations]).toEqual([{ epCi: 0.1, maxIterationMultiplier: 0 }, undefined]);
			expect(settings.precision.iterations).toBe(4000);
		});

		it('disables Calculate in Target ± mode while the target is empty, and enables it in iterations mode', () => {
			settings.precision = { precisionMode: 'target', iterations: 0, target: 0.02, maxIterationMultiplier: 0 };
			renderDialog();
			expect(calculate().disabled).toBe(false);

			fireEvent.change(popup().querySelector('#ep-precision-target')!, { target: { value: '' } });
			expect(settings.precision.target).toBe(0);
			expect(calculate().disabled).toBe(true);

			fireEvent.click(screen.getByRole('button', { name: precisionText('mode_iterations') }));
			expect(calculate().disabled).toBe(false);
		});

		it('shows the iteration count with the sim setting as placeholder in iterations mode, and the target and cap alone in target mode', () => {
			renderDialog();
			const iterations = popup().querySelector<HTMLInputElement>('#ep-precision-iterations')!;
			expect([iterations.value, iterations.placeholder]).toEqual(['', String(host.sim.store.getState().sim.iterations)]);
			expect(popup().querySelector('#ep-precision-target')).toBeNull();

			fireEvent.change(iterations, { target: { value: '4000' } });
			expect(settings.precision.iterations).toBe(4000);

			fireEvent.click(screen.getByRole('button', { name: precisionText('mode_target') }));
			const cap = popup().querySelector<HTMLInputElement>('#ep-precision-max-multiplier')!;
			expect([cap.value, cap.placeholder]).toEqual(['', precisionText('max_multiplier_none')]);
			expect(popup().querySelector('#ep-precision-iterations')).toBeNull();

			fireEvent.change(cap, { target: { value: '4' } });
			expect(settings.precision.maxIterationMultiplier).toBe(4);
		});

		it('keeps four decimals of the target', () => {
			settings.precision = { precisionMode: 'target', iterations: 0, target: 0.0025, maxIterationMultiplier: 0 };
			renderDialog();
			const target = popup().querySelector<HTMLInputElement>('#ep-precision-target')!;
			expect(target.value).toBe('0.0025');

			fireEvent.change(target, { target: { value: '0.0075' } });
			expect(settings.precision.target).toBe(0.0075);
		});
	});

	describe('a column without EPs', () => {
		it('says in its header, its copy button and Update EP that its metric was dropped, reads 0, and still copies its weights', async () => {
			droppedMetrics = [DPS];
			player.epWeights = new Stats().withStat(Stat.StatStrength, 5);
			renderDialog();
			await click(calculate());

			const reason = problem('dropped', 'Strength', 'DPS');
			expect(epValue('Agility').textContent).toBe('0.00');
			expect(epValue('Strength').getAttribute('data-sign')).toBeNull();
			expect([notice('dps_ep'), notice('hps_ep'), notice('dps_weight')]).toEqual([reason, undefined, undefined]);
			for (const button of [copyButton('dps_ep'), updateEp()]) {
				expect([isDisabled(button), tooltip(button)]).toEqual([true, reason]);
				await click(button);
			}
			expect(savedEps(STRENGTH, AGILITY)).toEqual([5, 0]);

			await click(copyButton('dps_weight'));
			expect(savedEps(STRENGTH, AGILITY)).toEqual([2, 1]);
		});

		it('does not block Update EP while its ratio is 0', async () => {
			droppedMetrics = [HPS];
			renderDialog();
			await click(calculate());
			expect(isDisabled(updateEp())).toBe(false);

			act(() => player.setEpRatios([1, 0.5, 0, 0, 0, 0]));
			expect([isDisabled(updateEp()), tooltip(updateEp())]).toEqual([true, problem('dropped', 'Strength', 'HPS')]);
		});

		it('names the reference that weighs nothing in the metric', async () => {
			weights.push([ARMOR, 3, DTPS]);
			host.sim.showThreatMetrics = true;
			renderDialog();
			await click(calculate());

			expect(notice('dtps_ep')).toBeUndefined();
			expect(notice('tmi_ep')).toBe(problem('reference_weighs_nothing', 'Armor', 'TMI'));
		});
	});

	it('says which EP columns a Target ± run did not hold to the target, and nothing after a run without one', async () => {
		weights.push([ARMOR, 3]);
		host.sim.showThreatMetrics = true;
		renderDialog();
		const notices = () => ['dps_ep', 'hps_ep', 'tps_ep', 'dtps_ep', 'tmi_ep', 'death_ep', 'dtps_weight'].map(notice);

		await click(calculate());
		expect(notices()).toEqual(Array(7).fill(undefined));

		act(() => settings.setPrecision({ precisionMode: 'target' }));
		await click(calculate());
		const outside = 'sidebar.buttons.stat_weights.modal.not_held_to_target';
		expect(notices()).toEqual([undefined, undefined, undefined, outside, outside, outside, undefined]);
		expect(isDisabled(copyButton('dtps_ep'))).toBe(false);
	});

	describe('a reference picked after a run', () => {
		it('has the result computed again from the measurement, with no new run', async () => {
			renderDialog();
			await click(calculate());
			const { measurement } = await player.computeStatWeights.mock.results[0].value;

			await pickOption('ep-ref-stat-damage', 1);
			expect(host.sim.recomputeStatWeights).toHaveBeenCalledExactlyOnceWith(measurement, [
				EpPlanMetric.create({ metric: DPS, reference: Stat.StatAgility }),
				EpPlanMetric.create({ metric: HPS, reference: Stat.StatStrength }),
			]);
			expect([epValue('Strength').textContent, epValue('Agility').textContent]).toEqual(['2.00', '1.00']);
			expect(player.computeStatWeights).toHaveBeenCalledTimes(1);

			await click(updateEp());
			expect(savedEps(STRENGTH, AGILITY)).toEqual([2, 1]);
		});

		it('asks for a new calculation when the run did not weigh it, and keeps its saved EP', async () => {
			settings.excludedStats = [Stat.StatCritRating];
			player.epWeights = new Stats().withStat(Stat.StatCritRating, 4).withStat(Stat.StatStrength, 1).withStat(Stat.StatAgility, 0.8);
			renderDialog();
			await click(calculate());

			await act(async () => player.setRefStat('dpsRefStat', Stat.StatCritRating));
			const reason = problem('reference_not_weighed', 'Crit', 'DPS');
			expect(epValue('1% Crit').hasAttribute('data-notapplicable')).toBe(true);
			expect(notice('dps_ep')).toBe(reason);
			for (const button of [updateEp(), copyButton('dps_ep')]) {
				expect([isDisabled(button), tooltip(button)]).toEqual([true, reason]);
				await click(button);
			}
			expect(savedEps(CRIT, STRENGTH, AGILITY)).toEqual([4, 1, 0.8]);

			await click(copyButton('dps_weight'));
			expect(savedEps(CRIT, STRENGTH, AGILITY)).toEqual([4, 2, 1]);
		});

		it('drops an answer another pick has overtaken', async () => {
			renderDialog();
			await click(calculate());
			const answers: Array<() => void> = [];
			host.sim.recomputeStatWeights.mockImplementation(
				(...args: Parameters<typeof recompute>) => new Promise(resolve => answers.push(() => resolve(recompute(...args)))),
			);

			weights.push([CRIT, 4]);
			await act(async () => player.setRefStat('dpsRefStat', Stat.StatAgility));
			await act(async () => player.setRefStat('dpsRefStat', Stat.StatCritRating));
			await act(async () => answers[1]());
			expect(epValue('Strength').textContent).toBe('0.50');

			await act(async () => answers[0]());
			expect(epValue('Strength').textContent).toBe('0.50');
			expect(host.sim.recomputeStatWeights).toHaveBeenCalledTimes(2);
		});

		it('reports a failed answer once, and keeps the values with the reference they divide by', async () => {
			renderDialog();
			await click(calculate());
			host.sim.recomputeStatWeights.mockRejectedValue(new Error('no answer'));

			await act(async () => player.setRefStat('dpsRefStat', Stat.StatAgility));
			expect(toasts).toEqual([{ variant: 'error', body: 'no answer' }]);
			expect(host.sim.recomputeStatWeights).toHaveBeenCalledTimes(1);
			expect(epValue('Agility').textContent).toBe('0.50');
			expect(tooltip(header('dps_ep').querySelector('span')!)).toContain('Strength');
		});
	});

	it.each(['iterations', 'target'] as const)('divides HPS by the spec’s reference in %s mode when only the DPS reference is picked', async precisionMode => {
		player.refStats.dpsRefStat = Stat.StatAgility;
		settings.precision = { precisionMode, iterations: 4000, target: 0.02, maxIterationMultiplier: 4 };
		renderDialog();

		await click(calculate());
		expect(sentPlan().metrics.map(({ reference }) => reference)).toEqual([Stat.StatAgility, Stat.StatStrength]);
		const eps = [...rowFor('Agility').querySelectorAll('[data-column-type="ep"] [data-testid="results-avg"]')].map(value => value.textContent);
		expect(eps).toEqual(['1.00', '0.50']);
	});

	// A percent pseudo-stat's weight, school hit included, is stored per percentage point, and a rating's per
	// rating point. Both are shown per percentage point.
	describe('percent pseudo-stats', () => {
		const RANGED_HIT = UnitStat.fromPseudoStat(PseudoStat.PseudoStatRangedHitPercent);
		const FIRE_HIT = UnitStat.fromPseudoStat(PseudoStat.PseudoStatSchoolHitPercentFire);
		const rangedHitRow = () => rowFor(RANGED_HIT.getWeightName(Class.ClassWarrior));
		const fireHitRow = () => rowFor(FIRE_HIT.getWeightName(Class.ClassWarrior));
		const shown = (row: Element, columnType: 'weight' | 'ep') => row.querySelector(`[data-column-type="${columnType}"]`)!.textContent;
		const currentEpInput = (row: Element) => row.querySelector<HTMLInputElement>('[data-testid="current-ep"] input')!;
		const editCurrentEp = (row: Element, value: string) =>
			act(() => {
				const input = currentEpInput(row);
				input.value = value;
				fireEvent.change(input);
			});

		beforeEach(() => {
			host.individualConfig.epPseudoStats = [PseudoStat.PseudoStatRangedHitPercent, PseudoStat.PseudoStatSchoolHitPercentFire];
		});

		it('shows the computed weight, EP and ± per percentage point, and copies the stored unit', async () => {
			weights = [
				[STRENGTH, 1],
				[RANGED_HIT, 9.28],
				[FIRE_HIT, 23.2],
				[CRIT, 1.2],
			];
			renderDialog();
			await click(calculate());

			for (const columnType of ['weight', 'ep'] as const) {
				expect(shown(rangedHitRow(), columnType)).toBe('9.28 (0.46)');
				expect(shown(fireHitRow(), columnType)).toBe('23.20 (1.16)');
				expect(shown(rowFor('1% Crit'), columnType)).toBe('16.80 (0.84)');
			}

			await click(copyButton('dps_ep'));
			expect(savedEps(RANGED_HIT, FIRE_HIT)).toEqual([9.28, 23.2]);
			expect(currentEpInput(rangedHitRow()).value).toBe('9.28');
		});

		it('shows the current EP per percentage point, and stores an edit in the stored unit', () => {
			renderDialog();
			act(() =>
				player.setEpWeights(
					new Stats()
						.withPseudoStat(PseudoStat.PseudoStatRangedHitPercent, 9.28)
						.withPseudoStat(PseudoStat.PseudoStatSchoolHitPercentFire, 23.2)
						.withStat(Stat.StatCritRating, 1.15),
				),
			);

			expect(currentEpInput(rangedHitRow()).value).toBe('9.28');
			expect(currentEpInput(fireHitRow()).value).toBe('23.20');
			expect(currentEpInput(rowFor('1% Crit')).value).toBe('16.10');

			editCurrentEp(rangedHitRow(), '10.00');
			expect(player.epWeights.getPseudoStat(PseudoStat.PseudoStatRangedHitPercent)).toBe(10);
			expect(currentEpInput(rangedHitRow()).value).toBe('10.00');

			editCurrentEp(rowFor('1% Crit'), '1.40');
			expect(player.epWeights.getStat(Stat.StatCritRating)).toBe(0.1);
			expect(currentEpInput(rowFor('1% Crit')).value).toBe('1.40');
		});

		it('stores an edit without float noise, and reads it back as typed', () => {
			renderDialog();
			editCurrentEp(rowFor('1% Crit'), '1.23');
			expect(player.epWeights.getStat(Stat.StatCritRating)).toBe(0.087857);
			expect(currentEpInput(rowFor('1% Crit')).value).toBe('1.23');
		});
	});

	it('drops every subscription when it unmounts', () => {
		const { unmount } = renderDialog();
		expect(source.count()).toBeGreaterThan(0);
		unmount();
		expect(source.count()).toBe(0);
	});
});
