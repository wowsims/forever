import {
	AddWave,
	AreaType,
	Encounter as EncounterProto,
	EncounterPlan,
	HealthKeyframe,
	PlanBossAbility,
	PlanDowntime,
	PlanEnemyMove,
	PlanMove,
	PlanRepeat,
	Stat,
	Target as TargetProto,
} from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateAreaType } from '@i18n/localization';
import { render, screen, within } from '@testing-library/react';
import { afterAll, beforeAll, describe, expect, it } from 'vitest';

import english from '../../../../../assets/locales/en/translation.json';
import { EncounterCard } from './EncounterCard';

const cardText = (encounter: Partial<EncounterProto>) => {
	const { unmount } = render(<EncounterCard name="Saved" encounter={EncounterProto.create(encounter)} />);
	const text = screen.getByTestId('encounter-card').textContent!;
	unmount();
	return text;
};

const whelp = () => {
	const stats = Array.from({ length: Stat.StatArmor + 1 }, () => 0);
	stats[Stat.StatArmor] = 3402;
	return TargetProto.create({ name: 'Whelp', level: 57, stats });
};

const span = (start: number, end: number) => ({ start: { at: start, jitter: 0 }, end: { at: end, jitter: 0 } });

// A 400 s fight whose curve crosses 35% at 70% of it and 20% at 90%, where the execute fields put them at 60% and 75%.
const planned = () =>
	EncounterProto.create({
		duration: 400,
		executeProportion20: 0.25,
		executeProportion35: 0.4,
		plan: EncounterPlan.create({
			bossHealth: [HealthKeyframe.create({ at: 0.5, healthPercent: 50 }), HealthKeyframe.create({ at: 0.9, healthPercent: 20 })],
			downtimes: [PlanDowntime.create({ name: 'Air phase', ...span(0.25, 0.5) })],
			addWaves: [
				AddWave.create({
					name: 'Whelps',
					adds: [whelp(), whelp()],
					spawn: { at: 0.3, jitter: 0 },
					repeat: PlanRepeat.create({ interval: 0.05, count: 3 }),
				}),
				AddWave.create({ name: 'Trickle', adds: [whelp()], spawn: { at: 0.3, jitter: 0 }, repeat: PlanRepeat.create({ interval: 0.025 }) }),
			],
			bossAbilities: [
				PlanBossAbility.create({ name: 'Fireball' }),
				PlanBossAbility.create({ name: 'Fireball' }),
				PlanBossAbility.create({ name: 'Deep Breath' }),
			],
			moves: [PlanMove.create({ name: 'Step', yards: 5 }), PlanMove.create({ name: 'Run', yards: 20 })],
		}),
	});

describe('EncounterCard', () => {
	it('names the time of day, the season and the water only when they are set', () => {
		const conditions = [translateAreaType(AreaType.AreaTypeNight), translateAreaType(AreaType.AreaTypeAutumn), 'settings_tab.encounter.in_water.label'];
		const set = cardText({ timeOfDay: AreaType.AreaTypeNight, season: AreaType.AreaTypeAutumn, inWater: true });
		const unset = cardText({});
		expect(conditions.map(condition => [set.includes(condition), unset.includes(condition)])).toEqual(conditions.map(() => [true, false]));
		expect(unset).not.toContain(translateAreaType(AreaType.AreaTypeUnknown));
	});

	describe('with a plan', () => {
		// The rows are read in the words a player reads, so the suite loads the English strings.
		beforeAll(() => {
			i18n.addResourceBundle('en', 'translation', english, true, true);
		});
		afterAll(() => {
			i18n.removeResourceBundle('en', 'translation');
		});

		it("gives the execute windows from where the boss health curve crosses 35% and 20%, not from the encounter's fields", () => {
			render(<EncounterCard name="Planned" encounter={planned()} />);
			const legend = screen.getByTestId('segment-bar').textContent;

			expect(['30%', '10%', '40%', '25%'].map(percent => legend?.includes(percent))).toEqual([true, true, false, false]);
		});

		it('names the downtimes in fight time beside the bar, not as pills', () => {
			render(<EncounterCard name="Planned" encounter={planned()} />);
			const pills = screen.getAllByTestId('pill').map(pill => pill.textContent);

			expect(screen.getByTestId('segment-bar').textContent).toContain('Downtime Air phase 1:40–3:20');
			expect(pills.filter(pill => pill?.includes('Air phase'))).toEqual([]);
		});

		it('lists the waves with their adds and spawns, the abilities once each and the number of moves', () => {
			render(<EncounterCard name="Planned" encounter={planned()} />);
			const card = screen.getByTestId('encounter-card');
			const rows = within(card)
				.getAllByRole('row')
				.map(row => [...row.querySelectorAll('td')].map(cell => cell.textContent));

			expect(rows).toEqual(
				expect.arrayContaining([
					['Whelps', '2 × 4, every 20 s', '57', '3402'],
					['Trickle', '1 every 10 s', '57', '3402'],
				]),
			);
			expect(card.textContent).toContain('Fireball, Deep Breath');
			expect(card.textContent).not.toContain('Fireball, Fireball');
			expect(card.textContent).toContain('2 moves');
			expect(card.textContent).not.toContain('enemy move');
		});

		it('counts the enemy moves of a plan with nothing else', () => {
			const plan = EncounterPlan.create({ enemyMoves: [PlanEnemyMove.create({ yards: 20 }), PlanEnemyMove.create()] });
			expect(cardText({ duration: 180, plan })).toContain('2 enemy moves');
		});
	});
});
