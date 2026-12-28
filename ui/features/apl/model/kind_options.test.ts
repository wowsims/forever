import { APLRotation } from '@generated/proto/apl';
import { makePlayer } from '@testing/apl/player';
import { describe, expect, it, vi } from 'vitest';

import { actionKinds } from './action_kinds';
import { actionKindOptions, valueKindOptions } from './kind_options';
import { valueKinds } from './value_kinds';

vi.mock('@i18n/config', () => ({ default: { t: (key: string) => key } }));

const player = (): any => makePlayer(APLRotation.create());

describe('kind options includeIf', () => {
	it.each<[string, (isPrepull: boolean) => Array<{ value: string }>, string]>([
		['valueKindOptions', isPrepull => valueKindOptions(player(), isPrepull, false), 'currentTime'],
		['actionKindOptions', isPrepull => actionKindOptions(player(), isPrepull), 'multidot'],
	])('%s drops a prepull-excluded kind when isPrepull is true, and keeps it otherwise', (_name, options, kind) => {
		expect(options(false).map(option => option.value)).toContain(kind);
		expect(options(true).map(option => option.value)).not.toContain(kind);
	});

	it('offers Multishield in combat to a healing spec alone', () => {
		const offered = (isHealingSpec: boolean, isPrepull: boolean) =>
			actionKindOptions({ ...player(), getPlayerSpec: () => ({ isHealingSpec }) }, isPrepull).some(option => option.value === 'multishield');
		expect(offered(true, false)).toBe(true);
		expect(offered(true, true)).toBe(false);
		expect(offered(false, false)).toBe(false);
	});
});

describe('table insertion order', () => {
	it.each<[string, Array<string>, () => Array<{ value: string }>]>([
		['valueKindOptions', Object.keys(valueKinds), () => valueKindOptions(player(), false, false)],
		['actionKindOptions', Object.keys(actionKinds), () => actionKindOptions(player(), false)],
	])('%s preserves its kind table order', (_name, order, options) => {
		const indices = options().map(option => order.indexOf(option.value));
		expect(indices).toEqual([...indices].sort((a, b) => a - b));
		expect(new Set(indices).size).toBe(indices.length);
	});
});
