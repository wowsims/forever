import { Player } from '@generated/proto/api';
import { APLAction, APLListItem, APLRotation, APLValue } from '@generated/proto/apl';
import { AddWave, Encounter, EncounterPlan, PlanBossAbility, Target } from '@generated/proto/common';
import { IndividualSimSettings } from '@generated/proto/ui';
import { captureEvent, captureException, type Event, type EventHint, flush, init } from '@sentry/react';
import { beforeAll, beforeEach, describe, expect, it } from 'vitest';

import { attachSetupToCrashes } from './crash_setup';
import { reportSimError } from './sentry';

let readSetup: () => IndividualSimSettings;
let reports: { event: Event; attachments: EventHint['attachments'] }[] = [];

beforeAll(() => {
	init({
		dsn: 'https://key@example.com/1',
		transport: () => ({ send: async () => ({}), flush: async () => true }),
		beforeSend: (event, { attachments }) => {
			reports.push({ event, attachments });
			return event;
		},
	});
	attachSetupToCrashes(() => readSetup());
});

beforeEach(() => {
	reports = [];
	readSetup = () =>
		IndividualSimSettings.create({
			player: Player.create({
				talentsString: '30303213002',
				rotation: APLRotation.create({ priorityList: [APLListItem.create({ notes: 'My own words', hide: true })] }),
			}),
		});
});

const trapIn = (filename: string) =>
	captureEvent({ exception: { values: [{ type: 'Error', value: 'null function', stacktrace: { frames: [{ filename }] } }] } });

describe('the setup of a crashed sim', () => {
	it.each([
		['an error the sim answered with', () => reportSimError(new Error('boom'), 1)],
		['a trap in the wasm', () => trapIn('wasm://wasm/081be5ca')],
		['a request to a runtime that exited', () => captureException(new Error('Go program has already exited'))],
		['a crash in the script of the worker', () => trapIn('https://www.wowsims.com/forever/sim_worker.js')],
	])('goes with %s, without the notes', async (_name, crash) => {
		crash();
		await flush();
		const [setup] = reports[0].attachments!;
		expect(setup.filename).toBe('setup.json');
		expect(setup.data).not.toContain('My own words');
		const { player } = IndividualSimSettings.fromJsonString(setup.data as string);
		expect(player?.talentsString).toBe('30303213002');
		expect(player?.rotation?.priorityList).toEqual([APLListItem.create({ hide: true })]);
	});

	it('hides the names in the encounter and keeps a condition on its boss ability', async () => {
		const abilityIsActive = (abilityName: string) =>
			APLListItem.create({
				action: APLAction.create({
					condition: APLValue.create({ value: { oneofKind: 'bossAbilityIsActive', bossAbilityIsActive: { abilityName } } }),
				}),
			});
		readSetup = () =>
			IndividualSimSettings.create({
				player: Player.create({ rotation: APLRotation.create({ priorityList: [abilityIsActive('Secret breath')] }) }),
				encounter: Encounter.create({
					name: 'Secret fight',
					targets: [Target.create({ id: 31147, name: 'Secret boss' })],
					plan: EncounterPlan.create({
						addWaves: [AddWave.create({ name: 'Secret wave', adds: [Target.create({ name: 'Secret add' })] })],
						bossAbilities: [PlanBossAbility.create({ name: 'Secret stomp' }), PlanBossAbility.create({ name: 'Secret breath' })],
					}),
				}),
			});
		reportSimError(new Error('boom in the plan'), 1);
		await flush();
		const data = reports[0].attachments![0].data as string;
		expect(data).not.toContain('Secret');
		const { player, encounter } = IndividualSimSettings.fromJsonString(data);
		expect(encounter?.targets[0].id).toBe(31147);
		const [stomp, breath] = encounter!.plan!.bossAbilities;
		expect(stomp.name).not.toBe(breath.name);
		expect(player?.rotation?.priorityList).toEqual([abilityIsActive(breath.name)]);
	});

	it('stays off any other error', async () => {
		captureException(new Error('a dialog broke'));
		await flush();
		expect(reports).toHaveLength(1);
		expect(reports[0].attachments ?? []).toEqual([]);
	});

	it('never costs the report itself', async () => {
		readSetup = () => {
			throw new Error('no setup yet');
		};
		reportSimError(new Error('boom before the setup'), 1);
		await flush();
		expect(reports).toHaveLength(1);
	});
});
