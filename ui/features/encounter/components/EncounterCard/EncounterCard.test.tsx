import { Encounter as EncounterProto, InputType, MobType, Stat, Target as TargetProto, TargetInput } from '@generated/proto/common';
import i18n from '@i18n/config';
import { translateMobType } from '@i18n/localization';
import { Stats } from '@sim/proto/stats';
import { render, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { EncounterCard } from './EncounterCard';

const target = (overrides: Partial<TargetProto> = {}) =>
	TargetProto.create({
		name: 'Boss',
		level: 63,
		mobType: MobType.MobTypeDemon,
		stats: Stats.fromMap({ [Stat.StatArmor]: 3731 }).asProtoArray(),
		swingSpeed: 2,
		minBaseDamage: 2601,
		tankIndex: 0,
		...overrides,
	});

const encounter = (overrides: Partial<EncounterProto> = {}) =>
	EncounterProto.create({
		duration: 180,
		durationVariation: 5,
		executeProportion20: 0.2,
		executeProportion35: 0.35,
		targets: [
			target(),
			target({
				name: 'Add',
				level: 62,
				stats: Stats.fromMap({ [Stat.StatArmor]: 6193 }).asProtoArray(),
				swingSpeed: 1.5,
				minBaseDamage: 5240,
				tankIndex: 1,
			}),
		],
		...overrides,
	});

const renderCard = (props: { encounter?: EncounterProto; zoneName?: string } = {}) =>
	render(<EncounterCard name="Dynamic Adds" source="preset" encounter={props.encounter ?? encounter()} zoneName={props.zoneName} />);

const cells = (row: HTMLElement) =>
	within(row)
		.getAllByRole('cell')
		.map(cell => cell.textContent);
const chips = () => screen.getAllByTestId('encounter-card-chip').map(chip => chip.textContent);

describe('EncounterCard', () => {
	it('names the encounter and where it comes from', () => {
		render(<EncounterCard name="My fight" source="saved" encounter={encounter()} />);

		expect(screen.getByText('My fight')).toBeTruthy();
		expect(screen.getByTestId('encounter-card-source').textContent).toBe(i18n.t('settings_tab.encounter.card.saved'));
	});

	it('shows the duration, variation, execute proportions and target count in the headline', () => {
		renderCard();
		const headline = within(screen.getByTestId('encounter-card-headline'));

		for (const text of ['3:00', '±5 s', '20%', '35%', '2']) expect(headline.getByText(text)).toBeTruthy();
	});

	it('lists each target with its level, armor, swing and tank', () => {
		renderCard();

		const rows = screen.getAllByTestId('encounter-card-target');
		expect(rows.map(cells)).toEqual([
			['Boss', '63', '3731', '2.0 s · 2601', '1'],
			['Add', '62', '6193', '1.5 s · 5240', '2'],
		]);
	});

	it('lists the shown target inputs under their target, a true boolean by its label alone', () => {
		const inputs = [
			TargetInput.create({ label: 'Respawn', inputType: InputType.Number, numberValue: 10 }),
			TargetInput.create({ label: 'Lifetime', inputType: InputType.Number, numberValue: 20 }),
			TargetInput.create({ label: 'Apply debuffs', inputType: InputType.Bool, boolValue: true }),
			TargetInput.create({ label: 'Enrage', inputType: InputType.Bool, boolValue: false }),
			TargetInput.create({ label: 'Enrage time', inputType: InputType.Number, numberValue: 60, shownBy: 'Enrage' }),
		];
		renderCard({ encounter: encounter({ targets: [target(), target({ name: 'Add', targetInputs: inputs })] }) });

		const lines = screen.getAllByTestId('encounter-card-target-inputs');
		expect(lines.map(line => line.textContent)).toEqual(['Respawn 10 · Lifetime 20 · Apply debuffs']);
		expect(lines[0].closest('tr')?.previousElementSibling).toBe(screen.getAllByTestId('encounter-card-target')[1]);
	});

	it('draws the execute windows at the end of one bar for all targets', () => {
		renderCard();

		expect(screen.getByText(i18n.t('settings_tab.encounter.card.all_targets'))).toBeTruthy();
		const window20 = screen.getByTestId('encounter-card-window-20');
		const window35 = screen.getByTestId('encounter-card-window-35');
		expect([window20.style.left, window20.style.width]).toEqual(['80%', '20%']);
		expect([window35.style.left, window35.style.width]).toEqual(['65%', '15%']);
	});

	it('draws no 35% window when its proportion is below the 20% one', () => {
		renderCard({ encounter: encounter({ executeProportion20: 0.3, executeProportion35: 0.1 }) });

		expect(screen.getByTestId('encounter-card-window-20')).toBeTruthy();
		expect(screen.queryByTestId('encounter-card-window-35')).toBeNull();
	});

	it('draws no window when both proportions are 0', () => {
		renderCard({ encounter: encounter({ executeProportion20: 0, executeProportion35: 0 }) });

		expect(screen.queryByTestId('encounter-card-window-20')).toBeNull();
		expect(screen.queryByTestId('encounter-card-window-35')).toBeNull();
	});

	it('shows no rows and no target chips for an encounter without targets', () => {
		renderCard({ encounter: encounter({ targets: [] }), zoneName: 'Molten Core' });

		expect(within(screen.getByTestId('encounter-card-headline')).getByText('0')).toBeTruthy();
		expect(screen.queryAllByTestId('encounter-card-target')).toHaveLength(0);
		expect(chips()).toEqual([`${i18n.t('settings_tab.encounter.card.zone')}Molten Core`]);
	});

	it("shows the zone, the first target's mob type and the flags that are on", () => {
		renderCard({
			encounter: encounter({
				targets: [
					target({ parryHaste: true, canCrush: true, bleedImmune: true, dualWield: true, suppressDodge: true }),
					target({ mobType: MobType.MobTypeBeast }),
				],
			}),
			zoneName: 'Molten Core',
		});

		expect(chips()).toEqual([
			`${i18n.t('settings_tab.encounter.card.zone')}Molten Core`,
			translateMobType(MobType.MobTypeDemon),
			i18n.t('settings_tab.encounter.card.flags.parry_haste'),
			i18n.t('settings_tab.encounter.card.flags.crushes'),
			i18n.t('settings_tab.encounter.card.flags.bleed_immune'),
			i18n.t('settings_tab.encounter.card.flags.dual_wield'),
			i18n.t('settings_tab.encounter.card.flags.suppress_dodge'),
		]);
	});

	it('names the zone None when it has none and leaves out the flags that are off', () => {
		renderCard();

		expect(chips()).toEqual([`${i18n.t('settings_tab.encounter.card.zone')}${i18n.t('common.none')}`, translateMobType(MobType.MobTypeDemon)]);
	});
});
