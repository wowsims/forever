import { AbortRequest, RaidSimRequest, SimOptions } from '@generated/proto/api';
import { memoryEnv } from '@testing/sim/memory_env';
import type { WorkerReceiveMessage } from '@worker/types';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { Sim } from './sim';
import { noop } from './utils/misc';

vi.mock('./proto/database', () => ({
	Database: { get: () => Promise.resolve({}) },
}));

afterEach(() => {
	vi.unstubAllGlobals();
});

describe('Sim on page hide', () => {
	it.each([
		{ mode: 'native', wasm: false, sends: 'asks the server to abort its run', aborted: ['running'] },
		{ mode: 'wasm', wasm: true, sends: 'sends nothing, as its run stops with its worker', aborted: [] },
	])('a $mode sim $sends', async ({ wasm, aborted }) => {
		// A sim worker that is ready at once and answers nothing, so a run it is handed keeps running.
		const posted: WorkerReceiveMessage[] = [];
		vi.stubGlobal(
			'Worker',
			class {
				addEventListener(_type: 'message', listener: (event: { data: unknown }) => void) {
					queueMicrotask(() => listener({ data: { msg: 'ready', outputData: new Uint8Array([+wasm]) } }));
				}
				postMessage(message: WorkerReceiveMessage) {
					posted.push(message);
				}
				terminate() {}
			},
		);
		const fetch = vi.fn((_url: string, _init: RequestInit) => Promise.resolve(new Response()));
		vi.stubGlobal('fetch', fetch);
		let hidePage = noop;
		const sim = new Sim({ env: { ...memoryEnv(), onPageHide: fn => ((hidePage = fn), noop) } });
		vi.spyOn(sim.raid, 'isEmpty').mockReturnValue(false);
		vi.spyOn(sim.encounter, 'getTargets').mockReturnValue([{}] as any);
		vi.spyOn(sim, 'makeRaidSimRequest').mockReturnValue(
			RaidSimRequest.create({ requestId: 'running', raid: { parties: [{ players: [{}] }] }, simOptions: SimOptions.create({ iterations: 1 }) }),
		);
		void sim.runSim();
		await vi.waitFor(() => expect(posted.some(message => message.msg === 'raidSimAsync')).toBe(true));

		hidePage();

		expect(fetch.mock.calls.map(([, init]) => AbortRequest.fromBinary(init.body as Uint8Array).requestId)).toEqual(aborted);
	});
});
