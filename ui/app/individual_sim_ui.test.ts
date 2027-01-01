// What the host's `fromProto` hands the settings loader: a gear planner never loads the encounter, and an import
// that held nothing else loads nothing, where the empty list it would leave reads as every category.
import { ResultsPanelStage, ResultsPanelStore } from '@features/results/components/SimResultsPanel/results_panel_store';
import { ErrorOutcome, ErrorOutcomeType } from '@generated/proto/api';
import { IndividualSimSettings } from '@generated/proto/ui';
import { SimSettingCategories } from '@sim/constants/sim_settings';
import { getEnumValues } from '@sim/utils/collections';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { SimHostObject } from './individual_sim_ui';

const apply = vi.hoisted(() => vi.fn());
vi.mock('@sim/state/serialization', async importOriginal => ({
	...(await importOriginal<typeof import('@sim/state/serialization')>()),
	applyIndividualSimSettings: apply,
}));
const repair = vi.hoisted(() => vi.fn());
vi.mock('@features/encounter/model/target_inputs', async importOriginal => ({
	...(await importOriginal<typeof import('@features/encounter/model/target_inputs')>()),
	repairTargetInputs: repair,
}));

const dummies = vi.hoisted(() => vi.fn());
vi.mock('@features/encounter/model/target_dummies', async importOriginal => ({
	...(await importOriginal<typeof import('@features/encounter/model/target_dummies')>()),
	applyTargetDummies: dummies,
}));

const context = { player: {}, sim: {} };
const encounter = {};
const player = {};
// The host as its constructor leaves it, for the fields `fromProto` reads.
const hostFor = (simDisabled: boolean) =>
	Object.assign(Object.create(SimHostObject.prototype), {
		simDisabled,
		serializationContext: () => context,
		player,
		sim: { encounter },
	}) as SimHostObject<any>;
const settings = IndividualSimSettings.create();
const ALL = getEnumValues<SimSettingCategories>(SimSettingCategories);
const ALL_BUT_ENCOUNTER = ALL.filter(category => category !== SimSettingCategories.Encounter);

beforeEach(() => {
	apply.mockClear();
	repair.mockClear();
	dummies.mockClear();
});

describe('the target dummy rule', () => {
	it.each([
		['a page that sims', false],
		['a gear planner', true],
	])('runs on %s after a load that holds the External settings, and only then', (_name, simDisabled) => {
		const host = hostFor(simDisabled);

		host.fromProto(settings, [SimSettingCategories.Gear]);
		expect(dummies).not.toHaveBeenCalled();

		host.fromProto(settings, [SimSettingCategories.External]);
		expect(dummies).toHaveBeenCalledExactlyOnceWith(player, host.sim);
	});
});

describe('a gear planner', () => {
	const planner = hostFor(true);

	it('loads nothing from an import of the encounter alone', () => {
		planner.fromProto(settings, [SimSettingCategories.Encounter]);
		expect(apply).not.toHaveBeenCalled();
	});

	it('loads the rest of an import that also holds the encounter', () => {
		planner.fromProto(settings, [SimSettingCategories.Encounter, SimSettingCategories.Gear]);
		expect(apply).toHaveBeenCalledWith(context, settings, [SimSettingCategories.Gear]);
		expect(repair).not.toHaveBeenCalled();
	});

	it.each([undefined, []])('loads every category but the encounter when given %j', categories => {
		planner.fromProto(settings, categories);
		expect(apply).toHaveBeenCalledWith(context, settings, ALL_BUT_ENCOUNTER);
	});
});

describe('a page that sims', () => {
	const page = hostFor(false);

	it.each([
		[undefined, ALL],
		[[], ALL],
		[[SimSettingCategories.Encounter], [SimSettingCategories.Encounter]],
	])('loads, from the categories %j, %j', (categories, loaded) => {
		page.fromProto(settings, categories);
		expect(apply).toHaveBeenCalledWith(context, settings, loaded);
		expect(repair).toHaveBeenCalledExactlyOnceWith(encounter);
	});

	it('repairs the target inputs only after a load that holds the encounter', () => {
		page.fromProto(settings, [SimSettingCategories.Gear]);
		expect(repair).not.toHaveBeenCalled();
	});
});

it('names the player of any load Player, as an error of the sim prints the name', () => {
	hostFor(false).fromProto(IndividualSimSettings.create({ player: { name: 'Thrall' } }));
	expect(apply.mock.calls[0][1].player.name).toBe('Player');
});

describe('the runs', () => {
	it('runs the individual sim at the precision setting, and a single iteration at a fixed count', async () => {
		const runSim = vi.fn((_options: object) => Promise.resolve(ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeError })));
		const host = Object.assign(Object.create(SimHostObject.prototype), {
			sim: { runs: { start: (_kind: unknown, run: () => unknown) => run() }, runSim },
			resultsPanel: { setPending: () => {}, hideAll: () => {} },
			player: { getPlayerSpec: () => ({ isTankSpec: false }) },
		}) as SimHostObject<any>;

		await host.runIndividualSim(() => {});
		await host.runSingleIteration();

		expect(runSim.mock.calls.map(([options]) => (options as { precision?: boolean }).precision)).toEqual([true, undefined]);
	});

	it('follows the Score while it is on, for a tank with threat metrics and power tools shown alone', async () => {
		const runSim = vi.fn((_options: object) => Promise.resolve(ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeError })));
		const scoreWeights = { dps: 0, tps: 1, dtps: 1, tmi: 0, chanceOfDeath: 0 };
		const on = { singleScore: true, isTankSpec: true, threat: true, powerTools: true };
		const state = { ...on };
		const host = Object.assign(Object.create(SimHostObject.prototype), {
			sim: {
				runs: { start: (_kind: unknown, run: () => unknown) => run() },
				runSim,
				getShowThreatMetrics: () => state.threat,
				getShowPowerTools: () => state.powerTools,
			},
			player: {
				storeKey: 1,
				getPlayerSpec: () => ({ isTankSpec: state.isTankSpec }),
				sim: { store: { getState: () => ({ bulk: { 1: { scoreWeights, scoreCustom: true, singleScore: state.singleScore } } }) } },
			},
			resultsPanel: { setPending: () => {}, hideAll: () => {} },
		}) as SimHostObject<any>;

		for (const change of [{}, { singleScore: false }, { isTankSpec: false }, { threat: false }, { powerTools: false }]) {
			Object.assign(state, on, change);
			await host.runIndividualSim(() => {});
		}

		expect(runSim.mock.calls.map(([options]) => (options as { scoreWeights?: object }).scoreWeights)).toEqual([
			scoreWeights,
			undefined,
			undefined,
			undefined,
			undefined,
		]);
	});

	it.each([
		['shows the last result again', {}, ResultsPanelStage.Result],
		['hides the panel with no result before it', null, ResultsPanelStage.Idle],
	])('on a stopped run %s', async (_name, current, stage) => {
		const panel = new ResultsPanelStore();
		const host = Object.assign(Object.create(SimHostObject.prototype), {
			sim: { runs: { start: () => Promise.resolve(ErrorOutcome.create({ type: ErrorOutcomeType.ErrorOutcomeAborted })) } },
			resultsPanel: panel,
			raidSimResultsManager: { getData: () => ({ current }) },
			player: { getPlayerSpec: () => ({ isTankSpec: false }) },
		}) as SimHostObject<any>;

		await host.runIndividualSim(() => {});

		expect(panel.getStage()).toBe(stage);
	});
});
