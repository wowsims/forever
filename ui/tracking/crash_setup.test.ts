import { Player } from '@generated/proto/api';
import { APLListItem, APLRotation } from '@generated/proto/apl';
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
