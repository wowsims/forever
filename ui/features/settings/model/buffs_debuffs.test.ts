import { Debuffs } from '@generated/proto/buffs';
import { Stat } from '@generated/proto/common';
import i18n from '@i18n/config';
import type { Player } from '@sim/player/player';
import { describe, expect, it } from 'vitest';

import * as BuffDebuffInputs from './buffs_debuffs';
import { isMultiIconOption, type RenderableStatOptions } from './stat_options';

describe('the buff registries', () => {
	const groupWith = (options: ReadonlyArray<RenderableStatOptions>, config: unknown) =>
		options.find(option => isMultiIconOption(option) && option.members?.some(member => member.config === config));

	// The sim lets only the strongest of each set apply, so a set is one picker whose inputs are the rows' own.
	it('groups the buffs and debuffs that do not stack around the inputs themselves', () => {
		const attackPower = groupWith(BuffDebuffInputs.BUFFS_CONFIG, BuffDebuffInputs.BattleShout);
		expect(attackPower && isMultiIconOption(attackPower) ? attackPower.config.inputs : []).toEqual([
			BuffDebuffInputs.BattleShout,
			BuffDebuffInputs.FuriousHowl,
		]);
		expect(attackPower && isMultiIconOption(attackPower) ? attackPower.config.tooltip : undefined).toBe(
			i18n.t('settings_tab.raid_buffs.attack_power_tooltip'),
		);
		expect(groupWith(BuffDebuffInputs.DEBUFFS_CONFIG, BuffDebuffInputs.SunderArmor)?.stats).toEqual([Stat.StatAttackPower]);
	});

	// The field's state is the weapon: each weapon's icon writes its own state, so the three behave as one pick.
	it('offers Puncture Armor as one item icon per weapon, each writing its state', () => {
		let debuffs = Debuffs.create();
		const player = {
			getRaid: () => ({ getDebuffs: () => Debuffs.clone(debuffs), setDebuffs: (next: Debuffs) => (debuffs = next) }),
		} as unknown as Player<any>;
		const minorArmorGroup = groupWith(BuffDebuffInputs.DEBUFFS_CONFIG, BuffDebuffInputs.ArmorShatter);
		const weapons = (minorArmorGroup && isMultiIconOption(minorArmorGroup) ? (minorArmorGroup.members ?? []) : [])
			.map(member => member.config)
			.filter(config => config.label?.startsWith('Puncture Armor'));
		expect(weapons.map(input => input.actionId.itemId)).toEqual([13204, 13286, 9485]);

		weapons.forEach((input, index) => {
			input.setValue(player, true);
			expect(debuffs.punctureArmor).toBe(index + 1);
			expect(weapons.map(other => other.getValue(player))).toEqual(weapons.map((_, i) => i === index));
		});

		const [, rivenspike, vibroblade] = weapons;
		rivenspike.setValue(player, false);
		expect(debuffs.punctureArmor).toBe(3);
		vibroblade.setValue(player, false);
		expect(debuffs.punctureArmor).toBe(0);
	});
});
