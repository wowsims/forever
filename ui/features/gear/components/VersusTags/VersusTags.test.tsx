import { AreaType, MobType } from '@generated/proto/common';
import i18n from '@i18n/config';
import { render, screen } from '@testing-library/react';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { VersusTags } from './VersusTags';

beforeAll(() => i18n.addResourceBundle('en', 'translation', english, true, true));
afterAll(() => i18n.removeResourceBundle('en', 'translation'));

describe('VersusTags', () => {
	it('marks each chip by how the targets match it, and names a partial match with its count', () => {
		render(
			<VersusTags
				tags={[
					{ kind: 'mobType', value: MobType.MobTypeUndead, state: 'on', matched: 1, total: 1 },
					{ kind: 'mobType', value: MobType.MobTypeDemon, state: 'partial', matched: 1, total: 2 },
					{ kind: 'area', value: AreaType.AreaTypeSnowy, state: 'off', matched: 0, total: 1 },
				]}
			/>,
		);
		const [undead, demon, snowy] = screen.getAllByTestId('versus-tag');

		expect(undead.dataset.state).toBe('on');
		expect(demon.textContent).toContain('1/2');
		expect(snowy.dataset.state).toBe('off');
		expect(snowy.className).toContain('opacity-60');
	});

	it('shows a chip with no encounter to match by its name alone, neither on nor off', () => {
		render(<VersusTags tags={[{ kind: 'mobType', value: MobType.MobTypeUndead }]} />);
		const undead = screen.getByTestId('versus-tag');

		expect(undead.textContent).toBe('Undead');
		expect(undead.dataset.state).toBeUndefined();
		expect(undead.className).not.toContain('opacity-60');
	});
});
