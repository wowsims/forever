// The store, the worker and the saved-data manager are stubbed. Every source the view reads is
// driven directly.
import { EpMetric, EpPlan, EpPlanMetric, ErrorOutcomeType, ProgressMetrics, type StatWeightsCalcRequest, StatWeightsResult } from '@generated/proto/api';
import { Class, EquipmentSpec, ItemSlot, ItemSpec, PseudoStat, Spec, Stat } from '@generated/proto/common';
import { DatabaseFilters } from '@generated/proto/ui';
import { SimHostProvider } from '@sim/context/SimHostContext';
import { WeaponSkillGroup } from '@sim/player/weapon_skill_groups';
import { Stats, UnitStat } from '@sim/proto/stats';
import type { PrecisionSettings } from '@sim/settings/precision';
import { SimRuns } from '@sim/sim_runs';
import { createSimStore, patchKeyed, patchSlice, PLAYER_FIELDS, seedKeyed, type SimStore, zeroVersions } from '@sim/state/sim_store';
import { formatDurationSeconds } from '@sim/utils/format';
import { makeStatWeightsResult } from '@testing/storybook/fixtures/stat-weights';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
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

vi.mock('@sim/state/subscriptions', async importOriginal => {
	const { shallowArrayEquals } = await importOriginal<typeof import('@sim/state/subscriptions')>();
	const combined = new Map<string, (onChange: () => void) => () => void>();
	const runs = (onChange: () => void) => runsStore.store!.subscribe(onChange);
	return {
		shallowArrayEquals,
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
			const { refStatName, time, error, target, unit, reference, metric, ci, stat, iterations, columns } = options;
			const shown = [refStatName, time, error, target, unit, reference, metric, ci, stat, iterations, columns].filter(Boolean).join(' ');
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

// Only `asSpec` is read: the setup a run is for compares gear by its identity key.
const gearWith = (itemId: number) => ({ asSpec: () => EquipmentSpec.create({ items: [ItemSpec.create({ id: itemId })] }) }) as never;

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
		seedKeyed(store, 'players', this.storeKey, { epWeights: new Stats(), gear: gearWith(1), v: zeroVersions(PLAYER_FIELDS) } as never);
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
		this.bump('epRatios');
		source.notify('player:epRatios');
	}
	// The store write a real setter makes, which the setup a run is for leaves out.
	private bump(field: 'epRatios' | 'epRefStat') {
		patchKeyed(this.sim.store, 'players', this.storeKey, {}, [field]);
	}
	holdsWeaponIn(slot: ItemSlot) {
		return this.weaponSlots.includes(slot);
	}
	getRefStat(kind: 'dpsRefStat' | 'healRefStat' | 'tankRefStat') {
		return this.refStats[kind];
	}
	setRefStat(kind: 'dpsRefStat' | 'healRefStat' | 'tankRefStat', stat: Stat | undefined) {
		this.refStats[kind] = stat;
		this.bump('epRefStat');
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
// The name leads the first cell, before the help icon and any reference tag.
const rowName = (row: Element) => row.firstElementChild?.firstElementChild?.firstChild?.textContent;
const rowNames = () => [...table().querySelectorAll('tbody tr')].map(rowName);
const rowFor = (name: string) => [...table().querySelectorAll('tbody tr')].find(row => rowName(row) === name)!;
const tagsOf = (name: string) => [...rowFor(name).querySelectorAll('td:first-child [data-testid="pill"]')].map(tag => tag.textContent);
const includeToggle = (name: string) => rowFor(name).querySelector<HTMLInputElement>('[data-testid="swcalc-include-toggle"] input')!;
const clickInclude = (name: string) => click(rowFor(name).querySelector('[data-testid="swcalc-include-toggle"] [data-testid="boolean-picker-input"]')!);
const epValue = (name: string) => rowFor(name).querySelector('[data-column-type="ep"] [data-testid="results-avg"]')!;
const savedEps = (...stats: UnitStat[]) => stats.map(stat => player.epWeights.getUnitStat(stat));
const calculate = () => popup().querySelector<HTMLButtonElement>('[data-testid="calc-weights"]')!;
const apply = () => popup().querySelector('[data-testid="compute-ep"]')!;
// The widest ± or the reason Apply is disabled, beside the button.
const applyNote = () => apply().previousElementSibling?.textContent;
const ratioInput = (metric: EpMetric) => popup().querySelector<HTMLInputElement>(`#ep-ratio-${metric}`);
const termLabel = (metric: EpMetric) => popup().querySelector(`label[for="ep-ratio-${metric}"]`);
const termLabels = () => [...popup().querySelectorAll('label[for^="ep-ratio-"]')].map(label => label.textContent);
const isBlockedTerm = (metric: EpMetric) => termLabel(metric)!.hasAttribute('data-blocked');
const textButton = (key: string) => screen.queryByRole('button', { name: `sidebar.buttons.stat_weights.modal.${key}` });
const showColumns = () => click(textButton('formula.show_columns')!);
const lockTooltip = (name: string) =>
	rowFor(name).querySelector('[data-testid="swcalc-include-toggle"] [data-tooltip-content]')?.getAttribute('data-tooltip-content');
const newEpCell = (name: string) => rowFor(name).querySelector('[data-testid="current-ep"]')!.previousElementSibling!;
const keptTag = (name: string) => rowFor(name).querySelector('[data-testid="current-ep"] [data-tooltip-content]');
const headerKeys = () =>
	[...table().querySelectorAll('thead tr:first-child th')].map(th =>
		th.querySelector('span')?.textContent?.replace('sidebar.buttons.stat_weights.modal.', '').replace('.label', ''),
	);
const header = (column: string) =>
	[...table().querySelectorAll('thead tr:first-child th')].find(
		th => th.querySelector('span')?.textContent === `sidebar.buttons.stat_weights.modal.${column}.label`,
	)!;
const copyButton = (column: string) => header(column).querySelector('[data-testid="col-action"]')!;
const noticeChip = (column: string) => header(column).querySelector('[data-testid="col-notice"]');
// The full sentence a notice chip carries as its tooltip.
const notice = (column: string) => noticeChip(column)?.closest('[data-tooltip-content]')?.getAttribute('data-tooltip-content') ?? undefined;
const refTrigger = (column: string) => header(column).querySelector<HTMLElement>('[data-testid="ref-stat-select"]');
// The menu's items as [name, marked as the current pick], read with the menu open.
const refChoices = async (column: string) => {
	await userEvent.click(refTrigger(column)!);
	const choices = screen.getAllByRole('menuitemradio').map(item => [item.textContent, item.getAttribute('aria-checked') === 'true']);
	const heading = screen.getByRole('menu').firstElementChild!.textContent;
	await userEvent.keyboard('{Escape}');
	return { heading, choices };
};
const pickRef = async (column: string, name: string) => {
	await userEvent.click(refTrigger(column)!);
	await userEvent.click(screen.getByRole('menuitemradio', { name }));
};
const summary = () => calculate().parentElement!.textContent;
const runText = (key: string) => `sidebar.buttons.stat_weights.modal.run.${key}`;
const missingText = (key: string) => `sidebar.buttons.stat_weights.modal.weigh.${key}`;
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

	// A gear planner gets no run summary, no computed columns, no Weigh column, no Apply and no reference picker.
	it('gives a gear planner only the editable Current EP column', () => {
		host.simDisabled = true;
		host.sim.showThreatMetrics = true;
		renderDialog();

		expect(popup().querySelector('[data-testid="calc-weights"]')).toBeNull();
		expect(popup().textContent).not.toContain(runText('none'));
		expect(popup().querySelector('[data-testid="compute-ep"]')).toBeNull();
		expect(popup().querySelector('[data-testid="ref-stat-select"]')).toBeNull();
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
		expect(rowNames()).toEqual(['Strength', 'Agility', '1% Crit', '1% Spell Hit']);

		await openStatFilter();
		await click(statFilterBox(STAMINA));

		const unweighted = STAMINA.getFullName(Class.ClassWarrior);
		expect(rowNames()).toEqual(['Strength', 'Agility', unweighted, '1% Crit', '1% Spell Hit']);
		expect(includeToggle(unweighted)).toBeNull();
		expect(includeToggle('Agility')).not.toBeNull();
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

	it('shows a New EP term for each shown metric with a ratio, labelled by the shown column, and saves an edited ratio at its own index', async () => {
		host.sim.showThreatMetrics = true;
		player.epRatios = [1, 0, 0.5, 0, 0, 0];
		renderDialog();
		const label = (column: string) => `sidebar.buttons.stat_weights.modal.${column}.label`;
		expect(termLabels()).toEqual([label('dps_ep'), label('tps_ep')]);

		act(() => {
			const input = ratioInput(TPS)!;
			input.value = '0.75';
			fireEvent.change(input);
		});
		expect(player.epRatios).toEqual([1, 0, 0.75, 0, 0, 0]);

		await pickOption('ep-type-select', 1);
		expect(termLabels()).toEqual([label('dps_weight'), label('tps_weight')]);
	});

	it('keeps a term while its ratio is typed through 0, and drops it once 0 is committed', async () => {
		player.epRatios = [1, 1, 0, 0, 0, 0];
		renderDialog();
		const input = ratioInput(HPS)!;
		// The dialog takes focus a tick after it opens, which would blur and commit the field.
		await waitFor(() => expect(popup().contains(document.activeElement)).toBe(true));

		await userEvent.clear(input);
		await userEvent.type(input, '0');
		expect([ratioInput(HPS), player.epRatios[HPS]]).toEqual([input, 1]);
		await userEvent.type(input, '.5');
		await userEvent.tab();
		expect([ratioInput(HPS), player.epRatios[HPS]]).toEqual([input, 0.5]);

		await userEvent.clear(input);
		await userEvent.type(input, '0');
		await userEvent.tab();
		expect([ratioInput(HPS), player.epRatios[HPS]]).toEqual([null, 0]);
	});

	it('adds a metric with ratio 0 as a term with ratio 1 from the metric menu, which offers only the metrics left', async () => {
		host.sim.showThreatMetrics = true;
		player.playerSpec = { isHealingSpec: false };
		renderDialog();
		const addMetric = () => textButton('formula.add_metric');

		await userEvent.click(addMetric()!);
		const offered = () => screen.getAllByRole('menuitem').map(item => item.textContent);
		expect(offered()).toEqual(['tps_ep', 'dtps_ep', 'tmi_ep', 'death_ep'].map(column => `sidebar.buttons.stat_weights.modal.${column}.label`));
		await userEvent.click(screen.getByRole('menuitem', { name: 'sidebar.buttons.stat_weights.modal.tmi_ep.label' }));

		expect(player.epRatios).toEqual([1, 0, 0, 0, 1, 0]);
		expect(ratioInput(TMI)!.value).toBe('1.00');
		expect(header('tmi_ep')).toBeDefined();

		act(() => player.setEpRatios([1, 0, 1, 1, 1, 1]));
		expect(addMetric()).toBeNull();
	});

	it('sanitises the include-toggle id, and locks the reference stat with the metrics that divide by it', async () => {
		renderDialog();
		expect(includeToggle('1% Spell Hit').id).toBe('sw-stat-toggle-1%spellhit');
		expect(rowFor('1% Crit').querySelector('[data-testid="current-ep"] input')!.id).toBe('ep-weight-stat-crit');

		const locked = (reference: string, ...metrics: string[]) =>
			`sidebar.buttons.stat_weights.modal.weigh.locked[${reference} ${new Intl.ListFormat(undefined, { type: 'conjunction' }).format(metrics.map(name => METRIC_NAMES[name]))}]`;
		expect([includeToggle('Strength'), lockTooltip('Strength')]).toEqual([null, locked('Strength', 'DPS', 'HPS')]);
		expect([includeToggle('Agility').disabled, lockTooltip('Agility')]).toEqual([false, undefined]);

		await pickRef('dps_ep', 'Agility');
		expect([lockTooltip('Strength'), lockTooltip('Agility')]).toEqual([locked('Strength', 'HPS'), locked('Agility', 'DPS')]);
	});

	it('names the reference under each EP column, marks it among the group’s choices, and writes a pick the column follows', async () => {
		player.epRatios = [1, 1, 0, 0, 0, 0];
		renderDialog();
		const unitLine = (column: string) => refTrigger(column)?.textContent;
		const per = (stat: string) => `sidebar.buttons.stat_weights.modal.reference_pick.per[${stat}]`;
		expect([unitLine('dps_ep'), unitLine('hps_ep')]).toEqual([per('Strength'), per('Strength')]);
		expect((await refChoices('dps_ep')).choices).toEqual([
			['Strength', true],
			['Agility', false],
			['Crit', false],
		]);

		await pickRef('dps_ep', 'Agility');
		expect(player.getRefStat('dpsRefStat')).toBe(Stat.StatAgility);
		expect([unitLine('dps_ep'), unitLine('hps_ep')]).toEqual([per('Agility'), per('Strength')]);
		expect(tooltip(header('dps_ep').querySelector('span')!)).toContain('Agility');
		expect((await refChoices('dps_ep')).choices).toContainEqual(['Agility', true]);
		expect([refTrigger('dps_weight'), refTrigger('hps_weight')]).toEqual([null, null]);
	});

	it('heads a reference menu with the group’s shown EP columns, folded or not', async () => {
		host.sim.showThreatMetrics = true;
		player.playerSpec = { isHealingSpec: false };
		player.epRatios = [1, 0, 1, 1, 0, 1];
		renderDialog();
		const heading = (...columns: string[]) =>
			`sidebar.buttons.stat_weights.modal.reference_pick.heading[${new Intl.ListFormat(undefined, { type: 'conjunction' }).format(columns.map(column => `sidebar.buttons.stat_weights.modal.${column}.label`))}]`;

		expect((await refChoices('dps_ep')).heading).toBe(heading('dps_ep', 'tps_ep'));
		expect((await refChoices('dtps_ep')).heading).toBe(heading('dtps_ep', 'tmi_ep', 'death_ep'));
		await showColumns();
		expect((await refChoices('tmi_ep')).heading).toBe(heading('dtps_ep', 'tmi_ep', 'death_ep'));
	});

	describe('the tag on a reference row', () => {
		const tagButton = (name: string, key: string) =>
			within(rowFor(name) as HTMLElement).getByRole('button', { name: `sidebar.buttons.stat_weights.modal.${key}` });
		const tagChoices = async (name: string, key: string) => {
			await userEvent.click(tagButton(name, key));
			const choices = screen.getAllByRole('menuitemradio').map(item => [item.textContent, item.getAttribute('aria-checked') === 'true']);
			const heading = screen.getByRole('menu').firstElementChild!.textContent;
			return { heading, choices };
		};

		it('picks the group’s reference, and the EP column is computed again from the measurement', async () => {
			renderDialog();
			await click(calculate());
			const { measurement } = await player.computeStatWeights.mock.results[0].value;

			expect((await tagChoices('Strength', 'dps_tps_reference')).choices).toEqual([
				['Strength', true],
				['Agility', false],
				['Crit', false],
			]);
			await userEvent.click(screen.getByRole('menuitemradio', { name: 'Agility' }));
			expect(player.getRefStat('dpsRefStat')).toBe(Stat.StatAgility);
			expect(host.sim.recomputeStatWeights).toHaveBeenCalledExactlyOnceWith(measurement, [
				EpPlanMetric.create({ metric: DPS, reference: Stat.StatAgility }),
				EpPlanMetric.create({ metric: HPS, reference: Stat.StatStrength }),
			]);
			expect([epValue('Strength').textContent, epValue('Agility').textContent]).toEqual(['2.00', '1.00']);
			expect(tagsOf('Agility')).toEqual(['sidebar.buttons.stat_weights.modal.dps_tps_reference']);
		});

		it('works in the Weights view, where the EP headers are hidden', async () => {
			renderDialog();
			await pickOption('ep-type-select', 1);

			await tagChoices('Strength', 'dps_tps_reference');
			await userEvent.click(screen.getByRole('menuitemradio', { name: 'Crit' }));
			expect(player.getRefStat('dpsRefStat')).toBe(Stat.StatCritRating);
		});

		it('opens from a group whose columns are all folded, headed with the group’s EP columns', async () => {
			host.sim.showThreatMetrics = true;
			player.playerSpec = { isHealingSpec: false };
			player.epRatios = [1, 0, 0, 0, 0, 0];
			renderDialog();
			const columns = ['dtps_ep', 'tmi_ep', 'death_ep'].map(column => `sidebar.buttons.stat_weights.modal.${column}.label`);

			expect(headerKeys()).not.toContain('dtps_ep');
			const { heading, choices } = await tagChoices('Armor', 'mitigation_reference');
			expect(heading).toBe(
				`sidebar.buttons.stat_weights.modal.reference_pick.heading[${new Intl.ListFormat(undefined, { type: 'conjunction' }).format(columns)}]`,
			);
			expect(choices).toContainEqual(['Armor', true]);
			await userEvent.click(screen.getByRole('menuitemradio', { name: 'Crit' }));
			expect(player.getRefStat('tankRefStat')).toBe(Stat.StatCritRating);
		});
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

	it('disables Apply and every copy button before a calculation, each with the reason, and leaves Restore Default EP alone', async () => {
		player.epWeights = new Stats().withStat(Stat.StatAgility, 3);
		renderDialog();

		expect([isDisabled(apply()), applyNote()]).toEqual([true, problem('not_calculated')]);
		await click(apply());
		for (const button of [copyButton('dps_weight'), copyButton('dps_ep')]) {
			expect([isDisabled(button), tooltip(button)]).toEqual([true, problem('not_calculated')]);
			await click(button);
		}
		expect(savedEps(STRENGTH, AGILITY)).toEqual([0, 3]);
		expect(isDisabled(copyButton('current_ep'))).toBe(false);
		expect(notice('dps_ep')).toBeUndefined();
	});

	it('folds the ratios into the current EP weights on Apply, per stats type', async () => {
		renderDialog();
		await click(calculate());
		act(() => player.setEpWeights(new Stats().withStat(Stat.StatStrength, 5)));

		await click(apply());
		expect(savedEps(STRENGTH, AGILITY)).toEqual([1, 0.5]);

		await pickOption('ep-type-select', 1);
		await click(apply());
		expect(savedEps(STRENGTH, AGILITY)).toEqual([2, 1]);
	});

	it('blocks Apply with a reason and empties New EP once no shown metric has a ratio, and leaves Current EP as it is', async () => {
		player.epRatios = [1, 0, 0, 0, 0, 0];
		player.epWeights = new Stats().withStat(Stat.StatStrength, 5);
		renderDialog();
		// The dialog takes focus a tick after it opens, which would blur and commit the field.
		await waitFor(() => expect(popup().contains(document.activeElement)).toBe(true));
		await click(calculate());
		expect([isDisabled(apply()), newEpCell('Strength').textContent]).toEqual([false, '1.00▼ 4.00']);
		const input = ratioInput(DPS)!;
		await userEvent.clear(input);
		await userEvent.type(input, '0');
		await userEvent.tab();

		expect([isDisabled(apply()), applyNote()]).toEqual([true, 'sidebar.buttons.stat_weights.modal.formula.no_terms']);
		expect([newEpCell('Strength').textContent, newEpCell('Agility').textContent]).toEqual(['', '']);
		expect(savedEps(STRENGTH)).toEqual([5]);
	});

	it('names the widest ± Apply writes, as the table shows it', async () => {
		weights.push([CRIT, 0.4]);
		renderDialog();
		await click(calculate());
		const widest = (ci: string, stat: string) => `sidebar.buttons.stat_weights.modal.formula.widest[${ci} ${stat}]`;

		// Crit's EP of 0.2 per point is 2.8 per 1%, and each ± is 5% of its value.
		expect(applyNote()).toBe(widest('0.14', '1% Crit'));

		await clickInclude('1% Crit');
		expect(applyNote()).toBe(widest('0.05', 'Strength'));
	});

	it('keeps the saved EP of a stat the run did not weigh on Apply and copy', async () => {
		player.epWeights = new Stats().withUnitStat(STAMINA, 6);
		renderDialog();
		await click(calculate());

		await click(apply());
		expect(savedEps(STRENGTH, STAMINA)).toEqual([1, 6]);
		await click(copyButton('dps_weight'));
		expect(savedEps(STRENGTH, STAMINA)).toEqual([2, 6]);
	});

	it('keeps the saved EP of a weighed stat without a row on Apply and copy', async () => {
		const armorNoMods = UnitStat.fromStat(Stat.StatArmorNoMods);
		weights.push([armorNoMods, 4]);
		player.computeStatWeights.mockImplementation(async plan => simulate({ ...plan, stats: [...plan.stats, Stat.StatArmorNoMods] }));
		player.epWeights = new Stats().withUnitStat(armorNoMods, 6);
		renderDialog();
		await click(calculate());

		await click(apply());
		expect(savedEps(STRENGTH, armorNoMods)).toEqual([1, 6]);
		await click(copyButton('dps_weight'));
		expect(savedEps(STRENGTH, armorNoMods)).toEqual([2, 6]);
	});

	it('gives a spec with one metric no formula and no New EP column, and applies that metric’s shown column whatever its saved ratio', async () => {
		host.sim.getShowHealingMetrics = () => false;
		player.epRatios = [0, 0, 0, 0, 0, 0];
		renderDialog();
		const applyLabel = (column: string) => `sidebar.buttons.stat_weights.modal.formula.apply_metric[sidebar.buttons.stat_weights.modal.${column}.label]`;

		expect([termLabels(), header('new_ep'), textButton('formula.show_columns')]).toEqual([[], undefined, null]);
		expect([apply().textContent, isDisabled(apply()), applyNote()]).toEqual([applyLabel('dps_ep'), true, problem('not_calculated')]);

		await click(calculate());
		expect(epValue('Strength').closest('td')!.hasAttribute('data-unused')).toBe(false);
		await click(apply());
		expect(savedEps(STRENGTH, AGILITY)).toEqual([1, 0.5]);

		await pickOption('ep-type-select', 1);
		expect(apply().textContent).toBe(applyLabel('dps_weight'));
		await click(apply());
		expect(savedEps(STRENGTH, AGILITY)).toEqual([2, 1]);
		expect(epValue('Strength').closest('td')!.hasAttribute('data-unused')).toBe(false);
	});

	it('hides the columns of metrics with ratio 0, names them, and shows them again on request', async () => {
		host.sim.showThreatMetrics = true;
		player.playerSpec = { isHealingSpec: false };
		player.epRatios = [1, 0, 1, 0, 0, 0];
		renderDialog();
		const shownEpColumns = () => headerKeys().filter(key => key?.endsWith('_ep'));
		const hiddenLine = () => textButton('formula.show_columns')!.parentElement!.textContent;

		expect(shownEpColumns()).toEqual(['dps_ep', 'tps_ep', 'new_ep', 'current_ep']);
		expect(hiddenLine()).toContain(
			`sidebar.buttons.stat_weights.modal.formula.hidden_columns[${['DTPS', 'TMI', 'COD'].map(name => METRIC_NAMES[name]).join(' · ')}]`,
		);
		expect(rowFor('Agility').querySelectorAll('[data-column-type="ep"]')).toHaveLength(2);

		await showColumns();
		expect(shownEpColumns()).toEqual(['dps_ep', 'tps_ep', 'dtps_ep', 'tmi_ep', 'death_ep', 'new_ep', 'current_ep']);
		expect(rowFor('Agility').querySelectorAll('[data-column-type="ep"]')).toHaveLength(5);

		await click(textButton('formula.hide_columns')!);
		expect(shownEpColumns()).toEqual(['dps_ep', 'tps_ep', 'new_ep', 'current_ep']);

		act(() => player.setEpRatios([1, 0, 1, 1, 1, 1]));
		expect([textButton('formula.show_columns'), textButton('formula.hide_columns')]).toEqual([null, null]);
		expect(shownEpColumns()).toEqual(['dps_ep', 'tps_ep', 'dtps_ep', 'tmi_ep', 'death_ep', 'new_ep', 'current_ep']);
	});

	it('shows in New EP what Apply writes and how far it moves Current EP, drops the arrow once applied, and empties the cell when unticked or blocked', async () => {
		weights.push([STRENGTH, 1, HPS], [AGILITY, 2, HPS]);
		player.epRatios = [1, 1, 0, 0, 0, 0];
		player.epWeights = new Stats().withStat(Stat.StatStrength, 5).withStat(Stat.StatAgility, 1);
		renderDialog();
		expect(newEpCell('Strength').textContent).toBe('');

		// DPS EPs of 1 and 0.5, HPS EPs of 1 and 2.
		await click(calculate());
		expect([newEpCell('Strength').textContent, newEpCell('Agility').textContent]).toEqual(['2.00▼ 3.00', '2.50▲ 1.50']);

		await click(apply());
		expect(savedEps(STRENGTH, AGILITY)).toEqual([2, 2.5]);
		expect([newEpCell('Strength').textContent, newEpCell('Agility').textContent]).toEqual(['2.00', '2.50']);

		await clickInclude('Agility');
		expect(newEpCell('Agility').textContent).toBe('');

		droppedMetrics = [DPS];
		await click(calculate());
		expect(newEpCell('Strength').textContent).toBe('');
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

			await showColumns();
			const cells = [...rowFor('Strength').querySelectorAll('[data-testid="stdev-cell"]')];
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

		it('leaves a stat excluded from the calculation out of the run, and says it is not weighed', async () => {
			renderDialog();
			act(() => settings.setStatExcluded(AGILITY, true));

			await click(calculate());
			expect(sentPlan().stats).toEqual([Stat.StatStrength, Stat.StatCritRating]);
			expect(epValue('Agility').textContent).toBe(missingText('not_weighed'));
		});

		it('says a stat unticked after the run is not weighed, marks its Current EP kept and writes it no EP, and shows its value again once ticked', async () => {
			player.epWeights = new Stats().withStat(Stat.StatAgility, 3);
			renderDialog();
			await click(calculate());
			expect(keptTag('Agility')).toBeNull();

			await clickInclude('Agility');
			expect(settings.excludedStats).toEqual([Stat.StatAgility]);
			expect(epValue('Agility').textContent).toBe(missingText('not_weighed'));
			expect(keptTag('Agility')!.textContent).toBe(missingText('kept'));
			await click(apply());
			expect(savedEps(STRENGTH, AGILITY)).toEqual([1, 3]);
			await click(copyButton('dps_weight'));
			expect(savedEps(STRENGTH, AGILITY)).toEqual([2, 3]);

			await clickInclude('Agility');
			expect(epValue('Agility').textContent).toBe('0.50');
			expect(keptTag('Agility')).toBeNull();
		});

		it('says a stat ticked after the run is in the next run, and leaves N/A on a stat no run weighs', async () => {
			settings.excludedStats = [Stat.StatCritRating];
			renderDialog();
			await click(calculate());
			await openStatFilter();
			await click(statFilterBox(STAMINA));

			await clickInclude('1% Crit');
			expect(epValue('1% Crit').textContent).toBe(missingText('next_run'));
			expect(epValue(STAMINA.getFullName(Class.ClassWarrior)).textContent).toBe('sidebar.buttons.stat_weights.modal.not_applicable');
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
			expect(epValue('Strength').getAttribute('data-missing')).toBe('not_applicable');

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

			expect((await refChoices('dps_ep')).choices.map(([, current]) => current)).toEqual([false, true, false]);

			await click(calculate());
			expect(sentPlan().metrics[0]).toMatchObject({ metric: DPS, reference: Stat.StatAgility });
		});

		it('counts a DPS reference stat excluded before as included: it is locked, the run weighs it, its row shows it, and Apply and copy write it', async () => {
			host.individualConfig.dpsRefStat = Stat.StatAgility;
			settings.excludedStats = [Stat.StatAgility, Stat.StatCritRating];
			renderDialog();

			expect(lockTooltip('Agility')).toBeDefined();
			await click(calculate());
			expect(sentPlan().stats).toEqual([Stat.StatStrength, Stat.StatAgility]);
			expect(epValue('Agility').textContent).toBe('1.00');

			await click(apply());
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

			expect(lockTooltip('Agility')).toBeDefined();
			await click(calculate());
			expect(sentPlan().stats).toContain(Stat.StatAgility);
		});

		it('leaves a hidden metric’s saved EP ratio out of Apply and the EP colouring, and keeps it saved', async () => {
			weights.push([STRENGTH, 1, HPS], [AGILITY, 5, HPS]);
			player.epRatios = [1, 1, 0, 0, 0, 0];
			host.sim.showThreatMetrics = true;
			renderDialog();
			await click(calculate());
			await showMetric('Healing', false);

			act(() => player.setEpWeights(new Stats().withStat(Stat.StatAgility, 0.5)));
			expect(epValue('Agility').getAttribute('data-sign')).toBeNull();

			await click(apply());
			expect(savedEps(STRENGTH, AGILITY)).toEqual([1, 0.5]);
			await pickOption('ep-type-select', 1);
			await click(apply());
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

			const dpsChoices = async () => (await refChoices('dps_ep')).choices;
			expect(await dpsChoices()).toContainEqual(['Spell Damage', true]);

			expect(lockTooltip('Spell Damage')).toBeDefined();
			await click(calculate());
			expect(sentPlan().stats).toEqual([Stat.StatStrength, Stat.StatAgility, Stat.StatCritRating, Stat.StatSpellDamage]);
			expect(sentPlan().metrics.map(({ reference }) => reference)).toEqual([Stat.StatSpellDamage, Stat.StatStrength]);
			expect(host.individualConfig.epStats).toEqual([Stat.StatStrength, Stat.StatAgility, Stat.StatCritRating]);

			await pickRef('dps_ep', 'Agility');
			expect(player.getRefStat('dpsRefStat')).toBe(Stat.StatAgility);
			expect(await dpsChoices()).toContainEqual(['Spell Damage', false]);
			expect([includeToggle('Spell Damage').checked, includeToggle('Spell Damage').disabled]).toEqual([true, false]);
			await clickInclude('Spell Damage');
			expect(settings.excludedStats).toEqual([Stat.StatSpellDamage]);
			expect(includeToggle('Spell Damage').checked).toBe(false);
		});

		it('still applies a healer’s healing-only run after damage shows, whose columns wait for the next run and ask for a new calculation', async () => {
			player.epRatios = [0, 1, 0, 0, 0, 0];
			host.sim.getShowDamageMetrics = () => false;
			host.individualConfig.dpsRefStat = Stat.StatSpellDamage;
			renderDialog();
			await click(calculate());
			await showMetric('Damage', true);
			await showColumns();

			const reason = problem('metric_not_weighed', 'DPS');
			expect(epValue('Agility').textContent).toBe(missingText('next_run'));
			expect(epValue('Spell Damage').textContent).toBe(missingText('next_run'));
			expect([notice('dps_ep'), notice('hps_ep')]).toEqual([reason, undefined]);
			expect([isDisabled(copyButton('dps_ep')), tooltip(copyButton('dps_ep'))]).toEqual([true, reason]);

			act(() => player.setEpWeights(new Stats().withStat(Stat.StatStrength, 5)));
			await click(apply());
			expect(savedEps(STRENGTH, AGILITY)).toEqual([1, 0.5]);

			act(() => player.setEpRatios([1, 1, 0, 0, 0, 0]));
			expect([isDisabled(apply()), applyNote()]).toEqual([true, reason]);
			expect([isBlockedTerm(DPS), isBlockedTerm(HPS)]).toEqual([true, false]);
		});

		it('disables Calculate with no metric shown', () => {
			host.sim.getShowDamageMetrics = () => false;
			host.sim.getShowHealingMetrics = () => false;
			renderDialog();

			expect(calculate().disabled).toBe(true);
		});

		it('gives TPS the DPS/TPS reference picker while threat shows without damage, and offers each group the spec stats and the spec’s own reference', async () => {
			host.sim.getShowDamageMetrics = () => false;
			host.sim.showThreatMetrics = true;
			host.individualConfig.dpsRefStat = Stat.StatSpellDamage;
			renderDialog();
			await showColumns();

			const choices = async (column: string) => (await refChoices(column)).choices.map(([name]) => name);
			expect(await choices('tps_ep')).toEqual(['Strength', 'Agility', 'Crit', 'Spell Damage']);
			expect(await choices('hps_ep')).toEqual(['Strength', 'Agility', 'Crit']);
			expect(await choices('dtps_ep')).toEqual(['Strength', 'Agility', 'Crit', 'Armor']);
		});

		it('leaves healing out of the run, the columns and the reference stats for a spec that does not heal', async () => {
			player.playerSpec = { isHealingSpec: false };
			host.sim.showThreatMetrics = true;
			renderDialog();

			await click(calculate());
			expect(sentPlan().metrics.map(({ metric }) => metric)).toEqual([DPS, TPS, DTPS, TMI, DEATH]);
			expect(header('dps_ep')).toBeDefined();
			expect(header('hps_ep')).toBeUndefined();
			expect(tagsOf('Strength')).toEqual(['sidebar.buttons.stat_weights.modal.dps_tps_reference']);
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
		it('says in its header, its copy button, its term and Apply that its metric was dropped, reads 0, and still copies its weights', async () => {
			droppedMetrics = [DPS];
			player.epWeights = new Stats().withStat(Stat.StatStrength, 5);
			renderDialog();
			await click(calculate());
			await showColumns();

			const reason = problem('dropped', 'Strength', 'DPS');
			expect(epValue('Agility').textContent).toBe('0.00');
			expect(epValue('Strength').getAttribute('data-sign')).toBeNull();
			expect([notice('dps_ep'), notice('hps_ep'), notice('dps_weight')]).toEqual([reason, undefined, undefined]);
			expect(noticeChip('dps_ep')!.textContent).toBe('sidebar.buttons.stat_weights.modal.column_notice.no_eps');
			expect([isDisabled(copyButton('dps_ep')), tooltip(copyButton('dps_ep'))]).toEqual([true, reason]);
			expect([isDisabled(apply()), applyNote(), isBlockedTerm(DPS)]).toEqual([true, reason, true]);
			await click(copyButton('dps_ep'));
			await click(apply());
			expect(savedEps(STRENGTH, AGILITY)).toEqual([5, 0]);

			await click(copyButton('dps_weight'));
			expect(savedEps(STRENGTH, AGILITY)).toEqual([2, 1]);
		});

		it('does not block Apply while its ratio is 0', async () => {
			droppedMetrics = [HPS];
			renderDialog();
			await click(calculate());
			expect(isDisabled(apply())).toBe(false);

			act(() => player.setEpRatios([1, 0.5, 0, 0, 0, 0]));
			expect([isDisabled(apply()), applyNote()]).toEqual([true, problem('dropped', 'Strength', 'HPS')]);
			expect([isBlockedTerm(DPS), isBlockedTerm(HPS)]).toEqual([false, true]);
		});

		it('names the reference that weighs nothing in the metric', async () => {
			weights.push([ARMOR, 3, DTPS]);
			host.sim.showThreatMetrics = true;
			renderDialog();
			await click(calculate());
			await showColumns();

			expect(notice('dtps_ep')).toBeUndefined();
			expect(notice('tmi_ep')).toBe(problem('reference_weighs_nothing', 'Armor', 'TMI'));
		});
	});

	it('chips each EP column of a Target ± run with the target or that its ± is not held, and nothing after a run without one', async () => {
		weights.push([ARMOR, 3]);
		host.sim.showThreatMetrics = true;
		renderDialog();
		const chips = () =>
			['dps_ep', 'hps_ep', 'tps_ep', 'dtps_ep', 'tmi_ep', 'death_ep', 'dtps_weight'].map(column => {
				const chip = noticeChip(column);
				return chip && [chip.textContent, notice(column)];
			});
		await showColumns();

		await click(calculate());
		expect(chips()).toEqual(Array(7).fill(null));

		act(() => settings.setPrecision({ precisionMode: 'target' }));
		await click(calculate());
		const target = ['sidebar.buttons.stat_weights.modal.column_notice.target[0.01]', undefined];
		const notHeld = ['sidebar.buttons.stat_weights.modal.column_notice.not_held', 'sidebar.buttons.stat_weights.modal.not_held_to_target'];
		expect(chips()).toEqual([target, target, target, notHeld, notHeld, notHeld, null]);
		expect(isDisabled(copyButton('dtps_ep'))).toBe(false);

		await pickRef('tps_ep', 'Agility');
		expect(chips().slice(0, 3)).toEqual([notHeld, target, notHeld]);
	});

	describe('a reference picked after a run', () => {
		it('has the result computed again from the measurement, with no new run', async () => {
			renderDialog();
			await click(calculate());
			const { measurement } = await player.computeStatWeights.mock.results[0].value;

			await pickRef('dps_ep', 'Agility');
			expect(host.sim.recomputeStatWeights).toHaveBeenCalledExactlyOnceWith(measurement, [
				EpPlanMetric.create({ metric: DPS, reference: Stat.StatAgility }),
				EpPlanMetric.create({ metric: HPS, reference: Stat.StatStrength }),
			]);
			expect([epValue('Strength').textContent, epValue('Agility').textContent]).toEqual(['2.00', '1.00']);
			expect(player.computeStatWeights).toHaveBeenCalledTimes(1);

			await click(apply());
			expect(savedEps(STRENGTH, AGILITY)).toEqual([2, 1]);
		});

		it('asks for a new calculation when the run did not weigh it, and keeps its saved EP', async () => {
			settings.excludedStats = [Stat.StatCritRating];
			player.epWeights = new Stats().withStat(Stat.StatCritRating, 4).withStat(Stat.StatStrength, 1).withStat(Stat.StatAgility, 0.8);
			renderDialog();
			await click(calculate());

			await act(async () => player.setRefStat('dpsRefStat', Stat.StatCritRating));
			const reason = problem('reference_not_weighed', 'Crit', 'DPS');
			expect(epValue('1% Crit').textContent).toBe(missingText('next_run'));
			expect(notice('dps_ep')).toBe(reason);
			expect([isDisabled(apply()), applyNote()]).toEqual([true, reason]);
			expect([isDisabled(copyButton('dps_ep')), tooltip(copyButton('dps_ep'))]).toEqual([true, reason]);
			await click(apply());
			await click(copyButton('dps_ep'));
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
			expect(refTrigger('dps_ep')!.textContent).toContain('Strength');
			expect((await refChoices('dps_ep')).choices).toContainEqual(['Agility', true]);
		});
	});

	describe('the run summary', () => {
		const listOf = (...names: string[]) => new Intl.ListFormat(undefined, { type: 'conjunction' }).format(names.map(name => METRIC_NAMES[name]));
		const metricList = (...names: string[]) => names.map(name => METRIC_NAMES[name]).join(', ');
		// A run that reports its iterations and takes 44 s.
		const timedRun = async (completedIterations: number) => {
			const finish = vi.fn();
			player.computeStatWeights.mockImplementationOnce(
				(plan, onProgress) =>
					new Promise(resolve => {
						onProgress(ProgressMetrics.create({ completedIterations, totalIterations: completedIterations }));
						finish.mockImplementation(() => resolve(simulate(plan)));
					}),
			);
			vi.useFakeTimers();
			try {
				await click(calculate());
				act(() => vi.advanceTimersByTime(44_000));
				await act(async () => finish());
			} finally {
				vi.useRealTimers();
			}
		};

		it('labels Calculate with the targeted metrics and the target in Target ± mode, and the iteration count in iterations mode', () => {
			host.sim.showThreatMetrics = true;
			player.playerSpec = { isHealingSpec: false };
			settings.precision = { precisionMode: 'target', iterations: 4000, target: 0.0025, maxIterationMultiplier: 0 };
			renderDialog();
			expect(calculate().textContent).toBe(`${runText('calculate_target')}[0.0025 ${listOf('DPS', 'TPS')}]`);

			act(() => settings.setPrecision({ precisionMode: 'iterations' }));
			expect(calculate().textContent).toBe(`${runText('calculate_iterations')}[4,000]`);

			act(() => settings.setPrecision({ iterations: 0 }));
			act(() => patchSlice(host.sim.store, 'sim', { iterations: 25000 }));
			expect(calculate().textContent).toBe(`${runText('calculate_iterations')}[25,000]`);
		});

		it('says there is no run before one, then names the iterations and time of the run with Calculate again, and no chip for a run without a target', async () => {
			renderDialog();
			expect(summary()).toBe(`${runText('none')}${runText('calculate_iterations')}[${host.sim.store.getState().sim.iterations.toLocaleString('en-US')}]`);

			await timedRun(5000);
			expect(summary()).toBe(`${runText('last_run')} · ${runText('iterations')}[5,000] · 44s${runText('calculate_again')}`);
		});

		it('chips the shown metrics a Target ± run aimed at the target and the others, and moves a metric to the others once a pick computes it again', async () => {
			host.sim.showThreatMetrics = true;
			player.playerSpec = { isHealingSpec: false };
			settings.precision = { precisionMode: 'target', iterations: 0, target: 0.1, maxIterationMultiplier: 0 };
			renderDialog();
			await timedRun(573900);
			const chips = () => [...calculate().parentElement!.querySelectorAll('[data-testid="pill"]')].map(chip => chip.textContent);

			expect(summary()).toContain(`${runText('iterations')}[573,900] · 44s`);
			expect(chips()).toEqual([
				`${runText('targeted')}[0.10 ${metricList('DPS', 'TPS')}]`,
				`${runText('not_targeted')}[${metricList('DTPS', 'TMI', 'COD')}]`,
			]);

			await pickRef('dps_ep', 'Agility');
			expect(chips()).toEqual([`${runText('not_targeted')}[${metricList('DPS', 'TPS', 'DTPS', 'TMI', 'COD')}]`]);
		});

		it('lists a targeted metric the run dropped with the metrics whose ± is not held', async () => {
			host.sim.showThreatMetrics = true;
			player.playerSpec = { isHealingSpec: false };
			settings.precision = { precisionMode: 'target', iterations: 0, target: 0.1, maxIterationMultiplier: 0 };
			droppedMetrics = [DPS];
			renderDialog();
			await timedRun(1000);
			const chips = [...calculate().parentElement!.querySelectorAll('[data-testid="pill"]')].map(chip => chip.textContent);

			expect(chips).toEqual([
				`${runText('targeted')}[0.10 ${metricList('TPS')}]`,
				`${runText('not_targeted')}[${metricList('DPS', 'DTPS', 'TMI', 'COD')}]`,
			]);
		});

		it('marks the run’s setup changed after a gear or talent change and not after an EP weight, ratio or reference change, and reads fresh once the gear is back', async () => {
			renderDialog();
			await click(calculate());
			const stale = `${runText('setup_changed')}${runText('earlier_setup')}${runText('calculate_iterations')}`;
			const isStale = () => summary()!.startsWith(stale);

			act(() => {
				player.setEpWeights(new Stats().withStat(Stat.StatStrength, 3));
				player.setEpRatios([1, 0.5, 0, 0, 0, 0]);
			});
			await act(async () => player.setRefStat('dpsRefStat', Stat.StatAgility));
			expect([isStale(), calculate().textContent]).toEqual([false, runText('calculate_again')]);

			act(() => patchKeyed(host.sim.store, 'players', 0, { gear: gearWith(2) }, ['gear']));
			expect(isStale()).toBe(true);
			act(() => patchKeyed(host.sim.store, 'players', 0, { gear: gearWith(1) }, ['gear']));
			expect(isStale()).toBe(false);

			act(() => patchKeyed(host.sim.store, 'players', 0, {}, ['talentsString']));
			expect(isStale()).toBe(true);
			await click(calculate());
			expect(isStale()).toBe(false);
		});

		it('keeps the earlier run’s summary and EPs after a cancelled run', async () => {
			renderDialog();
			await timedRun(5000);
			const before = summary();

			player.computeStatWeights.mockResolvedValueOnce(StatWeightsResult.create({ error: { type: ErrorOutcomeType.ErrorOutcomeAborted } }));
			await click(calculate());
			expect(toasts).toEqual([{ variant: 'info', body: 'sidebar.buttons.stat_weights.modal.notifications.cancelled' }]);
			expect([summary(), epValue('Agility').textContent]).toEqual([before, '0.50']);
		});

		it('keeps the earlier run’s summary and EPs after a run that throws', async () => {
			renderDialog();
			await timedRun(5000);
			const before = summary();

			player.computeStatWeights.mockRejectedValueOnce(new Error('sim exploded'));
			await click(calculate());
			expect(toasts).toEqual([{ variant: 'error', body: 'sim exploded' }]);
			expect([summary(), epValue('Agility').textContent]).toEqual([before, '0.50']);
		});
	});

	it('pins the reference rows of the shown metrics to the top in damage, healing, mitigation order, each tagged with every group it serves', async () => {
		host.sim.showThreatMetrics = true;
		const tag = (key: string) => `sidebar.buttons.stat_weights.modal.${key}`;
		renderDialog();

		expect(rowNames()).toEqual(['Strength', 'Armor', 'Agility', '1% Crit', '1% Spell Hit']);
		expect([tagsOf('Strength'), tagsOf('Armor'), tagsOf('Agility')]).toEqual([
			[tag('dps_tps_reference'), tag('healing_reference')],
			[tag('mitigation_reference')],
			[],
		]);

		await pickRef('dps_ep', 'Crit');
		expect(rowNames()).toEqual(['1% Crit', 'Strength', 'Armor', 'Agility', '1% Spell Hit']);
		expect([tagsOf('1% Crit'), tagsOf('Strength')]).toEqual([[tag('dps_tps_reference')], [tag('healing_reference')]]);

		await openStatFilter();
		await click(statFilterBox(ARMOR));
		expect(rowNames()).toEqual(['1% Crit', 'Strength', 'Agility', '1% Spell Hit']);
	});

	it.each(['iterations', 'target'] as const)('divides HPS by the spec’s reference in %s mode when only the DPS reference is picked', async precisionMode => {
		player.refStats.dpsRefStat = Stat.StatAgility;
		settings.precision = { precisionMode, iterations: 4000, target: 0.02, maxIterationMultiplier: 4 };
		renderDialog();

		await click(calculate());
		await showColumns();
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
