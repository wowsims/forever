import { AreaType, Encounter as EncounterProto } from '@generated/proto/common';
import { translateAreaType } from '@i18n/localization';
import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { EncounterCard } from './EncounterCard';

const cardText = (encounter: Partial<EncounterProto>) => {
	const { unmount } = render(<EncounterCard name="Saved" encounter={EncounterProto.create(encounter)} />);
	const text = screen.getByTestId('encounter-card').textContent!;
	unmount();
	return text;
};

describe('EncounterCard', () => {
	it('names the time of day, the season and the water only when they are set', () => {
		const conditions = [translateAreaType(AreaType.AreaTypeNight), translateAreaType(AreaType.AreaTypeAutumn), 'settings_tab.encounter.in_water.label'];
		const set = cardText({ timeOfDay: AreaType.AreaTypeNight, season: AreaType.AreaTypeAutumn, inWater: true });
		const unset = cardText({});
		expect(conditions.map(condition => [set.includes(condition), unset.includes(condition)])).toEqual(conditions.map(() => [true, false]));
		expect(unset).not.toContain(translateAreaType(AreaType.AreaTypeUnknown));
	});
});
