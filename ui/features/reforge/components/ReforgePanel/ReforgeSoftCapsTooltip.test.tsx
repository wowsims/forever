import { StatCapType } from '@generated/proto/api';
import { Class, Stat } from '@generated/proto/common';
import { StatCap } from '@sim/proto/stats';
import { render } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { ReforgeSoftCapsTooltip } from './ReforgeSoftCapsTooltip';

describe('ReforgeSoftCapsTooltip', () => {
	// A rating's post-cap EP is stored per rating point and the table shows it per 1%.
	it('shows the post-cap EP of a rating per 1%', () => {
		const hitRating = StatCap.fromStat(Stat.StatHitRating, {
			breakpoints: [100],
			capType: StatCapType.TypeThreshold,
			postCapEPs: [0.33],
		});

		const { container } = render(<ReforgeSoftCapsTooltip playerClass={Class.ClassWarrior} softCaps={[hitRating]} additionalInformation={{}} />);

		expect(container.querySelector('tbody tr:last-child td:last-child')!.textContent).toBe('3.30');
	});
});
