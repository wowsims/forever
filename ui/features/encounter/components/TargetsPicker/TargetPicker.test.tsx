import { render } from '@testing-library/react';
import type { ReactNode } from 'react';
import { describe, expect, it } from 'vitest';

import { TargetPickerView } from './TargetPicker';

const groups = (attacks?: ReactNode) =>
	render(
		<TargetPickerView
			identity={<span>npc</span>}
			identityFlags={<span>bleed</span>}
			defenses={<span>armor</span>}
			resistances={<span>fire</span>}
			attacks={attacks}
			attackFlags={<span>parry</span>}
		/>,
	).getAllByTestId('target-picker-section');

describe('TargetPickerView', () => {
	it('groups the fields under Target, Defenses and Attacks, each with its on/off settings below', () => {
		const sections = groups(<span>swing speed</span>);
		expect(sections.map(section => section.textContent)).toEqual([
			'settings_tab.encounter.targetnpcbleed',
			'settings_tab.encounter.groups.defensesarmorsettings_tab.encounter.groups.resistancesfire',
			'settings_tab.encounter.groups.attacksswing speedparry',
		]);
	});

	it('leaves the Attacks group out without threat fields', () => {
		expect(groups()).toHaveLength(2);
	});
});
