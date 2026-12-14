import { ResourceType } from '@generated/proto/spell';
import type { ResourceGroupLog } from '@sim/proto/combat_log';
import { render } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { ResourceTooltip } from './ResourceTooltip';

const log = (resourceType: ResourceType, over: Partial<ResourceGroupLog> = {}) =>
	({
		resourceType,
		timestamp: 12.345,
		valueBefore: 800,
		valueAfter: 500,
		logs: [
			{ valueBefore: 800, valueAfter: 500, actionId: { name: 'Fireball', iconUrl: 'fireball.png' } },
			{ valueBefore: 500, valueAfter: 700, actionId: { name: 'Evocation', iconUrl: '' } },
		],
		activeAuras: [{ actionId: { name: 'Arcane Power', iconUrl: 'ap.png' } }],
		...over,
	}) as unknown as ResourceGroupLog;

const mount = (resourceType: ResourceType) =>
	render(<ResourceTooltip log={log(resourceType)} maxValue={1000} includeAuras={false} />).container.firstElementChild as HTMLElement;

describe('ResourceTooltip', () => {
	it('shows mana as a share of the maximum and everything else as a plain number', () => {
		const mana = mount(ResourceType.ResourceTypeMana).querySelectorAll('[data-testid="timeline-tooltip-body-row"]');
		expect(mana[0].textContent).toContain('800.0 (80%)');
		expect(mana[1].textContent).toContain('500.0 (50%)');

		const rage = mount(ResourceType.ResourceTypeRage).querySelectorAll('[data-testid="timeline-tooltip-body-row"]');
		expect(rage[0].textContent).toContain('800.0');
		expect(rage[0].textContent).not.toContain('%');
	});

	it('signs each event by its direction', () => {
		const events = [...mount(ResourceType.ResourceTypeRage).querySelectorAll('[data-testid="timeline-mana-events"] li')];
		expect(events.map(event => event.querySelector('[data-testid="series-color"]')!.textContent)).toEqual(['-300.0', '+200.0']);
	});

	// At 1.667, change * buffed / amount rounds above the change, which would leave the tick at -0.0.
	it.each([
		['part', 18, 12, 501.8, ['+0.6', '+1.2']],
		['all', 1.667, 1.667, 501.2, ['+0.0', '+1.2']],
	])('lists regen buffs on their own line when they add %s of a tick', (_name, amount, buffed, valueAfter, expected) => {
		const tick = {
			valueBefore: 500,
			valueAfter,
			actionId: { name: 'Mana Tick', iconUrl: '' },
			regen: { from: 0, to: 1, amount, buffed, ticks: 10, firstTick: 0.1 },
		};
		const group = log(ResourceType.ResourceTypeMana, { logs: [tick] as unknown as ResourceGroupLog['logs'] });
		const { container } = render(<ResourceTooltip log={group} maxValue={1000} includeAuras={false} />);

		const events = [...container.querySelectorAll('[data-testid="timeline-mana-events"] li')];
		expect(events.map(event => event.querySelector('[data-testid="series-color"]')!.textContent)).toEqual(expected);
	});
});
