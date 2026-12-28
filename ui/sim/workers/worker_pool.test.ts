import {
	AbortRequest,
	ComputeStatsRequest,
	ComputeStatsResult,
	ProgressMetrics,
	RaidSimRequest,
	RaidSimResult,
	RaidSimResultCombinationCloseRequest,
	SimOptions,
} from '@generated/proto/api';
import { metrics } from '@sentry/react';
import type { WorkerReceiveMessage, WorkerSendMessage } from '@worker/types';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { newSignals } from '../sim_signal_manager';
import { noop } from '../utils/misc';
import { WorkerPool } from './worker_pool';

// A sim worker that is ready at once, unless `readyAtOnce` is off, and answers every raid sim with its final result,
// or every request the way `answer` says.
class FakeWorker {
	static instances: FakeWorker[] = [];
	static answerRaidSims = true;
	static readyAtOnce = true;
	static wasm = true;
	static answer: (message: WorkerReceiveMessage) => WorkerSendMessage | undefined = () => undefined;
	readonly posted: WorkerReceiveMessage[] = [];
	terminated = false;
	private listener: (event: { data: WorkerSendMessage }) => void = noop;
	private errorListener: (event: { message: string }) => void = noop;

	constructor() {
		FakeWorker.instances.push(this);
	}

	addEventListener(type: 'message' | 'error', listener: (event: any) => void) {
		if (type === 'error') {
			this.errorListener = listener;
			return;
		}
		this.listener = listener;
		if (FakeWorker.readyAtOnce) queueMicrotask(() => this.becomeReady());
	}

	becomeReady() {
		this.listener({ data: { msg: 'ready', outputData: new Uint8Array([+FakeWorker.wasm]) } as WorkerSendMessage });
	}

	postMessage(message: WorkerReceiveMessage) {
		this.posted.push(message);
		const answer = FakeWorker.answer(message);
		if (answer) {
			queueMicrotask(() => this.listener({ data: answer }));
			return;
		}
		if (message.msg !== 'raidSimAsync' || !FakeWorker.answerRaidSims) return;
		const outputData = ProgressMetrics.toBinary(ProgressMetrics.create({ finalRaidResult: RaidSimResult.create({ iterationsDone: 1 }) }));
		queueMicrotask(() => this.listener({ data: { msg: 'raidSimAsync', id: message.id, outputData } as WorkerSendMessage }));
	}

	crash() {
		this.errorListener({ message: 'Uncaught RuntimeError: null function' });
	}

	terminate() {
		this.terminated = true;
	}
}

const signals = newSignals();

const raidSimsPosted = () => FakeWorker.instances.map(worker => worker.posted.filter(message => message.msg === 'raidSimAsync').length);

const request = (requestId: string) => RaidSimRequest.create({ requestId, simOptions: SimOptions.create({ iterations: 1 }) });

beforeEach(() => {
	FakeWorker.instances = [];
	FakeWorker.answerRaidSims = true;
	FakeWorker.readyAtOnce = true;
	FakeWorker.wasm = true;
	FakeWorker.answer = () => undefined;
	vi.stubGlobal('Worker', FakeWorker);
});

afterEach(() => {
	vi.unstubAllGlobals();
});

describe('WorkerPool.raidSimAsync', () => {
	it('runs on the worker at the index it is given, whichever worker is least busy', async () => {
		const pool = new WorkerPool(3);

		const result = await pool.raidSimAsync(request('pinned'), noop, signals, 2);

		expect(result.iterationsDone).toBe(1);
		expect(raidSimsPosted()).toEqual([0, 0, 1]);
	});

	it('runs on the least busy worker when the pool no longer has the index', async () => {
		const pool = new WorkerPool(3);
		pool.setNumWorkers(2);

		await pool.raidSimAsync(request('dropped'), noop, signals, 2);

		expect(raidSimsPosted()).toEqual([1, 0, 0]);
	});
});

describe('WorkerPool on a worker whose sim runtime has stopped', () => {
	// The worker answers one computeStats the way WorkerInterface reports a stopped runtime, and the
	// raid sim it was handed before that stays unanswered.
	const stoppedAnswer = (message: WorkerReceiveMessage): WorkerSendMessage | undefined =>
		message.msg === 'computeStats'
			? ({ msg: 'computeStats', id: message.id, outputData: new Uint8Array(), error: 'stopped', stopped: true } as WorkerSendMessage)
			: undefined;

	it('fails the request and every request waiting on the worker, then runs the next one on a fresh worker', async () => {
		FakeWorker.answer = stoppedAnswer;
		const pool = new WorkerPool(1);
		const [first] = FakeWorker.instances;
		const raidSim = pool.raidSimAsync(request('waiting'), noop, signals);
		FakeWorker.answerRaidSims = false;

		await expect(pool.computeStats(ComputeStatsRequest.create())).rejects.toThrow('stopped');
		await expect(raidSim).rejects.toThrow('stopped before answering');
		expect(first.terminated).toBe(true);
		expect(FakeWorker.instances).toHaveLength(2);

		FakeWorker.answer = message =>
			message.msg === 'computeStats'
				? ({ msg: 'computeStats', id: message.id, outputData: ComputeStatsResult.toBinary(ComputeStatsResult.create()) } as WorkerSendMessage)
				: undefined;
		await expect(pool.computeStats(ComputeStatsRequest.create())).resolves.toBeDefined();
		expect(FakeWorker.instances[1].posted.filter(message => message.msg === 'computeStats')).toHaveLength(1);
	});

	it('fails a raid sim waiting on its final progress, as the wasm worker sends it, when its worker restarts', async () => {
		FakeWorker.answer = message =>
			message.msg === 'raidSimAsync'
				? ({ msg: 'raidSimAsync', id: message.id, outputData: new Uint8Array() } as WorkerSendMessage)
				: stoppedAnswer(message);
		const pool = new WorkerPool(1);
		const raidSim = pool.raidSimAsync(request('running'), noop, signals);
		await vi.waitFor(() => expect(FakeWorker.instances[0].posted.some(message => message.msg === 'raidSimAsync')).toBe(true));

		await expect(pool.computeStats(ComputeStatsRequest.create())).rejects.toThrow('stopped');
		await expect(raidSim).rejects.toThrow('stopped before answering');
	});
});

describe('WorkerPool on a worker that crashes', () => {
	const posted = async (worker: number, msg: string) =>
		vi.waitFor(() => expect(FakeWorker.instances[worker]?.posted.some(message => message.msg === msg)).toBe(true));

	beforeEach(() => {
		vi.spyOn(console, 'warn').mockImplementation(noop);
		FakeWorker.answerRaidSims = false;
	});

	it('runs the sim again on a fresh worker', async () => {
		// The wasm worker answers the request itself with no payload, and its progress carries the result.
		FakeWorker.answer = message =>
			message.msg === 'raidSimAsync' && !FakeWorker.answerRaidSims
				? ({ msg: 'raidSimAsync', id: message.id, outputData: new Uint8Array() } as WorkerSendMessage)
				: undefined;
		const count = vi.spyOn(metrics, 'count');
		const pool = new WorkerPool(1);
		const raidSim = pool.raidSimAsync(request('crashed'), noop, signals);
		await posted(0, 'raidSimAsync');

		FakeWorker.answerRaidSims = true;
		FakeWorker.instances[0].crash();

		expect((await raidSim).iterationsDone).toBe(1);
		expect(FakeWorker.instances[0].terminated).toBe(true);
		expect(raidSimsPosted()).toEqual([1, 1]);
		expect(count.mock.calls.map(([name]) => name)).toEqual(['sim.crash', 'sim.rerun']);
	});

	it('fails the sim when its second worker crashes too, and tells its owner of both', async () => {
		const onWorkerCrash = vi.fn();
		const pool = new WorkerPool(1, onWorkerCrash);
		const raidSim = pool.raidSimAsync(request('crashed twice'), noop, signals);
		await posted(0, 'raidSimAsync');
		FakeWorker.instances[0].crash();
		await posted(1, 'raidSimAsync');
		FakeWorker.instances[1].crash();

		await expect(raidSim).rejects.toThrow('null function');
		expect(raidSimsPosted()).toEqual([1, 1, 0]);
		expect(onWorkerCrash).toHaveBeenCalledTimes(2);
	});

	it('fails a sim the user has stopped', async () => {
		const pool = new WorkerPool(1);
		const stopped = newSignals();
		const raidSim = pool.raidSimAsync(request('stopped'), noop, stopped);
		await posted(0, 'raidSimAsync');
		const abort = stopped.abort.trigger();
		await posted(0, 'abortById');
		FakeWorker.instances[0].crash();

		await expect(raidSim).rejects.toThrow('null function');
		await expect(abort).resolves.toBeDefined();
		expect(raidSimsPosted()).toEqual([1, 0]);
	});

	it('runs every request waiting on the worker again', async () => {
		const pool = new WorkerPool(1);
		const raidSims = Promise.all(['one', 'two'].map(id => pool.raidSimAsync(request(id), noop, signals)));
		await vi.waitFor(() => expect(raidSimsPosted()).toEqual([2]));

		FakeWorker.answerRaidSims = true;
		FakeWorker.instances[0].crash();

		await raidSims;
		expect(raidSimsPosted()).toEqual([2, 2]);
	});

	it('runs the sim again on another worker when the pool has dropped its own', async () => {
		const pool = new WorkerPool(2);
		const raidSim = pool.raidSimAsync(request('dropped'), noop, signals, 1);
		await posted(1, 'raidSimAsync');
		pool.setNumWorkers(1);

		FakeWorker.answerRaidSims = true;
		FakeWorker.instances[1].crash();

		expect((await raidSim).iterationsDone).toBe(1);
		expect(raidSimsPosted()).toEqual([1, 1]);
	});

	it('leaves a worker of the local server alone', async () => {
		FakeWorker.wasm = false;
		const pool = new WorkerPool(1);
		await pool.isWasm();

		FakeWorker.instances[0].crash();

		expect(FakeWorker.instances).toHaveLength(1);
	});

	it('fails a call to a session, which the crash ended', async () => {
		const pool = new WorkerPool(1);
		const close = pool.raidSimResultCombinationClose(RaidSimResultCombinationCloseRequest.create(), 0);
		await posted(0, 'raidSimResultCombinationClose');
		FakeWorker.instances[0].crash();

		await expect(close).rejects.toThrow('null function');
	});

	it('leaves a worker that fails to load alone', () => {
		FakeWorker.readyAtOnce = false;
		new WorkerPool(1);

		FakeWorker.instances[0].crash();

		expect(FakeWorker.instances).toHaveLength(1);
	});
});

describe('WorkerPool.abortOnServer', () => {
	const abortsAfter = async (wasm: boolean) => {
		FakeWorker.wasm = wasm;
		const fetch = vi.fn((_url: string, _init: RequestInit) => Promise.resolve(new Response()));
		vi.stubGlobal('fetch', fetch);
		const pool = new WorkerPool(1);
		await pool.raidSimAsync(request('finished'), noop, signals);
		FakeWorker.answerRaidSims = false;
		void pool.raidSimAsync(request('running'), noop, signals);
		await vi.waitFor(() => expect(raidSimsPosted()).toEqual([2]));

		pool.abortOnServer();

		return fetch.mock.calls;
	};

	it('sends the server an abort that outlives the page for each request still running', async () => {
		const [[url, init], ...rest] = await abortsAfter(false);
		expect([url, init.method, init.keepalive, rest]).toEqual(['/abortById', 'POST', true, []]);
		expect(AbortRequest.fromBinary(init.body as Uint8Array).requestId).toBe('running');
	});

	it('sends nothing for a wasm run, which stops with its worker', async () => {
		expect(await abortsAfter(true)).toEqual([]);
	});

	it('sends nothing for a request on a worker still loading, which has not reached the server', async () => {
		FakeWorker.wasm = false;
		FakeWorker.readyAtOnce = false;
		const fetch = vi.fn((_url: string, _init: RequestInit) => Promise.resolve(new Response()));
		vi.stubGlobal('fetch', fetch);
		const pool = new WorkerPool(1);
		const raidSim = pool.raidSimAsync(request('loading'), noop, signals);
		await new Promise(resolve => setTimeout(resolve));

		pool.abortOnServer();
		FakeWorker.instances[0].becomeReady();

		await raidSim;
		expect(fetch).not.toHaveBeenCalled();
	});
});
